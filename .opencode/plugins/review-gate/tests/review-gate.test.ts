import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { copyFile, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import type { Plugin } from "@opencode/plugin";
import { checkChangeBudget } from "../change-budget.ts";
import {
  hasPlanningCommand,
  MAX_REVISIONS,
  MAX_STALLED_REPEATS,
  recordStopBlock,
} from "../changes.ts";
import { readSafeGitDiff } from "../git.ts";
import { runViaMise } from "../mise-runner.ts";
import { resolveReviewModel } from "../model-selection.ts";
import {
  isCodePath,
  isDocumentationPath,
  isInterfacePath,
  isReviewedPath,
} from "../path-filters.ts";
import {
  extractLastAssistantReply,
  HUMANIZER_CONTEXT,
  MAX_PROJECT_CONTEXT_TOKENS,
  setupReviewGate,
} from "../plugin.ts";
import { validateReviewAnswer } from "../prompts.ts";
import {
  REVIEWER_AGENT,
  REVIEWER_SESSION_MARKER,
  ReviewerSessionTracker,
} from "../reviewer-runner.ts";
import { ReviewGateRpc } from "../rpc.ts";
import {
  computeReviewProfileIdentity,
  getChangeStatePath,
  getRequestStatePath,
  loadState,
  saveState,
} from "../state.ts";
import type {
  ReviewGateContext,
  ReviewSubmission,
  SdkAgentInfo,
  SdkModelInfo,
  SdkSessionInfo,
  SdkSessionMessage,
} from "../types.ts";

type SessionHookMap = {
  [K in Parameters<Plugin.Context["session"]["hook"]>[0]]: Parameters<
    Parameters<Plugin.Context["session"]["hook"]>[1]
  >[0];
};
type ToolAfterEvent = Parameters<
  Extract<
    Parameters<Plugin.Context["tool"]["hook"]>[1],
    (event: { status: "completed" | "error" }) => unknown
  >
>[0];
type PermissionEvalEvent = Parameters<Parameters<Plugin.Context["permission"]["hook"]>[1]>[0];
type ToolEditorParam = Parameters<Parameters<Plugin.Context["tool"]["transform"]>[0]>[0];
type RegisteredTool = Parameters<ToolEditorParam["add"]>[0];
type SyntheticCall = Parameters<Plugin.Context["session"]["synthetic"]>[0];
type ModelEditorParam = Parameters<Parameters<Plugin.Context["model"]["transform"]>[0]>[0];
type ModelEditorItem = ReturnType<ModelEditorParam["list"]>[number];

const REPO_ROOT = path.resolve(path.dirname(new URL(import.meta.url).pathname), "../../../..");
const PLUGIN_DIR = path.resolve(path.dirname(new URL(import.meta.url).pathname), "..");

const CURL_TEST_PASSWORD = crypto.randomUUID();
const CURL_TEST_USER = `admin:${CURL_TEST_PASSWORD}`;

function makeModel(overrides: {
  providerID: string;
  id: string;
  context: number;
  input?: number;
  variants?: string[];
}): SdkModelInfo {
  return {
    providerID: overrides.providerID,
    id: overrides.id,
    modelID: overrides.id,
    name: overrides.id,
    status: "active",
    enabled: true,
    capabilities: { tools: true, input: ["text"], output: ["text"] },
    variants: (overrides.variants ?? []).map((id) => ({ id })),
    time: { released: 0 },
    cost: [],
    limit: {
      context: overrides.context,
      ...(overrides.input !== undefined ? { input: overrides.input } : {}),
      output: 16_000,
    },
  };
}

function makeAgent(id: string, model?: SdkAgentInfo["model"]): SdkAgentInfo {
  return {
    id,
    name: id,
    mode: id === REVIEWER_AGENT ? "subagent" : "primary",
    hidden: id === REVIEWER_AGENT,
    permissions: [],
    request: { settings: {}, headers: {}, body: {} },
    ...(model ? { model } : {}),
  };
}

function makeSessionInfo(
  directory: string,
  id: string,
  extra?: Partial<SdkSessionInfo>,
): SdkSessionInfo {
  return {
    id,
    projectID: "proj-test",
    cost: 0,
    tokens: { input: 0, output: 0, reasoning: 0, cache: { read: 0, write: 0 } },
    time: { created: 0, updated: 0 },
    location: { directory },
    ...extra,
  };
}

function makeAssistantMessage(text: string): SdkSessionMessage {
  return {
    id: "msg-assistant-1",
    type: "assistant",
    agent: "build",
    model: { providerID: "acme", id: "large-model" },
    time: { created: 0 },
    content: [
      { type: "reasoning", text: "internal thought" },
      { type: "text", text },
    ],
  };
}

interface FakeHarness {
  ctx: ReviewGateContext;
  models: SdkModelInfo[];
  tools: Map<string, RegisteredTool>;
  syntheticCalls: SyntheticCall[];
  interruptedSessions: string[];
  removedSessions: string[];
  createdSessions: string[];
  evaluatePermission: (event: PermissionEvalEvent) => PermissionEvalEvent;
  emitPrompt: (sessionID: string, text: string) => Promise<void>;
  emitContext: (event: {
    sessionID: string;
    agent: string;
    model: { providerID: string; id: string; variant?: string };
    system: Array<{ type: "text"; text: string }>;
    messages: Array<unknown>;
  }) => Promise<void>;
  emitIdle: (
    sessionID: string,
    background?: Array<{
      kind: "shell";
      sessionID: string;
      shellID: string;
      command: string;
    }>,
  ) => Promise<void>;
  emitToolAfter: (event: {
    sessionID: string;
    agent: string;
    tool: string;
    input: unknown;
    status?: "completed" | "error";
  }) => Promise<void>;
  callRpc: (method: "doctor" | "review" | "change-budget", input?: unknown) => Promise<unknown>;
}

function createFakeHarness(options: {
  directory: string;
  models?: SdkModelInfo[];
  agents?: SdkAgentInfo[];
  defaultModel?: SdkModelInfo | null;
  existingSessions?: SdkSessionInfo[];
  messages?: SdkSessionMessage[];
  onWait?: (sessionID: string) => Promise<void>;
  onReviewerPrompt?: (
    sessionID: string,
    text: string,
    submit: (s: ReviewSubmission) => Promise<void>,
  ) => Promise<void>;
}): FakeHarness {
  const models = options.models ?? [
    makeModel({
      providerID: "acme",
      id: "large-model",
      context: 1_000_000,
      input: 900_000,
      variants: ["low", "medium", "high"],
    }),
    makeModel({
      providerID: "acme",
      id: "small-model",
      context: 128_000,
      input: 100_000,
      variants: ["none", "high"],
    }),
  ];
  const agents = options.agents ?? [makeAgent("build"), makeAgent(REVIEWER_AGENT)];
  const tools = new Map<string, RegisteredTool>();
  const sessionHooks = new Map<string, Array<(event: never) => Promise<void> | void>>();
  const toolAfterHooks: Array<(event: ToolAfterEvent) => Promise<void> | void> = [];
  let permissionEvaluator: ((event: PermissionEvalEvent) => Promise<void> | void) | undefined;
  let rpcHandlers: Record<string, (input: unknown, context: unknown) => Promise<unknown>> = {};

  const syntheticCalls: SyntheticCall[] = [];
  const createdSessions: string[] = [];
  const interruptedSessions: string[] = [];
  const removedSessions: string[] = [];
  const storedSessions = new Map<string, SdkSessionInfo>(
    (options.existingSessions ?? []).map((item) => [item.id, item]),
  );
  let childCounter = 0;

  const location = { directory: options.directory as ReviewGateContext["location"]["directory"] };
  const disposable = { dispose: async () => {} };

  const ctx: ReviewGateContext = {
    location,
    model: {
      list: async () => ({ location, data: models }),
      default: async () => ({
        location,
        data: options.defaultModel === undefined ? models[0] : options.defaultModel,
      }),
      transform: async (cb) => {
        cb({
          list: () => models as unknown as readonly ModelEditorItem[],
          get: (providerID, id) =>
            models.find((item) => item.providerID === providerID && item.id === id) as unknown as
              | ModelEditorItem
              | undefined,
          update: (providerID, id, updater) => {
            const target = models.find((item) => item.providerID === providerID && item.id === id);
            if (target) {
              updater(target as unknown as ModelEditorItem);
            }
          },
          remove: () => {},
          default: { get: () => undefined, set: () => {} },
          provider: { list: () => [], get: () => undefined },
        });
        return disposable;
      },
    },
    agent: {
      list: async () => ({ location, data: agents }),
    },
    tool: {
      list: async () =>
        [...tools.entries()].map(([id, definition]) => ({
          ...definition,
          id,
        })),
      transform: async (cb) => {
        cb({
          list: () => [...tools.entries()].map(([id, definition]) => ({ ...definition, id })),
          get: (id) => {
            const found = tools.get(id);
            return found ? { ...found, id } : undefined;
          },
          namespace: () => {},
          add: (tool) => {
            tools.set(tool.name, tool as unknown as RegisteredTool);
          },
          update: () => {},
          remove: (id) => {
            tools.delete(id);
          },
        });
        return disposable;
      },
      hook: async (name, cb) => {
        if (name === "execute.after") {
          toolAfterHooks.push(cb as (event: ToolAfterEvent) => Promise<void> | void);
        }
        return disposable;
      },
    },
    permission: {
      hook: async (_name, cb) => {
        permissionEvaluator = cb;
        return disposable;
      },
    },
    session: {
      list: async () => ({
        data: [...storedSessions.values()],
        cursor: { previous: null, next: null },
      }),
      create: async (input) => {
        childCounter += 1;
        const id = `child-${childCounter}`;
        createdSessions.push(id);
        const info = makeSessionInfo(options.directory, id, {
          title: input?.title ?? undefined,
          metadata: input?.metadata ?? undefined,
        });
        storedSessions.set(id, info);
        return info;
      },
      get: async ({ sessionID }) =>
        storedSessions.get(sessionID) ??
        makeSessionInfo(options.directory, sessionID, {
          model: { providerID: "acme", id: "large-model" },
        }),
      remove: async ({ sessionID }) => {
        storedSessions.delete(sessionID);
        removedSessions.push(sessionID);
      },
      switchAgent: async () => {},
      switchModel: async () => {},
      prompt: async ({ sessionID, text }) => {
        if (options.onReviewerPrompt) {
          const submitTool = tools.get("submit_review");
          await options.onReviewerPrompt(sessionID, text, async (submission) => {
            if (submitTool) {
              await submitTool.execute(submission, {
                sessionID: sessionID as never,
                agent: REVIEWER_AGENT as never,
                messageID: "msg-1" as never,
                id: "call-1" as never,
                signal: new AbortController().signal,
                progress: async () => {},
                tool: { call: () => ({}) as never },
              });
            }
          });
        }
        return {} as never;
      },
      synthetic: async (input) => {
        syntheticCalls.push(input);
        return {} as never;
      },
      interrupt: async ({ sessionID }) => {
        interruptedSessions.push(sessionID);
        return {} as never;
      },
      wait: async ({ sessionID }) => {
        if (options.onWait) {
          await options.onWait(sessionID);
        }
      },
      context: async () =>
        options.messages ?? [makeAssistantMessage("Completed the requested edit.")],
      hook: async (name, cb) => {
        const list = sessionHooks.get(name) ?? [];
        list.push(cb as (event: never) => Promise<void> | void);
        sessionHooks.set(name, list);
        return disposable;
      },
    },
    rpc: {
      register: async (_definition, handlers) => {
        rpcHandlers = handlers as unknown as typeof rpcHandlers;
        return {
          ...disposable,
          events: { emit: async () => {} },
        } as never;
      },
    },
  };

  return {
    ctx,
    models,
    tools,
    syntheticCalls,
    interruptedSessions,
    removedSessions,
    createdSessions,
    evaluatePermission: (event) => {
      if (permissionEvaluator) {
        void permissionEvaluator(event);
      }
      return event;
    },
    emitPrompt: async (sessionID, text) => {
      const event = {
        sessionID,
        messageID: "msg-user",
        prompt: { text },
        delivery: "steer",
      } as unknown as SessionHookMap["prompt"];
      for (const cb of sessionHooks.get("prompt") ?? []) {
        await cb(event as never);
      }
    },
    emitContext: async (event) => {
      const fullEvent = {
        ...event,
        options: {},
        tools: {},
      } as unknown as SessionHookMap["context"];
      for (const cb of sessionHooks.get("context") ?? []) {
        await cb(fullEvent as never);
      }
    },
    emitIdle: async (sessionID, background = []) => {
      const event = { sessionID, background } as unknown as SessionHookMap["experimental.idle"];
      for (const cb of sessionHooks.get("experimental.idle") ?? []) {
        await cb(event as never);
      }
    },
    emitToolAfter: async ({ sessionID, agent, tool, input, status = "completed" }) => {
      const event = (status === "completed"
        ? {
            tool,
            codemode: false,
            sessionID,
            agent,
            messageID: "msg-tool",
            id: "call-tool",
            input,
            status: "completed",
            result: { content: "ok" },
          }
        : {
            tool,
            codemode: false,
            sessionID,
            agent,
            messageID: "msg-tool",
            id: "call-tool",
            input,
            status: "error",
            error: { message: "failed" },
          }) as unknown as ToolAfterEvent;
      for (const cb of toolAfterHooks) {
        await cb(event);
      }
    },
    callRpc: async (method, input = {}) => {
      const handler = rpcHandlers[method];
      assert.ok(handler, `RPC handler ${method} not registered`);
      return handler(input, { signal: new AbortController().signal, error: () => new Error() });
    },
  };
}

async function copyTestPlanFiles(repo: string): Promise<void> {
  for (const file of ["scripts/test_plan.py", "backend/internal/lib/testplatform/groups.json"]) {
    const destination = path.join(repo, file);
    await mkdir(path.dirname(destination), { recursive: true });
    await copyFile(path.join(REPO_ROOT, file), destination);
  }
}

async function createTempGitRepo(): Promise<string> {
  const dir = await mkdtemp(path.join(os.tmpdir(), "review-gate-repo-"));
  execFileSync("git", ["init", "-q", "-b", "develop"], { cwd: dir });
  execFileSync("git", ["config", "user.email", "test@example.com"], { cwd: dir });
  execFileSync("git", ["config", "user.name", "Test"], { cwd: dir });
  await writeFile(path.join(dir, "README.md"), "# Initial\n", "utf8");
  execFileSync("git", ["add", "README.md"], { cwd: dir });
  execFileSync("git", ["commit", "-q", "-m", "initial"], { cwd: dir });
  return dir;
}

async function readRepoToolPins(): Promise<{ node: string; openspec: string }> {
  const raw = await readFile(path.join(REPO_ROOT, "mise.toml"), "utf8");
  const nodeMatch = raw.match(/^node\s*=\s*"([^"]+)"/m);
  const openspecMatch = raw.match(/^"npm:@fission-ai\/openspec"\s*=\s*"([^"]+)"/m);
  assert.ok(nodeMatch && openspecMatch, "Expected node and openspec pins in mise.toml");
  return { node: nodeMatch[1], openspec: openspecMatch[1] };
}

