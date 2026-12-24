import { readdir, readFile } from "node:fs/promises";
import path from "node:path";
import { type ChangeScope, getChangeScope } from "./change-budget.ts";
import { getChangedPaths, getFileHashes, getPathsChangedSince, getRevisions } from "./git.ts";
import { checkPinnedTool, runViaMise } from "./mise-runner.ts";
import type { ReviewerSessionTracker } from "./reviewer-runner.ts";
import { loadState, saveState } from "./state.ts";
import type { HookState, ModelRef, ReviewGateContext, ReviewProgress } from "./types.ts";

export const AUTOMATIC_REVIEW_PREFIX = "AUTOMATIC REVIEW:";
export const MAX_REVISIONS = 15;
export const MAX_FULL_REVIEW_REVISIONS = 15;
export const MAX_STALLED_REPEATS = 2;
export const FULL_REVIEW_BUDGET_MS = 6_600_000;
export const OPENSPEC_TIMEOUT_MS = 60_000;
export const TEST_PLAN_TIMEOUT_MS = 30_000;
export const VALIDATE_TIMEOUT_MS = 900_000;

const TASK_PATTERN = /^\s*[-*] \[([ xX])\]/gm;
const OPENSPEC_PLANNING_COMMANDS = ["/opsx:propose", "/opsx:update"] as const;

export type TestPlanSelector = string[];

export interface ReviewContext {
  ctx: ReviewGateContext;
  tracker: ReviewerSessionTracker;
  pluginDir: string;
  root: string;
  stateDir: string;
  sessionID: string;
  reply: string;
  getConversation?: () => Promise<string>;
  request: HookState;
  quickModel: ModelRef;
  fullModel: ModelRef;
  profileIdentity: string;
  isManual?: boolean;
}

export interface ActiveChangeInfo {
  changeDir: string;
  changeName: string;
  prefix: string;
  isImplemented: boolean;
  isUnstarted: boolean;
  getPlanningComplete: () => Promise<boolean>;
  getScope: () => Promise<ChangeScope | null>;
}

export interface IdleSnapshot {
  requestPaths: Set<string>;
  tips: string;
  activeChanges: ActiveChangeInfo[];
}

export class TestPlanError extends Error {
  readonly selectorErrors: number;

  constructor(message: string, selectorErrors = 0) {
    super(message);
    this.selectorErrors = selectorErrors;
  }
}

export function hasPlanningCommand(request: HookState): boolean {
  const prompt = (request.prompt ?? "").toLowerCase();
  return OPENSPEC_PLANNING_COMMANDS.some((command) => prompt.includes(command));
}

export async function getActiveChanges(root: string): Promise<string[]> {
  const changesDir = path.join(root, "openspec", "changes");

  try {
    const entries = await readdir(changesDir, { withFileTypes: true });
    return entries
      .filter((entry) => entry.isDirectory() && entry.name !== "archive")
      .map((entry) => path.join(changesDir, entry.name))
      .sort();
  } catch {
    return [];
  }
}

async function getTaskMarks(changeDir: string): Promise<string[]> {
  try {
    const content = await readFile(path.join(changeDir, "tasks.md"), "utf8");
    return [...content.matchAll(TASK_PATTERN)].map((match) => match[1]);
  } catch {
    return [];
  }
}

export async function isImplemented(changeDir: string): Promise<boolean> {
  const marks = await getTaskMarks(changeDir);
  return marks.length > 0 && !marks.includes(" ");
}

export async function isUnstarted(changeDir: string): Promise<boolean> {
  const marks = await getTaskMarks(changeDir);
  return marks.length > 0 && marks.every((mark) => mark === " ");
}

export async function isPlanningComplete(root: string, changeName: string): Promise<boolean> {
  const result = await runViaMise(
    root,
    ["openspec", "status", "--change", changeName, "--json"],
    OPENSPEC_TIMEOUT_MS,
  );
  if (result.exitCode !== 0) {
    const openspecPath = await checkPinnedTool(root, "openspec");
    if (!openspecPath) {
      throw new Error(
        "Pinned openspec is unavailable via mise (auto-install is disabled). Run `mise run doctor`.",
      );
    }

    return false;
  }

  try {
    const parsed = JSON.parse(result.stdout) as { isPlanningComplete?: unknown };
    return parsed.isPlanningComplete === true;
  } catch {
    return false;
  }
}

