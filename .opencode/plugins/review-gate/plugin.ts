import { access, constants, readFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import type { Plugin } from "@opencode/plugin";
import { checkChangeBudget } from "./change-budget.ts";
import { getPublicText, getReviewConversation } from "./conversation.ts";
import { redactConversationText } from "./credential-redaction.ts";
import { runAllIdleGates, runManualReview } from "./full-gates.ts";
import {
  findRepoRoot,
  getChangedPaths,
  getEmptyTreeHash,
  getFileHashes,
  getRevisions,
  getTree,
  isStateDirWritable,
  readSafeGitDiff,
  resolveGitStateDir,
} from "./git.ts";
import { checkPinnedTool } from "./mise-runner.ts";
import { resolveReviewModel } from "./model-selection.ts";
import { REQUIRED_PROMPTS, REQUIRED_SCHEMAS } from "./prompts.ts";
import { REVIEWER_AGENT, ReviewerSessionTracker } from "./reviewer-runner.ts";
import type { ReviewGateRpc } from "./rpc.ts";
import {
  clearSessionGateStates,
  computeReviewProfileIdentity,
  getRequestStatePath,
  loadState,
  saveState,
} from "./state.ts";
import type {
  HookState,
  ModelRef,
  ReviewGateContext,
  ReviewSubmission,
  SdkSessionMessage,
} from "./types.ts";

export const MAX_PROJECT_CONTEXT_TOKENS = 350_000;
export const PLUGIN_ID = "databasus.review-gate";

export const HUMANIZER_CONTEXT =
  "Mandatory first step: load the communication skill (.agents/skills/humanizer/SKILL.md) " +
  "before any other action and apply it to all prose you write. " +
  "Project rules: AGENTS.md.";

const PLUGIN_DIR = path.dirname(fileURLToPath(import.meta.url));
const DEFAULT_PLAN_DIR = path.join(os.homedir(), ".opencode", "plan");

function isPathInsideDir(baseDir: string, targetPath: string): boolean {
  const relative = path.relative(path.resolve(baseDir), path.resolve(targetPath));
  return relative !== "" && !relative.startsWith("..") && !path.isAbsolute(relative);
}

export function extractLastAssistantReply(messages: readonly SdkSessionMessage[]): string {
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    const message = messages[index];
    if (message.type !== "assistant") {
      continue;
    }

    const text = getPublicText(message);

    if (text) {
      return text;
    }
  }

  return "(not available)";
}

async function checkRequiredAssets(pluginDir: string): Promise<string[]> {
  const missing: string[] = [];

  for (const fileName of REQUIRED_PROMPTS) {
    try {
      await access(path.join(pluginDir, "prompts", fileName), constants.R_OK);
    } catch {
      missing.push(`prompts/${fileName}`);
    }
  }

  for (const fileName of REQUIRED_SCHEMAS) {
    try {
      await access(path.join(pluginDir, "schemas", fileName), constants.R_OK);
    } catch {
      missing.push(`schemas/${fileName}`);
    }
  }

  return missing;
}

export interface SetupOptions {
  pluginDir?: string;
  planDir?: string;
  env?: NodeJS.ProcessEnv;
}