test("caps context and input at 350k without enlarging smaller models", async () => {
  const harness = createFakeHarness({ directory: process.cwd() });
  await setupReviewGate(harness.ctx, ReviewGateRpc);

  const large = harness.models.find((m) => m.id === "large-model");
  const small = harness.models.find((m) => m.id === "small-model");
  assert.equal(large?.limit.context, MAX_PROJECT_CONTEXT_TOKENS);
  assert.equal(large?.limit.input, MAX_PROJECT_CONTEXT_TOKENS);
  assert.equal(small?.limit.context, 128_000);
  assert.equal(small?.limit.input, 100_000);
});

test("auto-allows ask for working agents while keeping deny and reviewer read-only", async () => {
  const harness = createFakeHarness({ directory: process.cwd() });
  await setupReviewGate(harness.ctx, ReviewGateRpc);

  const base = { sessionID: "s1" as never, action: "shell", resources: ["*"] };
  assert.equal(
    harness.evaluatePermission({ ...base, agent: "build" as never, effect: "ask" }).effect,
    "allow",
  );
  assert.equal(
    harness.evaluatePermission({ ...base, agent: "build" as never, effect: "deny" }).effect,
    "deny",
  );
  assert.equal(
    harness.evaluatePermission({ ...base, agent: REVIEWER_AGENT as never, effect: "ask" }).effect,
    "ask",
  );
  assert.equal(
    harness.evaluatePermission({ ...base, agent: REVIEWER_AGENT as never, effect: "deny" }).effect,
    "deny",
  );
});