export async function getCheckedTestPlanSelectors(
  root: string,
  changeDir: string,
): Promise<TestPlanSelector[]> {
  const changeName = path.basename(changeDir);
  const result = await runViaMise(
    root,
    ["python3", path.join(root, "scripts", "test_plan.py"), "list", changeDir],
    TEST_PLAN_TIMEOUT_MS,
  );

  if (result.exitCode !== 0) {
    const parsedErrors = Number.parseInt(result.stdout.trim(), 10);
    const selectorErrors = Number.isNaN(parsedErrors) ? 0 : Math.max(0, parsedErrors);
    const message =
      result.stderr.trim() ||
      `The test plan check of \`${changeName}\` exited with ${result.exitCode}`;
    throw new TestPlanError(message, selectorErrors);
  }

  const lines = result.stdout
    .split("\n")
    .map((line) => line.trimEnd())
    .filter(Boolean);

  if (lines.length === 1 && lines[0] === "none") {
    return [];
  }

  return lines.map((line) => line.split("\t"));
}

export async function getRequestPaths(root: string, request: HookState): Promise<Set<string>> {
  if (!request.baseline_files || !request.revision) {
    return new Set();
  }

  const pending = request.baseline_files;
  const [currentPaths, currentPendingHashes] = await Promise.all([
    getChangedPaths(root, request.revision),
    getFileHashes(root, Object.keys(pending)),
  ]);
  const editedPending = getPathsChangedSince(pending, currentPendingHashes);

  const result = new Set<string>();
  for (const item of currentPaths) {
    if (!(item in pending)) {
      result.add(item);
    }
  }

  for (const item of editedPending) {
    result.add(item);
  }

  return result;
}

export async function buildIdleSnapshot(root: string, request: HookState): Promise<IdleSnapshot> {
  const [requestPaths, revisions, changeDirs] = await Promise.all([
    getRequestPaths(root, request),
    getRevisions(root),
    getActiveChanges(root),
  ]);

  const activeChanges = await Promise.all(
    changeDirs.map(async (changeDir): Promise<ActiveChangeInfo> => {
      const changeName = path.basename(changeDir);
      const prefix = `${path.relative(root, changeDir).split(path.sep).join("/")}/`;
      const marks = await getTaskMarks(changeDir);
      let planningPromise: Promise<boolean> | undefined;
      let scopePromise: Promise<ChangeScope | null> | undefined;

      return {
        changeDir,
        changeName,
        prefix,
        isImplemented: marks.length > 0 && !marks.includes(" "),
        isUnstarted: marks.length > 0 && marks.every((mark) => mark === " "),
        getPlanningComplete: () => {
          planningPromise ??= isPlanningComplete(root, changeName);
          return planningPromise;
        },
        getScope: () => {
          scopePromise ??= getChangeScope(changeDir).catch(() => null);
          return scopePromise;
        },
      };
    }),
  );

  return { requestPaths, tips: revisions.tips, activeChanges };
}

export async function recordStopBlock(
  gatePath: string,
  progress: ReviewProgress,
  limit: number,
): Promise<string> {
  const existing = await loadState(gatePath);
  const previous = existing.unresolved;
  let isStalled = progress.unresolved === previous;

  if (typeof progress.unresolved === "number" && typeof previous === "number") {
    const prevUnparsed = existing.unparsed_plans ?? 0;
    isStalled =
      progress.unparsedPlans > prevUnparsed ||
      (progress.unparsedPlans === prevUnparsed && progress.unresolved >= previous);

    if (progress.hasReplacementOutage && progress.unresolved === previous) {
      isStalled = false;
    }
  }

  const previousStage = existing.stage ?? progress.stage;
  let isEarlierStage = false;

  if (previousStage !== progress.stage) {
    const stageOrder: Record<string, number> = {
      "change budget": 0,
      "test plans": 1,
      validation: 2,
      "": 3,
    };
    isEarlierStage = (stageOrder[progress.stage] ?? 3) < (stageOrder[previousStage] ?? -1);
    isStalled = isEarlierStage;
  }

  const stalledRepeats = isStalled ? (existing.stalled_repeats ?? 0) + 1 : 0;
  const blocks = (existing.blocks ?? 0) + 1;

  const nextState: HookState = isEarlierStage
    ? { ...existing }
    : {
        unresolved: progress.unresolved,
        stage: progress.stage,
        unparsed_plans: progress.unparsedPlans,
      };

  nextState.blocks = blocks;
  nextState.stalled_repeats = stalledRepeats;
  await saveState(gatePath, nextState);

  if (stalledRepeats >= MAX_STALLED_REPEATS) {
    return `after ${MAX_STALLED_REPEATS} repeats without progress`;
  }

  if (blocks > limit) {
    return `after ${limit} repeats`;
  }

  return "";
}