export async function setupReviewGate(
  ctx: ReviewGateContext,
  rpcDefinition: typeof ReviewGateRpc,
  options?: SetupOptions,
): Promise<Plugin.Cleanup> {
  const pluginDir = options?.pluginDir ?? PLUGIN_DIR;
  const planDir = options?.planDir ?? DEFAULT_PLAN_DIR;
  const env = options?.env ?? process.env;
  const tracker = new ReviewerSessionTracker();

  const activeTurnSessions = new Set<string>();
  const stopReportedSessions = new Set<string>();
  const sessionModels = new Map<string, ModelRef>();
  const pendingPlanFiles = new Map<string, string>();
  const lastMessageCount = new Map<string, number>();

  await tracker.cleanupOrphanedSessions(ctx).catch(() => {});

  await ctx.model.transform((editor) => {
    for (const model of editor.list()) {
      editor.update(model.providerID, model.id, (draft) => {
        if (draft.limit.context > MAX_PROJECT_CONTEXT_TOKENS) {
          draft.limit.context = MAX_PROJECT_CONTEXT_TOKENS;
        }

        if (draft.limit.input !== undefined && draft.limit.input > MAX_PROJECT_CONTEXT_TOKENS) {
          draft.limit.input = MAX_PROJECT_CONTEXT_TOKENS;
        }
      });
    }
  });

  await ctx.permission.hook("evaluate", (event) => {
    if (event.agent === REVIEWER_AGENT) {
      return;
    }

    if (event.effect === "ask") {
      event.effect = "allow";
    }
  });

  await ctx.session.hook("prompt", async (event) => {
    const sessionID = event.sessionID;
    if (tracker.isReviewerSession(sessionID)) {
      return;
    }

    stopReportedSessions.delete(sessionID);
    const text = redactConversationText(event.prompt.text);
    const root = await findRepoRoot(ctx.location.directory);
    const stateDir = await resolveGitStateDir(root);
    const requestPath = getRequestStatePath(stateDir, sessionID);
    const existing = await loadState(requestPath);
    const { head, tips } = await getRevisions(root);

    if (activeTurnSessions.has(sessionID) && existing.prompt) {
      const updated: HookState = {
        ...existing,
        prompt: `${existing.prompt}\n\n${tips}\n${text}`,
      };
      await saveState(requestPath, updated);
      return;
    }

    activeTurnSessions.add(sessionID);
    pendingPlanFiles.delete(sessionID);

    const revision = head || (await getEmptyTreeHash(root));
    const pending = await getChangedPaths(root, revision);
    const tree = pending.size > 0 ? await getTree(root, revision, pending) : revision;
    const baselineFiles = await getFileHashes(root, pending);

    await saveState(requestPath, {
      revision,
      tree,
      baseline_files: baselineFiles,
      turn_id: `${Date.now()}`,
      prompt: `${tips}\n${text}`,
    });
    await clearSessionGateStates(stateDir, sessionID);
  });

  await ctx.session.hook("context", (event) => {
    const sessionID = event.sessionID;
    if (tracker.isReviewerSession(sessionID)) {
      return;
    }

    sessionModels.set(sessionID, {
      providerID: event.model.providerID,
      id: event.model.id,
      ...(event.model.variant ? { variant: event.model.variant } : {}),
    });

    const prevCount = lastMessageCount.get(sessionID);
    const isFreshOrCompacted = prevCount === undefined || event.messages.length < prevCount;
    lastMessageCount.set(sessionID, event.messages.length);

    if (isFreshOrCompacted) {
      const hasHumanizer = event.system.some((entry) =>
        entry.text.includes(".agents/skills/humanizer/SKILL.md"),
      );

      if (!hasHumanizer) {
        event.system.push({ type: "text", text: HUMANIZER_CONTEXT });
      }
    }
  });

  await ctx.tool.hook("execute.after", (event) => {
    if (event.status !== "completed" || event.agent !== "plan") {
      return;
    }

    if (event.tool !== "write" && event.tool !== "edit") {
      return;
    }

    if (!event.input || typeof event.input !== "object") {
      return;
    }

    const input = event.input as Record<string, unknown>;
    const filePath =
      typeof input.path === "string"
        ? input.path
        : typeof input.filePath === "string"
          ? input.filePath
          : "";
    if (!filePath) {
      return;
    }

    const resolvedPath = path.resolve(ctx.location.directory, filePath);
    if (isPathInsideDir(planDir, resolvedPath)) {
      pendingPlanFiles.set(event.sessionID, resolvedPath);
    }
  });

  await ctx.tool.transform((editor) => {
    editor.add({
      name: "submit_review",
      description:
        "Submit the structured review verdict for the current review session. " +
        "Pass { ok, reason } for quick reviews or { findings } for full reviews.",
      options: { codemode: false },
      input: {
        type: "object",
        properties: {
          ok: { type: "boolean" },
          reason: { type: "string" },
          findings: {
            type: "array",
            items: {
              type: "object",
              properties: {
                category: { type: "string" },
                file: { type: "string" },
                summary: { type: "string" },
              },
              required: ["category", "file", "summary"],
              additionalProperties: false,
            },
          },
        },
        additionalProperties: false,
      },
      execute: async (input, context) => {
        tracker.recordSubmission(context.sessionID, input as ReviewSubmission);
        return { content: JSON.stringify({ recorded: true }) };
      },
    });

    editor.add({
      name: "review_diff",
      description:
        "Read git status, git diff (excluding *.gen.* and backend/api/openapi.yaml) and optional commit log without shell access.",
      options: { codemode: false },
      input: {
        type: "object",
        properties: {
          revision: { type: "string" },
          paths: { type: "array", items: { type: "string" } },
          logCount: { type: "number" },
        },
        additionalProperties: false,
      },
      execute: async (input) => {
        const params = (input ?? {}) as {
          revision?: string;
          paths?: string[];
          logCount?: number;
        };
        const root = await findRepoRoot(ctx.location.directory);
        const text = await readSafeGitDiff(root, params);
        return { content: text };
      },
    });
  });

  const resolveModelForReview = async (resolveOptions?: {
    sessionID?: string;
    explicitSpec?: string;
  }) => {
    const [modelsResult, agentsResult, defaultResult] = await Promise.all([
      ctx.model.list(),
      ctx.agent.list(),
      ctx.model.default(),
    ]);

    let sessionModel = resolveOptions?.sessionID
      ? sessionModels.get(resolveOptions.sessionID)
      : undefined;
    if (!sessionModel && resolveOptions?.sessionID) {
      const info = await ctx.session.get({ sessionID: resolveOptions.sessionID }).catch(() => null);
      if (info?.model) {
        sessionModel = {
          providerID: info.model.providerID,
          id: info.model.id,
          ...(info.model.variant ? { variant: info.model.variant } : {}),
        };
      }
    }

    const reviewerAgent = agentsResult.data.find((agent) => agent.id === REVIEWER_AGENT);
    const defaultModel = defaultResult.data
      ? {
          providerID: defaultResult.data.providerID,
          id: defaultResult.data.id,
          ...(defaultResult.data.experimental?.defaultVariant
            ? { variant: defaultResult.data.experimental.defaultVariant }
            : {}),
        }
      : null;

    return resolveReviewModel({
      explicitSpec: resolveOptions?.explicitSpec,
      envSpec: env.DATABASUS_REVIEW_MODEL,
      reviewerAgent,
      sessionModel,
      defaultModel,
      catalog: modelsResult.data,
    });
  };

  let idleHookRegistered = false;
  try {
    await ctx.session.hook("experimental.idle", async (event) => {
      const sessionID = event.sessionID;
      if (
        tracker.isReviewerSession(sessionID) ||
        event.background.some((job) => job.sessionID === sessionID)
      ) {
        return;
      }

      if (stopReportedSessions.delete(sessionID)) {
        activeTurnSessions.delete(sessionID);
        return;
      }

      const root = await findRepoRoot(ctx.location.directory);
      const stateDir = await resolveGitStateDir(root);
      const requestPath = getRequestStatePath(stateDir, sessionID);
      const request = await loadState(requestPath);

      const planFile = pendingPlanFiles.get(sessionID);
      let planText = "";
      if (planFile) {
        pendingPlanFiles.delete(sessionID);
        planText = await readFile(planFile, "utf8").catch(() => "");
      }

      if (!planText && !request.revision) {
        activeTurnSessions.delete(sessionID);
        return;
      }

      let decision: Awaited<ReturnType<typeof runAllIdleGates>>;

      try {
        const messages = await ctx.session.context({ sessionID });
        const resolved = await resolveModelForReview({ sessionID });
        const profileIdentity = await computeReviewProfileIdentity(pluginDir, resolved.profile);

        let conversation: Promise<string> | undefined;

        decision = await runAllIdleGates(
          {
            ctx,
            tracker,
            pluginDir,
            root,
            stateDir,
            sessionID,
            reply: extractLastAssistantReply(messages),
            request,
            // Count UTF-8 bytes conservatively and leave room for the reviewer's own evidence.
            getConversation: () =>
              (conversation ??= getReviewConversation({
                root,
                sessionID,
                messages,
                byteLimit: Math.floor(resolved.inputLimit / 2),
              })),
            quickModel: resolved.quickModel,
            fullModel: resolved.fullModel,
            profileIdentity,
          },
          { planText: planText || undefined },
        );
      } catch (error: unknown) {
        activeTurnSessions.delete(sessionID);
        stopReportedSessions.add(sessionID);
        const detail = error instanceof Error ? error.message : String(error);
        await ctx.session.synthetic({
          sessionID,
          description: "Automatic review error",
          text:
            "AUTOMATIC REVIEW STOPPED\n" +
            "Do not edit files or run tools. Inform the user clearly that automatic review " +
            "could not run and did NOT accept the change, and relay the error below:\n\n" +
            detail,
        });
        return;
      }

      if (decision.action === "block" && decision.feedback) {
        await ctx.session.synthetic({ sessionID, text: decision.feedback });
        return;
      }

      activeTurnSessions.delete(sessionID);

      if (decision.action === "stop") {
        stopReportedSessions.add(sessionID);
        const details = decision.stopReason ?? decision.systemMessage ?? "Review limit reached.";
        await ctx.session.synthetic({
          sessionID,
          description: decision.systemMessage ?? "Automatic review stopped",
          text:
            "AUTOMATIC REVIEW STOPPED\n" +
            "Do not edit files or run tools. Inform the user clearly that automatic review " +
            "reached its repeat limit and did NOT accept the change, and relay the remaining blockers below:\n\n" +
            details,
        });
        return;
      }

      if (decision.systemMessage) {
        await ctx.session.synthetic({
          sessionID,
          description: "Automatic review note",
          text: decision.systemMessage,
          resume: false,
        });
      }
    });
    idleHookRegistered = true;
  } catch (error) {
    console.error("[review-gate] failed to register experimental.idle:", error);
  }

  await ctx.rpc.register(rpcDefinition, {
    doctor: async () => {
      const root = await findRepoRoot(ctx.location.directory);
      const stateDir = await resolveGitStateDir(root);
      const [
        stateWritable,
        modelsResult,
        agentsResult,
        tools,
        pythonPath,
        openspecPath,
        missingAssets,
      ] = await Promise.all([
        isStateDirWritable(stateDir),
        ctx.model.list(),
        ctx.agent.list(),
        ctx.tool.list(),
        checkPinnedTool(root, "python3"),
        checkPinnedTool(root, "openspec"),
        checkRequiredAssets(pluginDir),
      ]);

      const models = modelsResult.data;
      const agents = agentsResult.data;
      const modelsOverLimit = models.filter(
        (model) =>
          model.limit.context > MAX_PROJECT_CONTEXT_TOKENS ||
          (model.limit.input !== undefined && model.limit.input > MAX_PROJECT_CONTEXT_TOKENS),
      ).length;
      const reviewerAgentPresent = agents.some((agent) => agent.id === REVIEWER_AGENT);
      const submitReviewToolPresent = tools.some((tool) => tool.id === "submit_review");
      const reviewDiffToolPresent = tools.some((tool) => tool.id === "review_diff");

      const ok =
        stateWritable &&
        models.length > 0 &&
        modelsOverLimit === 0 &&
        reviewerAgentPresent &&
        submitReviewToolPresent &&
        reviewDiffToolPresent &&
        idleHookRegistered &&
        Boolean(pythonPath) &&
        Boolean(openspecPath) &&
        missingAssets.length === 0;

      return {
        ok,
        pluginID: PLUGIN_ID,
        directory: root,
        stateDir,
        stateWritable,
        maxContextTokens: MAX_PROJECT_CONTEXT_TOKENS,
        modelsTotal: models.length,
        modelsOverLimit,
        reviewerAgentPresent,
        submitReviewToolPresent,
        reviewDiffToolPresent,
        idleHookRegistered,
        pythonPath: pythonPath ?? "",
        openspecPath: openspecPath ?? "",
        missingAssets,
      };
    },
    review: async (rawInput) => {
      const input = (rawInput ?? {}) as { change?: unknown; model?: unknown };
      const change =
        typeof input.change === "string" && input.change.trim() ? input.change.trim() : undefined;
      const modelSpec =
        typeof input.model === "string" && input.model.trim() ? input.model.trim() : undefined;
      const root = await findRepoRoot(ctx.location.directory);
      const stateDir = await resolveGitStateDir(root);
      const resolved = await resolveModelForReview({ explicitSpec: modelSpec });
      const profileIdentity = await computeReviewProfileIdentity(pluginDir, resolved.profile);

      const result = await runManualReview(
        {
          ctx,
          tracker,
          pluginDir,
          root,
          stateDir,
          quickModel: resolved.quickModel,
          fullModel: resolved.fullModel,
          profileIdentity,
        },
        change,
      );

      return {
        exitCode: result.exitCode,
        report: result.report,
        model: `${resolved.profile.providerID}/${resolved.profile.modelID} (quick=${resolved.profile.quickVariant}, full=${resolved.profile.fullVariant})`,
      };
    },
    "change-budget": async (rawInput) => {
      const input = (rawInput ?? {}) as { change?: unknown };
      const change = typeof input.change === "string" ? input.change.trim() : "";
      if (!change) {
        return { accepted: false, report: "Change name is required." };
      }

      const root = await findRepoRoot(ctx.location.directory);
      return checkChangeBudget(root, path.join(root, "openspec", "changes", change));
    },
  });

  return async () => {
    await tracker.cleanupAll(ctx);
  };
}