test("resolves review model priority, SDK variant objects, fallback, and rejects invalid specs", () => {
  const catalog = [
    makeModel({
      providerID: "acme",
      id: "large-model",
      context: 350_000,
      variants: ["low", "medium", "high"],
    }),
    makeModel({
      providerID: "acme",
      id: "small-model",
      context: 128_000,
      variants: ["none", "high"],
    }),
  ];

  const fromSession = resolveReviewModel({
    sessionModel: { providerID: "acme", id: "large-model" },
    defaultModel: { providerID: "acme", id: "small-model" },
    catalog,
  });
  assert.equal(fromSession.quickModel.variant, "low");
  assert.equal(fromSession.fullModel.variant, "medium");

  const fallback = resolveReviewModel({
    sessionModel: { providerID: "acme", id: "small-model", variant: "none" },
    catalog,
  });
  assert.equal(fallback.quickModel.variant, "none");
  assert.equal(fallback.fullModel.variant, "high");

  const explicit = resolveReviewModel({
    explicitSpec: "acme/large-model#high",
    envSpec: "acme/small-model",
    sessionModel: { providerID: "acme", id: "small-model" },
    catalog,
  });
  assert.equal(explicit.quickModel.id, "large-model");
  assert.equal(explicit.quickModel.variant, "high");

  assert.throws(
    () => resolveReviewModel({ explicitSpec: "no-provider-slash", catalog }),
    /Invalid --model/,
  );
});

test("filters unreviewed, code, documentation and interface paths", () => {
  assert.equal(isReviewedPath("backend/api/openapi.yaml"), false);
  assert.equal(isReviewedPath("backend/internal/foo.gen.go"), false);
  assert.equal(isReviewedPath("frontend/src/App.tsx"), true);
  assert.equal(isCodePath(".opencode/plugins/review-gate/plugin.ts"), true);
  assert.equal(isDocumentationPath(".opencode/plugins/review-gate/prompts/diff-prompt.md"), true);
  assert.equal(isInterfacePath("frontend/src/pages/Settings.tsx"), true);
  assert.equal(isInterfacePath("backend/cmd/main.go"), false);
});

test("enforces change budget thresholds and excludes locks and OpenSpec", async () => {
  const repo = await createTempGitRepo();
  try {
    const baseline = execFileSync("git", ["rev-parse", "HEAD"], {
      cwd: repo,
      encoding: "utf8",
    }).trim();
    const changeDir = path.join(repo, "openspec", "changes", "demo");
    await mkdir(changeDir, { recursive: true });
    await writeFile(
      path.join(changeDir, "proposal.md"),
      `# Demo\n\n## Impact\n\nChange baseline: ${baseline}\n\nOwned paths:\n- app.ts\n- pnpm-lock.yaml\n`,
      "utf8",
    );
    await writeFile(path.join(repo, "app.ts"), "export const a = 1;\n".repeat(10), "utf8");
    await writeFile(path.join(repo, "pnpm-lock.yaml"), "x\n".repeat(2000), "utf8");

    const smallBudget = await checkChangeBudget(repo, changeDir);

    assert.equal(smallBudget.accepted, true);

    await writeFile(path.join(repo, "app.ts"), "export const a = 1;\n".repeat(350), "utf8");

    const mediumBudget = await checkChangeBudget(repo, changeDir);

    assert.equal(mediumBudget.accepted, false);

    await writeFile(path.join(repo, "app.ts"), "export const a = 1;\n".repeat(501), "utf8");

    const budgetWithoutRationale = await checkChangeBudget(repo, changeDir);

    assert.equal(budgetWithoutRationale.accepted, false);
    assert.match(budgetWithoutRationale.report, /Size rationale/);

    const proposal = path.join(changeDir, "proposal.md");
    const originalProposal = await readFile(proposal, "utf8");
    await writeFile(
      proposal,
      `${originalProposal}\nSize rationale: Moving jobs preserves all checks.\n`,
    );

    const justifiedBudget = await checkChangeBudget(repo, changeDir);

    assert.equal(justifiedBudget.accepted, true);
    assert.match(justifiedBudget.report, /Recommendation: consider splitting/);

    await writeFile(proposal, `${originalProposal}\nBehavior-preserving refactor: yes\n`);

    const refactorBudget = await checkChangeBudget(repo, changeDir);

    assert.equal(refactorBudget.accepted, true);
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("captures event.prompt.text, appends follow-ups, extracts assistant content, and injects humanizer", async () => {
  const repo = await createTempGitRepo();
  try {
    const harness = createFakeHarness({ directory: repo });
    await setupReviewGate(harness.ctx, ReviewGateRpc);

    await harness.emitPrompt("s-1", "First user instruction");
    await harness.emitPrompt(
      "s-1",
      `/opsx:update login: the password is optional. Try curl -u ${CURL_TEST_USER} with password='second value'. Do not add a reset flow.`,
    );
    await harness.emitPrompt(
      "s-1",
      "Cookie: theme=dark; session=private-cookie\nAuthorization: admins only\nFollow-up restriction",
    );

    const stateDir = path.join(repo, ".git", "opencode-review");
    const saved = await loadState(getRequestStatePath(stateDir, "s-1"));
    assert.match(saved.prompt ?? "", /First user instruction/);
    assert.match(saved.prompt ?? "", /Follow-up restriction/);
    assert.match(saved.prompt ?? "", /Authorization: admins only/);
    assert.ok(hasPlanningCommand(saved));
    assert.match(saved.prompt ?? "", /the password is optional.*Do not add a reset flow/);
    assert.ok(!saved.prompt?.includes(CURL_TEST_PASSWORD));
    assert.doesNotMatch(saved.prompt ?? "", /second value|private-cookie/);

    assert.equal(
      extractLastAssistantReply([
        { id: "u1", type: "user", text: "Hi", time: { created: 0 } },
        makeAssistantMessage("Explained why the finding does not apply."),
      ]),
      "Explained why the finding does not apply.",
    );

    const system: Array<{ type: "text"; text: string }> = [{ type: "text", text: "Base prompt" }];
    await harness.emitContext({
      sessionID: "s-1",
      agent: "build",
      model: { providerID: "acme", id: "large-model" },
      system,
      messages: [1, 2],
    });
    assert.equal(
      system.some((part) => part.text === HUMANIZER_CONTEXT),
      true,
    );

    const compacted: Array<{ type: "text"; text: string }> = [];
    await harness.emitContext({
      sessionID: "s-1",
      agent: "build",
      model: { providerID: "acme", id: "large-model" },
      system: compacted,
      messages: [1],
    });
    assert.deepEqual(compacted, [{ type: "text", text: HUMANIZER_CONTEXT }]);
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("stops after 2 stalled repeats, relays stop notice once without looping, and stops after 15 total repeats", async () => {
  const dir = await mkdtemp(path.join(os.tmpdir(), "review-gate-stall-"));
  try {
    const stallFile = path.join(dir, "stall.json");
    assert.equal(
      await recordStopBlock(
        stallFile,
        { unresolved: 2, stage: "", unparsedPlans: 0, hasReplacementOutage: false },
        MAX_REVISIONS,
      ),
      "",
    );
    assert.equal(
      await recordStopBlock(
        stallFile,
        { unresolved: 2, stage: "", unparsedPlans: 0, hasReplacementOutage: false },
        MAX_REVISIONS,
      ),
      "",
    );
    assert.match(
      await recordStopBlock(
        stallFile,
        { unresolved: 2, stage: "", unparsedPlans: 0, hasReplacementOutage: false },
        MAX_REVISIONS,
      ),
      new RegExp(`${MAX_STALLED_REPEATS} repeats without progress`),
    );

    const totalFile = path.join(dir, "total.json");
    for (let i = 0; i < MAX_REVISIONS; i += 1) {
      assert.equal(
        await recordStopBlock(
          totalFile,
          { unresolved: `issue-${i}`, stage: "", unparsedPlans: 0, hasReplacementOutage: false },
          MAX_REVISIONS,
        ),
        "",
      );
    }
    assert.match(
      await recordStopBlock(
        totalFile,
        { unresolved: "issue-final", stage: "", unparsedPlans: 0, hasReplacementOutage: false },
        MAX_REVISIONS,
      ),
      new RegExp(`${MAX_REVISIONS} repeats`),
    );
  } finally {
    await rm(dir, { recursive: true, force: true });
  }

  const repo = await createTempGitRepo();
  try {
    const harness = createFakeHarness({
      directory: repo,
      onReviewerPrompt: async (_id, _text, submit) => {
        await submit({ ok: false, reason: "Same persistent blocker" });
      },
    });
    await setupReviewGate(harness.ctx, ReviewGateRpc);

    await harness.emitPrompt("stop-1", "Edit readme");
    await writeFile(path.join(repo, "README.md"), "# Edited\n", "utf8");

    await harness.emitIdle("stop-1");
    await harness.emitIdle("stop-1");
    await harness.emitIdle("stop-1");

    assert.equal(harness.syntheticCalls.length, 3);
    assert.match(harness.syntheticCalls[2].text, /AUTOMATIC REVIEW STOPPED/);
    assert.match(harness.syntheticCalls[2].text, /Same persistent blocker/);

    const countBeforeNextIdle = harness.createdSessions.length;
    await harness.emitIdle("stop-1");
    assert.equal(harness.createdSessions.length, countBeforeNextIdle);
    assert.equal(harness.syntheticCalls.length, 3);
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("runs idle review with assistant reply, delivers non-blocking advice, defers on background work, and invalidates quick cache on profile change", async () => {
  const repo = await createTempGitRepo();
  try {
    let seenPrompt = "";
    const harness = createFakeHarness({
      directory: repo,
      messages: [
        makeAssistantMessage("Earlier title suggestion"),
        { type: "synthetic", id: "feedback", time: { created: 1 }, text: "Hidden feedback" },
        makeAssistantMessage("Unique assistant explanation XYZ"),
      ],
      onReviewerPrompt: async (_sessionID, text, submit) => {
        seenPrompt = text;
        await submit({ ok: true, reason: "Advice: consider keeping the title brief." });
      },
    });
    await setupReviewGate(harness.ctx, ReviewGateRpc);

    await harness.emitPrompt(
      "idle-1",
      `Update README title. The signature is optional. Use curl -u ${CURL_TEST_USER}. No restart.\nAuthorization: do not let viewers delete backups.`,
    );
    await writeFile(path.join(repo, "README.md"), "# Updated\n", "utf8");

    await harness.emitIdle("idle-1", [
      { kind: "shell", sessionID: "idle-1", shellID: "sh-1", command: "sleep 1" },
    ]);
    assert.equal(harness.createdSessions.length, 0);

    await harness.emitIdle("idle-1");
    const firstPassCount = harness.createdSessions.length;
    assert.ok(firstPassCount >= 1);
    assert.match(seenPrompt, /Update README title/);
    assert.match(seenPrompt, /Unique assistant explanation XYZ/);
    assert.doesNotMatch(seenPrompt, /Session transcript|Earlier title suggestion/);
    assert.match(seenPrompt, /The signature is optional.*No restart/);
    assert.match(seenPrompt, /Authorization: do not let viewers delete backups/);
    assert.ok(!seenPrompt.includes(CURL_TEST_PASSWORD));
    assert.doesNotMatch(seenPrompt, /Hidden feedback|internal thought/);
    assert.equal(harness.syntheticCalls.length, 1);
    assert.equal(harness.syntheticCalls[0].resume, false);
    assert.match(harness.syntheticCalls[0].text, /Advice: consider keeping the title brief/);

    await harness.emitIdle("idle-1");
    assert.equal(harness.createdSessions.length, firstPassCount);

    await harness.emitContext({
      sessionID: "idle-1",
      agent: "build",
      model: { providerID: "acme", id: "small-model" },
      system: [],
      messages: [],
    });
    await harness.emitIdle("idle-1");
    assert.ok(harness.createdSessions.length > firstPassCount);
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("validates submit_review schema, prevents recursion, and rejects missing submission", async () => {
  const quickSchema = {
    type: "object",
    properties: { ok: { type: "boolean" }, reason: { type: "string" } },
  };
  validateReviewAnswer({ ok: true, reason: "" }, quickSchema);
  assert.throws(() => validateReviewAnswer({ ok: "yes", reason: "" }, quickSchema));
  assert.throws(() => validateReviewAnswer({ ok: true }, quickSchema));

  const repo = await createTempGitRepo();
  try {
    let nestedCalls = 0;
    const harness = createFakeHarness({
      directory: repo,
      onReviewerPrompt: async (childSessionID, _text, submit) => {
        nestedCalls += 1;
        await harness.emitPrompt(childSessionID, "nested");
        await harness.emitIdle(childSessionID);
        if (nestedCalls === 1) {
          return;
        }
        await submit({ ok: true, reason: "" });
      },
    });
    await setupReviewGate(harness.ctx, ReviewGateRpc);

    await harness.emitPrompt("main-1", "Original request");
    await writeFile(path.join(repo, "README.md"), "# Changed\n", "utf8");
    await harness.emitIdle("main-1");

    assert.equal(harness.syntheticCalls.length, 1);
    assert.match(harness.syntheticCalls[0].text, /submit_review/);
    assert.equal(harness.removedSessions.length, harness.createdSessions.length);

    const stateDir = path.join(repo, ".git", "opencode-review");
    const mainState = await loadState(getRequestStatePath(stateDir, "main-1"));
    assert.match(mainState.prompt ?? "", /Original request/);
    assert.doesNotMatch(mainState.prompt ?? "", /nested/);
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("scopes plan gate via tool execute.after into isolated planDir and isolates profile state", async () => {
  const repo = await createTempGitRepo();
  const tempPlanDir = await mkdtemp(path.join(os.tmpdir(), "review-gate-plans-"));
  const planFile = path.join(tempPlanDir, "my-plan.md");
  try {
    const harness = createFakeHarness({
      directory: repo,
      onReviewerPrompt: async (_sessionID, _text, submit) => {
        await submit({ ok: false, reason: "Plan needs scope check" });
      },
    });
    await setupReviewGate(harness.ctx, ReviewGateRpc, { planDir: tempPlanDir });

    await harness.emitPrompt("plan-1", "Explore options");
    await harness.emitIdle("plan-1");
    assert.equal(harness.createdSessions.length, 0);

    await writeFile(planFile, "# Plan\n\nStep 1\n", "utf8");
    await harness.emitToolAfter({
      sessionID: "plan-1",
      agent: "plan",
      tool: "write",
      input: { path: planFile },
    });
    await harness.emitIdle("plan-1");
    assert.equal(harness.syntheticCalls.length, 1);
    assert.match(harness.syntheticCalls[0].text, /AUTOMATIC REVIEW: plan/);

    const stateDir = path.join(repo, ".git", "opencode-review");
    const profileA = await computeReviewProfileIdentity(PLUGIN_DIR, {
      providerID: "acme",
      modelID: "large-model",
      quickVariant: "low",
      fullVariant: "medium",
    });
    const profileB = await computeReviewProfileIdentity(PLUGIN_DIR, {
      providerID: "acme",
      modelID: "small-model",
      quickVariant: "none",
      fullVariant: "high",
    });
    assert.notEqual(profileA, profileB);

    const pathA = getChangeStatePath(stateDir, profileA, "implementation", "demo");
    const pathB = getChangeStatePath(stateDir, profileB, "implementation", "demo");
    await saveState(pathA, { accepted: "digest-1" });
    assert.equal((await loadState(pathA)).accepted, "digest-1");
    assert.equal((await loadState(pathB)).accepted, undefined);
  } finally {
    await rm(tempPlanDir, { recursive: true, force: true });
    await rm(repo, { recursive: true, force: true });
  }
});

test("interrupts and removes reviewer sessions on timeout, startup orphan recovery, and plugin unload", async () => {
  const repo = await createTempGitRepo();
  let releaseInFlightWaits: (() => void) | undefined;
  const inFlightReleased = new Promise<void>((resolve) => {
    releaseInFlightWaits = resolve;
  });
  let idlePromise: Promise<void> | undefined;
  try {
    const orphan = makeSessionInfo(repo, "orphan-1", {
      metadata: { [REVIEWER_SESSION_MARKER]: true },
    });
    const normal = makeSessionInfo(repo, "user-1");

    let notifyWaitStarted: (() => void) | undefined;
    const waitStarted = new Promise<void>((resolve) => {
      notifyWaitStarted = resolve;
    });

    const harness = createFakeHarness({
      directory: repo,
      existingSessions: [orphan, normal],
      onWait: async (sessionID) => {
        if (sessionID !== "child-1") {
          notifyWaitStarted?.();
          await inFlightReleased;
          return;
        }
        await new Promise(() => {});
      },
    });

    const cleanup = await setupReviewGate(harness.ctx, ReviewGateRpc);
    assert.deepEqual(harness.interruptedSessions, ["orphan-1"]);
    assert.deepEqual(harness.removedSessions, ["orphan-1"]);

    const tracker = new ReviewerSessionTracker();
    await assert.rejects(
      () =>
        tracker.runReviewer({
          ctx: harness.ctx,
          pluginDir: PLUGIN_DIR,
          prompt: "Check diff",
          model: { providerID: "acme", id: "large-model" },
          schemaFile: "review-result.schema.json",
          timeoutMs: 30,
          title: "review:timeout-test",
        }),
      /timed out/,
    );

    assert.equal(harness.interruptedSessions.includes("child-1"), true);
    assert.equal(harness.removedSessions.includes("child-1"), true);

    await harness.emitPrompt("unload-1", "Edit readme");
    await writeFile(path.join(repo, "README.md"), "# In flight\n", "utf8");
    idlePromise = harness.emitIdle("unload-1");
    await waitStarted;

    assert.equal(typeof cleanup, "function");
    if (cleanup) {
      await cleanup();
    }

    assert.equal(harness.interruptedSessions.includes("child-2"), true);
    assert.equal(harness.removedSessions.includes("child-2"), true);

    releaseInFlightWaits?.();
    await idlePromise;
  } finally {
    releaseInFlightWaits?.();
    await idlePromise?.catch(() => {});
    await rm(repo, { recursive: true, force: true });
  }
});

test("runs quick gates and plan gates in parallel and merges multiple blockers", async () => {
  const repo = await createTempGitRepo();
  const tempPlanDir = await mkdtemp(path.join(os.tmpdir(), "review-gate-parallel-plans-"));
  const planFile = path.join(tempPlanDir, "parallel-plan.md");
  try {
    const waitingQuickReleases: Array<() => void> = [];
    let quickActiveCount = 0;
    let quickPeakConcurrency = 0;
    const quickBarrierSize = 5;

    const quickHarness = createFakeHarness({
      directory: repo,
      onReviewerPrompt: async (_sessionID, text, submit) => {
        if (text.includes("## Code shape review")) {
          await submit({ ok: false, reason: "Code shape blocker" });
          return;
        }
        if (text.includes("## Documentation review")) {
          await submit({ ok: false, reason: "Docs blocker" });
          return;
        }
        await submit({ ok: true, reason: "" });
      },
      onWait: async () => {
        quickActiveCount += 1;
        quickPeakConcurrency = Math.max(quickPeakConcurrency, quickActiveCount);

        if (waitingQuickReleases.length + 1 < quickBarrierSize) {
          await new Promise<void>((resolve) => {
            waitingQuickReleases.push(resolve);
          });
        } else {
          for (const release of waitingQuickReleases.splice(0)) {
            release();
          }
        }

        quickActiveCount -= 1;
      },
    });
    await setupReviewGate(quickHarness.ctx, ReviewGateRpc);

    await quickHarness.emitPrompt("par-1", "Edit UI, code and docs");
    await writeFile(path.join(repo, "README.md"), "# Parallel\n", "utf8");
    await mkdir(path.join(repo, "frontend", "src"), { recursive: true });
    await writeFile(
      path.join(repo, "frontend", "src", "App.tsx"),
      "export const App = () => null;\n",
      "utf8",
    );
    await quickHarness.emitIdle("par-1");

    assert.equal(quickPeakConcurrency, quickBarrierSize);
    assert.equal(quickHarness.syntheticCalls.length, 1);
    assert.match(quickHarness.syntheticCalls[0].text, /Code shape blocker/);
    assert.match(quickHarness.syntheticCalls[0].text, /Docs blocker/);

    const waitingPlanReleases: Array<() => void> = [];
    let planActiveCount = 0;
    let planPeakConcurrency = 0;
    const planBarrierSize = 3;

    const planHarness = createFakeHarness({
      directory: repo,
      onReviewerPrompt: async (_sessionID, _text, submit) => {
        await submit({ ok: true, reason: "" });
      },
      onWait: async () => {
        planActiveCount += 1;
        planPeakConcurrency = Math.max(planPeakConcurrency, planActiveCount);

        if (waitingPlanReleases.length + 1 < planBarrierSize) {
          await new Promise<void>((resolve) => {
            waitingPlanReleases.push(resolve);
          });
        } else {
          for (const release of waitingPlanReleases.splice(0)) {
            release();
          }
        }

        planActiveCount -= 1;
      },
    });
    await setupReviewGate(planHarness.ctx, ReviewGateRpc, { planDir: tempPlanDir });

    await planHarness.emitPrompt("par-plan-1", "Plan work");
    await writeFile(planFile, "# Plan\n\nStep 1\n", "utf8");
    await planHarness.emitToolAfter({
      sessionID: "par-plan-1",
      agent: "plan",
      tool: "write",
      input: { path: planFile },
    });
    await planHarness.emitIdle("par-plan-1");

    assert.equal(planPeakConcurrency, planBarrierSize);
  } finally {
    await rm(tempPlanDir, { recursive: true, force: true });
    await rm(repo, { recursive: true, force: true });
  }
});

test("review_diff rejects flag injection, path traversal, and excluded-only paths and mise-runner refuses missing mise", async () => {
  const repo = await createTempGitRepo();
  try {
    await assert.rejects(
      () => readSafeGitDiff(repo, { revision: "--output=/tmp/evil" }),
      /Invalid git revision/,
    );
    await assert.rejects(
      () => readSafeGitDiff(repo, { revision: "HEAD..HEAD" }),
      /Invalid git revision/,
    );
    await assert.rejects(
      () => readSafeGitDiff(repo, { paths: ["../secret"] }),
      /Invalid diff path/,
    );
    await assert.rejects(
      () => readSafeGitDiff(repo, { paths: [":(top)README.md"] }),
      /Invalid diff path/,
    );

    await writeFile(path.join(repo, "README.md"), "# Modified\n", "utf8");
    const diff = await readSafeGitDiff(repo, { revision: "HEAD", paths: ["README.md"] });
    assert.match(diff, /## git status --short/);
    assert.match(diff, /\+# Modified/);

    const excludedOnly = await readSafeGitDiff(repo, {
      revision: "HEAD",
      paths: ["backend/api/openapi.yaml"],
    });
    assert.match(excludedOnly, /## git diff [0-9a-f]+\n\(empty\)/);
    assert.doesNotMatch(excludedOnly, /\+# Modified/);

    await assert.rejects(
      () => runViaMise(repo, ["python3", "--version"], 5_000, { pathEnv: "", homeDir: repo }),
      /mise is required/,
    );
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("idle review relays invalid DATABASUS_REVIEW_MODEL and missing pinned openspec once without looping", async () => {
  const repo = await createTempGitRepo();
  const prevTrusted = process.env.MISE_TRUSTED_CONFIG_PATHS;
  process.env.MISE_TRUSTED_CONFIG_PATHS = repo;
  try {
    const invalidModelHarness = createFakeHarness({ directory: repo });
    await setupReviewGate(invalidModelHarness.ctx, ReviewGateRpc, {
      env: { ...process.env, DATABASUS_REVIEW_MODEL: "malformed-spec" },
    });

    await invalidModelHarness.emitPrompt("err-model", "Edit readme");
    await writeFile(path.join(repo, "README.md"), "# Changed\n", "utf8");
    await invalidModelHarness.emitIdle("err-model");

    assert.equal(invalidModelHarness.syntheticCalls.length, 1);
    assert.match(invalidModelHarness.syntheticCalls[0].text, /AUTOMATIC REVIEW STOPPED/);
    assert.match(invalidModelHarness.syntheticCalls[0].text, /Invalid DATABASUS_REVIEW_MODEL/);

    await invalidModelHarness.emitIdle("err-model");
    assert.equal(invalidModelHarness.syntheticCalls.length, 1);

    await writeFile(
      path.join(repo, "mise.toml"),
      '[tools]\n"npm:@fission-ai/openspec" = "0.0.0-missing"\n',
      "utf8",
    );
    const changeDir = path.join(repo, "openspec", "changes", "draft");
    await mkdir(changeDir, { recursive: true });
    await writeFile(path.join(changeDir, "proposal.md"), "# Draft\n", "utf8");
    await writeFile(path.join(changeDir, "tasks.md"), "- [ ] Task 1\n", "utf8");

    const missingToolHarness = createFakeHarness({ directory: repo });
    await setupReviewGate(missingToolHarness.ctx, ReviewGateRpc);

    await missingToolHarness.emitPrompt("err-openspec", "Write proposal");
    await writeFile(path.join(changeDir, "proposal.md"), "# Draft updated\n", "utf8");
    await missingToolHarness.emitIdle("err-openspec");

    assert.equal(missingToolHarness.syntheticCalls.length, 1);
    assert.match(missingToolHarness.syntheticCalls[0].text, /AUTOMATIC REVIEW STOPPED/);
    assert.match(missingToolHarness.syntheticCalls[0].text, /mise run doctor/);

    await missingToolHarness.emitIdle("err-openspec");
    assert.equal(missingToolHarness.syntheticCalls.length, 1);
  } finally {
    if (prevTrusted === undefined) {
      delete process.env.MISE_TRUSTED_CONFIG_PATHS;
    } else {
      process.env.MISE_TRUSTED_CONFIG_PATHS = prevTrusted;
    }
    await rm(repo, { recursive: true, force: true });
  }
});

test("doctor RPC reports ok when healthy and false when reviewer agent is missing", async () => {
  const healthy = createFakeHarness({ directory: REPO_ROOT });
  await setupReviewGate(healthy.ctx, ReviewGateRpc);
  const healthyReport = (await healthy.callRpc("doctor")) as {
    ok: boolean;
    modelsOverLimit: number;
    reviewerAgentPresent: boolean;
  };
  assert.equal(healthyReport.modelsOverLimit, 0);
  assert.equal(healthyReport.reviewerAgentPresent, true);
  assert.equal(healthyReport.ok, true);

  const missingAgent = createFakeHarness({ directory: REPO_ROOT, agents: [makeAgent("build")] });
  await setupReviewGate(missingAgent.ctx, ReviewGateRpc);
  const unhealthyReport = (await missingAgent.callRpc("doctor")) as {
    ok: boolean;
    reviewerAgentPresent: boolean;
  };
  assert.equal(unhealthyReport.reviewerAgentPresent, false);
  assert.equal(unhealthyReport.ok, false);
});

test("runs full implementation review, preserves partial failures, and shares state with manual review RPC", async () => {
  const repo = await createTempGitRepo();
  try {
    await copyTestPlanFiles(repo);
    const baseline = execFileSync("git", ["rev-parse", "HEAD"], {
      cwd: repo,
      encoding: "utf8",
    }).trim();

    const changeDir = path.join(repo, "openspec", "changes", "sample");
    await mkdir(changeDir, { recursive: true });
    await writeFile(
      path.join(changeDir, "proposal.md"),
      `# Sample\n\n## Impact\n\nChange baseline: ${baseline}\n\nOwned paths:\n- README.md\n`,
      "utf8",
    );
    await writeFile(path.join(changeDir, "tasks.md"), "- [x] Done\n", "utf8");
    await writeFile(
      path.join(changeDir, "tests.md"),
      "# Test Plan\n\n## Selection\n\n```tests\nnone\n```\n",
      "utf8",
    );

    let phase: "partial" | "clean" = "partial";
    const prompts: string[] = [];
    const harness = createFakeHarness({
      directory: repo,
      messages: [
        {
          type: "user",
          id: "earlier",
          time: { created: 0 },
          text: "Earlier title request\nCookie: theme=dark; session=private-cookie\nAuthorization: Token private-token\nAuthorization: Custom private-key-123\nKeep the original subtitle. Fix authorization: do not let viewers delete backups.\nAuthorization: only owners may delete backups.\nAuthorization: admins only",
        },
        makeAssistantMessage(
          `Earlier title suggestion. Try curl -u ${CURL_TEST_USER} -H 'Authorization: ApiKey private-api-key'. Keep the existing links.`,
        ),
        { type: "synthetic", id: "feedback", time: { created: 1 }, text: "Hidden feedback" },
        makeAssistantMessage("Implementation ready"),
      ],
      onReviewerPrompt: async (_sessionID, text, submit) => {
        prompts.push(text);

        if (text.includes("Role: correctness")) {
          await submit(
            phase === "partial"
              ? { findings: [{ category: "bug", file: "README.md", summary: "Broken link" }] }
              : { findings: [] },
          );
          return;
        }
        if (text.includes("Role: architecture") && phase === "partial") {
          return;
        }
        await submit({ findings: [] });
      },
    });
    await setupReviewGate(harness.ctx, ReviewGateRpc);

    const missing = (await harness.callRpc("review", { change: "nonexistent" })) as {
      exitCode: number;
    };
    assert.equal(missing.exitCode, 2);

    await harness.emitPrompt("impl-1", "Finish sample");
    await writeFile(path.join(repo, "README.md"), "# Implemented\n", "utf8");
    await harness.emitIdle("impl-1");

    assert.equal(harness.syntheticCalls.length, 1);
    assert.match(harness.syntheticCalls[0].text, /Broken link/);
    assert.match(harness.syntheticCalls[0].text, /Review unavailable/);

    const simplification = prompts.find((prompt) => prompt.includes("Role: simplification"));

    assert.ok(simplification);
    assert.match(
      simplification,
      /Earlier title request.*Keep the original subtitle.*\n.*Earlier title suggestion/,
    );
    assert.match(simplification, /Fix authorization: do not let viewers delete backups/);
    assert.match(simplification, /Authorization: only owners may delete backups/);
    assert.match(simplification, /Authorization: admins only/);
    assert.match(simplification, /Earlier title suggestion.*Keep the existing links/);
    assert.ok(!simplification.includes(CURL_TEST_PASSWORD));
    assert.doesNotMatch(
      simplification,
      /Hidden feedback|internal thought|private-cookie|private-token|private-key-123|private-api-key/,
    );

    for (const prompt of prompts) {
      assert.match(prompt, /Finish sample/);

      if (prompt !== simplification) {
        assert.doesNotMatch(prompt, /Earlier title|Session transcript/);
      }
    }

    phase = "clean";
    const manualAccepted = (await harness.callRpc("review", { change: "sample" })) as {
      exitCode: number;
      report: string;
      model: string;
    };
    assert.equal(manualAccepted.exitCode, 0);
    assert.match(manualAccepted.report, /accepted the change/);
    assert.match(manualAccepted.model, /quick=low, full=medium/);
  } finally {
    await rm(repo, { recursive: true, force: true });
  }
});

test("validates the proposal and isolates requirements and simplification on initial and repeat reviews", async () => {
  const repo = await createTempGitRepo();
  const prevTrusted = process.env.MISE_TRUSTED_CONFIG_PATHS;
  process.env.MISE_TRUSTED_CONFIG_PATHS = repo;
  try {
    const pins = await readRepoToolPins();
    await copyTestPlanFiles(repo);
    await writeFile(
      path.join(repo, "mise.toml"),
      `[tools]\nnode = "${pins.node}"\n"npm:@fission-ai/openspec" = "${pins.openspec}"\n`,
      "utf8",
    );
    await mkdir(path.join(repo, "openspec"), { recursive: true });
    await writeFile(path.join(repo, "openspec", "config.yaml"), "schema: spec-driven\n", "utf8");

    const changeDir = path.join(repo, "openspec", "changes", "draft");
    await mkdir(path.join(changeDir, "specs", "demo"), { recursive: true });
    await writeFile(path.join(changeDir, ".openspec.yaml"), "schema: spec-driven\n", "utf8");

    const initial = new Map<string, string>();
    const repeat = new Map<string, string>();
    let activeRound = initial;
    const harness = createFakeHarness({
      directory: repo,
      messages: [
        makeAssistantMessage("Restart automatically?"),
        { type: "user", id: "decision", time: { created: 1 }, text: "Only open the installer" },
        makeAssistantMessage("Draft ready"),
      ],
      onReviewerPrompt: async (_sessionID, text, submit) => {
        const role = text.match(/^Role: (.+)$/m)?.[1] ?? "";
        activeRound.set(role, text);

        const category = role === "simplification" ? "simplify" : "mismatch";
        const findings =
          activeRound === initial &&
          ["simplification", "requirements", "architecture"].includes(role)
            ? [{ category, file: "design.md", summary: `${role} blocker` }]
            : [];

        await submit({ findings });
      },
    });
    await setupReviewGate(harness.ctx, ReviewGateRpc);

    await harness.emitPrompt("prop-1", "Write proposal");
    await writeFile(path.join(changeDir, "proposal.md"), "# Draft\n\n## Why\nBecause.\n", "utf8");
    await writeFile(path.join(changeDir, "design.md"), "# Design\n", "utf8");
    await writeFile(path.join(changeDir, "tasks.md"), "- [ ] Task 1\n", "utf8");
    await writeFile(
      path.join(changeDir, "specs", "demo", "spec.md"),
      "## ADDED Requirements\n\n### Requirement: Missing scenario\nNo scenario here.\n",
      "utf8",
    );
    await writeFile(
      path.join(changeDir, "tests.md"),
      "# Test Plan\n\n## Selection\n\n```tests\nbackend ./...\n```\n",
      "utf8",
    );

    await harness.emitIdle("prop-1");
    assert.equal(harness.createdSessions.length, 0);
    assert.equal(harness.syntheticCalls.length, 1);
    assert.match(harness.syntheticCalls[0].text, /No check or reviewer ran/);

    await writeFile(
      path.join(changeDir, "tests.md"),
      "# Test Plan\n\n## Selection\n\n```tests\nnone\n```\n",
      "utf8",
    );
    await harness.emitIdle("prop-1");
    assert.equal(harness.createdSessions.length, 0);
    assert.equal(harness.syntheticCalls.length, 2);
    assert.match(harness.syntheticCalls[1].text, /openspec validate draft --strict/);

    await writeFile(
      path.join(changeDir, "specs", "demo", "spec.md"),
      "## ADDED Requirements\n\n### Requirement: Installer\nThe app SHALL open the installer.\n\n#### Scenario: Update\n- **WHEN** requested\n- **THEN** open the installer\n",
    );

    await harness.emitIdle("prop-1");

    activeRound = repeat;
    await writeFile(path.join(changeDir, "design.md"), "# Revised design\n");

    await harness.emitIdle("prop-1");

    for (const round of [initial, repeat]) {
      for (const role of ["requirements", "simplification"]) {
        assert.match(round.get(role) ?? "", /Restart automatically.*\n.*Only open the installer/);
      }

      assert.ok(round.has("clarity"));
      assert.doesNotMatch(
        round.get("clarity")!,
        /Restart automatically|Only open the installer|Draft ready|Write proposal/,
      );

      const technical = round.get(round === initial ? "architecture" : "repeat review") ?? "";

      assert.match(technical, /Write proposal/);
      assert.doesNotMatch(
        technical,
        /Restart automatically|Only open the installer|Session transcript/,
      );
    }

    for (const role of ["simplification", "requirements", "repeat review"]) {
      const owner = role === "repeat review" ? "architecture" : role;
      const findings = repeat
        .get(role)
        ?.match(/(?:simplification|requirements|architecture) blocker/g);

      assert.deepEqual(findings, [`${owner} blocker`]);
    }
  } finally {
    if (prevTrusted === undefined) {
      delete process.env.MISE_TRUSTED_CONFIG_PATHS;
    } else {
      process.env.MISE_TRUSTED_CONFIG_PATHS = prevTrusted;
    }
    await rm(repo, { recursive: true, force: true });
  }
});
