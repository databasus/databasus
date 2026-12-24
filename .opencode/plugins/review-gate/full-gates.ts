import path from "node:path";
import { checkChangeBudget, getChangeScope } from "./change-budget.ts";
import {
  type ActiveChangeInfo,
  AUTOMATIC_REVIEW_PREFIX,
  buildIdleSnapshot,
  FULL_REVIEW_BUDGET_MS,
  getActiveChanges,
  getCheckedTestPlanSelectors,
  hasPlanningCommand,
  type IdleSnapshot,
  isImplemented,
  MAX_FULL_REVIEW_REVISIONS,
  recordStopBlock,
  type ReviewContext,
  TestPlanError,
  type TestPlanSelector,
  VALIDATE_TIMEOUT_MS,
} from "./changes.ts";
import { getChangedPaths, getChangeFileHashes, getFileHashes, getRevisions } from "./git.ts";
import { runViaMise } from "./mise-runner.ts";
import { getReviewedPaths, isCodePath, isInterfacePath } from "./path-filters.ts";
import {
  buildClarityPrompt,
  buildFullReviewPrompt,
  buildQuickReviewPrompt,
  formatFindings,
  formatPaths,
  formatRepeatDetails,
  getRoleInstructions,
} from "./prompts.ts";
import {
  CONTENT_GATE_PREDICATES,
  runPlanGate,
  runQuickGate,
  runQuickReviewer,
} from "./quick-gates.ts";
import {
  describeReviewerError,
  FULL_TIMEOUT_MS,
  QUICK_TIMEOUT_MS,
  REVIEWER_ERROR_PREFIX,
} from "./reviewer-runner.ts";
import {
  fingerprint,
  getChangeStatePath,
  getGateStatePath,
  loadState,
  saveState,
} from "./state.ts";
import type {
  Finding,
  FullReviewOutcome,
  GateDecision,
  GateName,
  ReviewJob,
  ReviewTarget,
} from "./types.ts";

const BUDGET_EXHAUSTED_ERROR = "the review time budget ran out before this reviewer started";

const FULL_REVIEW_REPLY_INSTRUCTION =
  "Then finish the turn again with one short line about your fixes that names every rejected finding " +
  "with the reason. Do not write the summary for the user yet: the hook asks for it once the review accepts the result. " +
  "The repeat review checks the previous findings and the new edits.";

const MANUAL_REVIEW_REQUEST =
  "The user started `mise run review` by hand: review only the scoped patch " +
  "of the change, as the hooks do when the agent finishes its last task.";

const MANUAL_REVIEW_CANDIDATE =
  "(none: the user started the review by hand, so there is no agent response to check)";

interface FullReviewConfig {
  gate: "implementation" | "proposal";
  title: string;
  subject: string;
  schemaFile: string;
  categories: readonly string[];
  nonBlockingCategories: readonly string[];
  summaryCategories: readonly string[];
  categoryNotes: Record<string, string>;
  roles: Record<string, readonly string[]>;
  shouldReviewInterface: (target: ReviewTarget, selectors: TestPlanSelector[]) => boolean;
  blockInstruction: string;
  optionalFindingsTitle: string;
  summaryInstruction: string;
  shouldAlwaysAskForSummary: boolean;
  repeatLimitNote: string;
}

const IMPLEMENTATION_CONFIG: FullReviewConfig = {
  gate: "implementation",
  title: "Full implementation review",
  subject: "change",
  schemaFile: "implementation-result.schema.json",
  categories: [
    "code-shape",
    "bug",
    "spec_mismatch",
    "missing_test",
    "test_design",
    "simplify",
    "architecture",
    "comment",
    "docs",
    "interface",
    "baseline",
    "scope",
    "minor",
  ],
  nonBlockingCategories: ["comment", "baseline", "scope", "minor"],
  summaryCategories: [],
  categoryNotes: {
    comment: " (optional)",
    baseline: " (pre-existing, report separately)",
    scope: " (the user decides)",
    minor: " (optional)",
  },
  roles: {
    correctness: ["bug", "spec_mismatch"],
    architecture: ["architecture"],
    "documentation and tasks": ["docs"],
    tests: ["bug", "missing_test", "test_design"],
    simplification: ["simplify"],
    interface: ["interface"],
  },
  shouldReviewInterface: (target) =>
    getReviewedPaths(Object.keys(target.files)).some(isInterfacePath),
  blockInstruction:
    "Resolve each verified blocker without asking the user. Fix the cause once for all variants. " +
    "On a spec mismatch, pick the right side and fix the other one, including the change's delta spec. " +
    "On an architecture finding, move the code to follow docs/architecture.md, " +
    "or change docs/architecture.md in the same change when the rule itself is wrong. " +
    "On an interface finding, simplify the interface as the finding says, and update the delta spec " +
    "and the screen sketch that describe the old interface. " +
    "For test_design and simplify, fix the problem while preserving agreed behavior and regression coverage. " +
    "Reject unsupported demands with evidence. Leave new guarantees to the user. Report pre-existing issues separately. " +
    "Retry an unavailable review without treating its error as a finding. " +
    FULL_REVIEW_REPLY_INSTRUCTION,
  optionalFindingsTitle: "Change size and optional findings",
  summaryInstruction:
    "Do not change files any more. Write the user the full summary of the change. " +
    "Open it by saying that the automatic review passed and accepted the change in its current state. " +
    "Then say what was done for the change's tasks, which decisions were made, which checks passed, " +
    "which advice remains open and the next step. Omit review history and lists of fixes.",
  shouldAlwaysAskForSummary: true,
  repeatLimitNote:
    " The edits stay in the working tree, but the change is not accepted. " +
    "Once the cause is fixed, `mise run review` runs the whole review again.",
};

const PROPOSAL_CONFIG: FullReviewConfig = {
  gate: "proposal",
  title: "Full proposal review",
  subject: "proposal",
  schemaFile: "proposal-result.schema.json",
  categories: ["gap", "mismatch", "tasks", "test_design", "simplify", "scope", "minor"],
  nonBlockingCategories: ["scope", "minor"],
  summaryCategories: ["scope"],
  categoryNotes: {
    scope: " (the user decides)",
    minor: " (optional)",
  },
  roles: {
    requirements: ["gap", "mismatch", "tasks"],
    architecture: ["mismatch"],
    tests: ["test_design"],
    simplification: ["simplify"],
    interface: ["gap", "simplify"],
  },
  shouldReviewInterface: (_target, selectors) =>
    selectors.some(
      (selector) =>
        selector[0] === "frontend" || (selector[0] === "suite" && selector[1] === "browser-ui"),
    ),
  blockInstruction:
    "Resolve every gap, mismatch, tasks, test_design and simplify finding yourself, without asking the user: " +
    "fix the artifacts once per cause. Reject unsupported demands with evidence. Preserve the scenario when revising a test. " +
    "Do not apply scope findings. Changes to agreed scope need the user's consent and belong in the summary. " +
    "Minor findings are optional. If a reviewer could not run, find the cause of the failure. " +
    FULL_REVIEW_REPLY_INSTRUCTION,
  optionalFindingsTitle: "Findings that do not block the turn",
  summaryInstruction:
    "Do not change files any more. Write the user a summary of the proposal as if there had been no review: " +
    "what is proposed and which decisions were made. " +
    "Leave out review rounds, findings and the fixes made for them. " +
    "List each scope finding separately and explain what the user gains or gives up and how the work changes. The user decides. " +
    "End with the next step.",
  shouldAlwaysAskForSummary: false,
  repeatLimitNote: "",
};

const CONVERSATION_ROLES = new Set(["requirements", "simplification"]);

function getBlockers(config: FullReviewConfig, findings: readonly Finding[]): Map<string, Finding> {
  const blockers = new Map<string, Finding>();
  for (const finding of findings) {
    if (!config.nonBlockingCategories.includes(finding.category)) {
      blockers.set(`${finding.file}\0${finding.summary}`, finding);
    }
  }

  return blockers;
}

function findingKey(finding: Finding): string {
  return `${finding.category}\0${finding.file}\0${finding.summary}`;
}

function filesEqual(left: Record<string, string>, right: Record<string, string>): boolean {
  const leftKeys = Object.keys(left);
  return (
    leftKeys.length === Object.keys(right).length &&
    leftKeys.every((key) => left[key] === right[key])
  );
}

async function buildReviewJobs(
  reviewCtx: ReviewContext,
  config: FullReviewConfig,
  target: ReviewTarget,
  selectors: TestPlanSelector[],
  tips: string,
): Promise<ReviewJob[]> {
  const previous = target.state.reviewed_files_by_role ?? {};
  const partial = target.state.partial_findings ?? {};
  const retry = new Set<string>(target.state.unavailable_roles ?? []);

  for (const [role, issues] of Object.entries(partial)) {
    if (issues.length > 0) {
      retry.add(role);
    }
  }

  const roles: Record<string, readonly string[]> = { ...config.roles };
  if (!retry.has("interface") && !config.shouldReviewInterface(target, selectors)) {
    delete roles.interface;
  }

  if ("repeat review" in previous) {
    const allowedSet = new Set((partial["repeat review"] ?? []).map((issue) => issue.category));

    for (const [role, categories] of Object.entries(roles)) {
      if (CONVERSATION_ROLES.has(role)) continue;

      for (const category of categories) allowedSet.add(category);
      delete roles[role];
    }

    roles["repeat review"] = [...allowedSet].sort();
  }

  if (config.gate === "proposal") {
    roles.clarity = ["gap", "minor"];
  }

  const paths = getReviewedPaths(Object.keys(target.files).sort());
  const scope = target.revision ? `git diff ${target.revision} -- <listed paths>` : "Change files";
  const details = `${scope}:\n${formatPaths(paths)}`;
  const codePaths = paths.filter(isCodePath);

  if (target.revision && (codePaths.length > 0 || retry.has("code-shape"))) {
    roles["code-shape"] = [];
  }

  const jobs: ReviewJob[] = [];
  const changeRelPath = path.relative(reviewCtx.root, target.changeDir).split(path.sep).join("/");

  for (const [role, allowed] of Object.entries(roles)) {
    let repeatInstructions = "";

    if (role in previous) {
      if (filesEqual(previous[role], target.files) && !retry.has(role)) {
        continue;
      }

      repeatInstructions = formatRepeatDetails({
        categories: config.categories,
        categoryNotes: config.categoryNotes,
        target,
        role,
      });

      if (role !== "repeat review" && role !== "code-shape" && role !== "clarity") {
        const repeatRoleText = await getRoleInstructions(
          reviewCtx.pluginDir,
          config.gate,
          "repeat review",
        );
        repeatInstructions = `Repeat only your assignment.\n${repeatRoleText}\n${repeatInstructions}`;
      }
    }

    let prompt: string;
    let categories: readonly string[] = [...allowed, ...config.nonBlockingCategories];

    if (role === "clarity") {
      prompt = await buildClarityPrompt(
        reviewCtx.pluginDir,
        `${changeRelPath}/proposal.md`,
        repeatInstructions,
      );
      categories = allowed;
    } else if (role === "code-shape") {
      prompt = await buildQuickReviewPrompt({
        pluginDir: reviewCtx.pluginDir,
        root: reviewCtx.root,
        gate: "code-shape",
        request: reviewCtx.request,
        reply: reviewCtx.reply,
        tips,
        paths: codePaths,
        revision: target.revision,
      });
      if (repeatInstructions) {
        prompt += `\n${repeatInstructions}`;
      }
    } else {
      const context = `Allowed blockers: ${allowed.join(", ")}\n${details}\n${repeatInstructions}`;
      prompt = await buildFullReviewPrompt({
        pluginDir: reviewCtx.pluginDir,
        root: reviewCtx.root,
        gate: config.gate,
        changeRelPath,
        role,
        request: reviewCtx.request,
        reply: reviewCtx.reply,
        conversation: CONVERSATION_ROLES.has(role)
          ? await reviewCtx.getConversation?.()
          : undefined,
        tips,
        details: context,
      });
    }

    jobs.push({
      changeName: target.changeName,
      role,
      prompt,
      allowed: categories,
      isFull: role !== "code-shape",
    });
  }

  return jobs;
}

async function runReviewJob(
  reviewCtx: ReviewContext,
  config: FullReviewConfig,
  job: ReviewJob,
  deadlineMs: number,
): Promise<{ findings: Finding[]; error: string | null }> {
  const timeoutMs = job.isFull ? FULL_TIMEOUT_MS : QUICK_TIMEOUT_MS;
  if (deadlineMs - Date.now() < timeoutMs) {
    return { findings: [], error: describeReviewerError(BUDGET_EXHAUSTED_ERROR) };
  }

  if (job.role === "code-shape") {
    const result = await runQuickReviewer(
      reviewCtx,
      job.prompt,
      `review:${job.changeName}:code-shape`,
    );
    if (result.reason.startsWith(REVIEWER_ERROR_PREFIX)) {
      return { findings: [], error: result.reason };
    }

    if (!result.reason) {
      return { findings: [], error: null };
    }

    return {
      findings: [
        {
          category: result.accepted ? "minor" : "code-shape",
          file: job.changeName,
          summary: result.reason,
        },
      ],
      error: null,
    };
  }

  try {
    const raw = await reviewCtx.tracker.runReviewer({
      ctx: reviewCtx.ctx,
      pluginDir: reviewCtx.pluginDir,
      prompt: job.prompt,
      model: reviewCtx.fullModel,
      schemaFile: config.schemaFile,
      timeoutMs,
      title: `review:${job.changeName}:${job.role}`,
    });

    const findings = raw.findings as Finding[];
    for (const finding of findings) {
      if (!job.allowed.includes(finding.category)) {
        throw new Error(`invalid category '${finding.category}' for ${job.role}`);
      }
    }

    return { findings, error: null };
  } catch (error: unknown) {
    return { findings: [], error: describeReviewerError(error) };
  }
}

async function runFullReviewTargets(
  reviewCtx: ReviewContext,
  config: FullReviewConfig,
  targets: ReviewTarget[],
  tips: string,
  deadlineMs: number,
): Promise<FullReviewOutcome> {
  const selectorsByChange = new Map<string, TestPlanSelector[]>();
  const planErrors: TestPlanError[] = [];

  for (const target of targets) {
    try {
      selectorsByChange.set(
        target.changeDir,
        await getCheckedTestPlanSelectors(reviewCtx.root, target.changeDir),
      );
    } catch (error: unknown) {
      planErrors.push(error instanceof TestPlanError ? error : new TestPlanError(String(error), 0));
    }
  }

  if (planErrors.length > 0) {
    return {
      isAccepted: false,
      report: `${planErrors.map((err) => err.message).join("\n\n")}\n\nNo check or reviewer ran.`,
      blockInstruction: `Fix the test plan. ${FULL_REVIEW_REPLY_INSTRUCTION}`,
      hasSummaryFindings: false,
      progress: {
        unresolved: planErrors.reduce((sum, err) => sum + err.selectorErrors, 0),
        stage: "test plans",
        unparsedPlans: planErrors.filter((err) => err.selectorErrors === 0).length,
        hasReplacementOutage: false,
      },
    };
  }

  if (config.gate === "proposal") {
    const validationFailures: string[] = [];
    for (const target of targets) {
      const remainingMs = Math.max(0, deadlineMs - Date.now());
      if (remainingMs <= 0) {
        validationFailures.push(
          `\`openspec validate ${target.changeName} --strict\` did not start within the time budget.`,
        );
        continue;
      }

      const result = await runViaMise(
        reviewCtx.root,
        ["openspec", "validate", target.changeName, "--strict"],
        Math.min(VALIDATE_TIMEOUT_MS, remainingMs),
      );
      if (result.exitCode !== 0) {
        const tail = `${result.stdout}\n${result.stderr}`.trim().split("\n").slice(-80).join("\n");
        validationFailures.push(
          `\`openspec validate ${target.changeName} --strict\` exited with code ${result.exitCode}.\n\nEnd of output:\n${tail || "(no output)"}`,
        );
      }
    }

    if (validationFailures.length > 0) {
      return {
        isAccepted: false,
        report: `${validationFailures.join("\n\n")}\n\nNo reviewer ran.`,
        blockInstruction: `Fix the failure. ${FULL_REVIEW_REPLY_INSTRUCTION}`,
        hasSummaryFindings: false,
        progress: {
          unresolved: validationFailures.length,
          stage: "validation",
          unparsedPlans: 0,
          hasReplacementOutage: false,
        },
      };
    }
  }

  const jobs = (
    await Promise.all(
      targets.map((target) =>
        buildReviewJobs(
          reviewCtx,
          config,
          target,
          selectorsByChange.get(target.changeDir) ?? [],
          tips,
        ),
      ),
    )
  ).flat();

  const results = await Promise.all(
    jobs.map((job) => runReviewJob(reviewCtx, config, job, deadlineMs)),
  );

  const reports: string[] = [];
  let blockersCount = 0;
  let knownBlockers = 0;
  let unavailableCount = 0;
  let hasRecoveredReviewer = false;
  let hasNewOutage = false;
  let hasSummaryFindings = false;

  for (const target of targets) {
    const roleResults = new Map<string, { findings: Finding[]; error: string | null }>();

    jobs.forEach((job, index) => {
      if (job.changeName === target.changeName) {
        roleResults.set(job.role, results[index]);
      }
    });

    for (const [role, files] of Object.entries(target.state.reviewed_files_by_role ?? {})) {
      if (filesEqual(files, target.files) && !roleResults.has(role)) {
        roleResults.set(role, {
          findings: target.state.partial_findings?.[role] ?? [],
          error: null,
        });
      }
    }

    const dedupedFindings: Finding[] = [];
    const seenKeys = new Set<string>();
    for (const entry of roleResults.values()) {
      const uniqueRoleFindings: Finding[] = [];
      for (const issue of entry.findings) {
        const key = findingKey(issue);
        if (!seenKeys.has(key)) {
          seenKeys.add(key);
          dedupedFindings.push(issue);
          uniqueRoleFindings.push(issue);
        }
      }
      entry.findings = uniqueRoleFindings;
    }

    const failures = new Map<string, string>();
    for (const [role, entry] of roleResults.entries()) {
      if (entry.error) {
        failures.set(role, entry.error);
      }
    }

    const reportedBlockers = getBlockers(config, dedupedFindings);
    blockersCount += reportedBlockers.size;

    const previouslyUnavailable = new Set(target.state.unavailable_roles ?? []);
    for (const role of previouslyUnavailable) {
      if (roleResults.has(role) && !failures.has(role)) {
        hasRecoveredReviewer = true;
      }
    }

    for (const role of failures.keys()) {
      if (!previouslyUnavailable.has(role)) {
        hasNewOutage = true;
      }
    }

    const lines: string[] = [];
    const formatted = formatFindings(config.categories, config.categoryNotes, dedupedFindings);
    if (formatted) {
      lines.push(formatted);
    }

    if (reviewCtx.isManual && config.shouldReviewInterface(target, [])) {
      if (failures.has("interface") || failures.has("repeat review")) {
        lines.push("interface unavailable");
      } else if (dedupedFindings.some((issue) => issue.category === "interface")) {
        lines.push("interface blocked");
      } else {
        lines.push("interface accepted");
      }
    }

    const statePath = getChangeStatePath(
      reviewCtx.stateDir,
      reviewCtx.profileIdentity,
      config.gate,
      target.changeName,
    );

    if (failures.size > 0) {
      unavailableCount += 1;
      const previousFindings = target.state.partial_findings ?? {};
      const partialFindings: Record<string, Finding[]> = {};
      const previousFiles = target.state.reviewed_files_by_role ?? {};
      const reviewedFilesByRole: Record<string, Record<string, string>> = {};

      for (const [role, entry] of roleResults.entries()) {
        if (failures.has(role)) {
          partialFindings[role] = (previousFindings[role] ?? []).filter(
            (item) => !seenKeys.has(findingKey(item)),
          );
          if (role in previousFiles) {
            reviewedFilesByRole[role] = previousFiles[role];
          }
        } else {
          partialFindings[role] = entry.findings;
          reviewedFilesByRole[role] = target.files;
        }
      }

      const pendingFindings = [...failures.keys()].flatMap((role) => partialFindings[role] ?? []);
      const pendingBlockers = [...getBlockers(config, pendingFindings).entries()]
        .filter(([key]) => !reportedBlockers.has(key))
        .map(([, finding]) => finding);

      knownBlockers += reportedBlockers.size + pendingBlockers.length;
      await saveState(statePath, {
        partial_findings: partialFindings,
        reviewed_files_by_role: reviewedFilesByRole,
        unavailable_roles: [...failures.keys()],
      });

      const uniqueErrors = [...new Set(failures.values())];
      lines.push(`Review unavailable:\n${uniqueErrors.join("\n")}`);
      if (pendingBlockers.length > 0) {
        lines.push(
          `Confirmed blockers pending recheck:\n${formatFindings(config.categories, config.categoryNotes, pendingBlockers)}`,
        );
      }
    } else if (reportedBlockers.size > 0) {
      knownBlockers += reportedBlockers.size;

      const partialFindings: Record<string, Finding[]> = { "repeat review": [] };

      for (const [role, entry] of roleResults) {
        if (CONVERSATION_ROLES.has(role) || role === "clarity" || role === "code-shape") {
          partialFindings[role] = entry.findings;
        } else {
          partialFindings["repeat review"].push(...entry.findings);
        }
      }

      await saveState(statePath, {
        partial_findings: partialFindings,
        reviewed_files_by_role: Object.fromEntries(
          Object.keys(partialFindings).map((role) => [role, target.files]),
        ),
      });
    } else {
      await saveState(statePath, { accepted: target.accepted });
    }

    if (dedupedFindings.some((item) => config.summaryCategories.includes(item.category))) {
      hasSummaryFindings = true;
    }

    if (lines.length > 0) {
      reports.push(`Change \`${target.changeName}\`:\n${lines.join("\n")}`);
    }
  }

  const report = reports.join("\n\n");
  if (blockersCount > 0 || unavailableCount > 0) {
    return {
      isAccepted: false,
      report: `${config.title} did not accept the ${config.subject}.\n\n${report}`,
      blockInstruction:
        blockersCount > 0
          ? config.blockInstruction
          : "Retry the unavailable review. Change files only for a verified finding.",
      hasSummaryFindings,
      progress: {
        unresolved: knownBlockers + unavailableCount,
        stage: "",
        unparsedPlans: 0,
        hasReplacementOutage: hasRecoveredReviewer && hasNewOutage,
      },
    };
  }

  return {
    isAccepted: true,
    report,
    blockInstruction: "",
    hasSummaryFindings,
    progress: { unresolved: 0, stage: "", unparsedPlans: 0, hasReplacementOutage: false },
  };
}

async function runFullReview(
  reviewCtx: ReviewContext,
  config: FullReviewConfig,
  targets: ReviewTarget[],
  tips: string,
  deadlineMs: number,
): Promise<FullReviewOutcome> {
  if (config.gate !== "implementation") {
    return runFullReviewTargets(reviewCtx, config, targets, tips, deadlineMs);
  }

  const budgets = await Promise.all(
    targets.map((target) => checkChangeBudget(reviewCtx.root, target.changeDir)),
  );
  const totals = budgets.map((item) => item.report).join("\n");
  const failures = budgets.filter((item) => !item.accepted).length;

  if (failures > 0) {
    for (let index = 0; index < targets.length; index += 1) {
      if (!budgets[index].accepted && targets[index].state.accepted) {
        const nextState = { ...targets[index].state };
        delete nextState.accepted;
        await saveState(
          getChangeStatePath(
            reviewCtx.stateDir,
            reviewCtx.profileIdentity,
            config.gate,
            targets[index].changeName,
          ),
          nextState,
        );
      }
    }

    return {
      isAccepted: false,
      report: totals,
      blockInstruction: `Resolve the change budget. ${FULL_REVIEW_REPLY_INSTRUCTION}`,
      hasSummaryFindings: false,
      progress: {
        unresolved: failures,
        stage: "change budget",
        unparsedPlans: 0,
        hasReplacementOutage: false,
      },
    };
  }

  const outcome = await runFullReviewTargets(reviewCtx, config, targets, tips, deadlineMs);
  return {
    ...outcome,
    report: `${totals}\n\n${outcome.report}`.trimEnd(),
  };
}

async function selectImplementationTargets(
  reviewCtx: ReviewContext,
  changes: readonly {
    changeDir: string;
    changeName: string;
    prefix: string;
    getScope: () => Promise<{ baseline: string; ownedPaths: Set<string> } | null>;
  }[],
  filterPaths: Set<string> | null,
): Promise<ReviewTarget[]> {
  const targets: ReviewTarget[] = [];

  for (const change of changes) {
    const scope = await change.getScope();
    let revision = scope?.baseline ?? "";
    const ownedPaths = scope?.ownedPaths ?? new Set<string>();

    if (
      filterPaths !== null &&
      ![...filterPaths].some((item) => ownedPaths.has(item) || item.startsWith(change.prefix))
    ) {
      continue;
    }

    const files = await getChangeFileHashes(reviewCtx.root, change.changeDir);
    if (revision) {
      try {
        const changed = await getChangedPaths(reviewCtx.root, revision);
        const scoped = [...changed].filter(
          (item) => ownedPaths.has(item) || item.startsWith(change.prefix),
        );
        Object.assign(files, await getFileHashes(reviewCtx.root, scoped));
      } catch {
        revision = "";
      }
    }

    const state = await loadState(
      getChangeStatePath(
        reviewCtx.stateDir,
        reviewCtx.profileIdentity,
        "implementation",
        change.changeName,
      ),
    );
    const accepted = fingerprint(files);

    if (filterPaths === null || state.accepted !== accepted) {
      targets.push({
        changeDir: change.changeDir,
        changeName: change.changeName,
        state,
        accepted,
        files,
        revision,
      });
    }
  }

  return targets;
}

async function selectProposalTargets(
  reviewCtx: ReviewContext,
  snapshot: IdleSnapshot,
): Promise<ReviewTarget[]> {
  const targets: ReviewTarget[] = [];

  for (const change of snapshot.activeChanges) {
    if (
      !change.isUnstarted ||
      ![...snapshot.requestPaths].some((item) => item.startsWith(change.prefix))
    ) {
      continue;
    }

    const files = await getChangeFileHashes(reviewCtx.root, change.changeDir);
    const accepted = fingerprint(files);
    const state = await loadState(
      getChangeStatePath(
        reviewCtx.stateDir,
        reviewCtx.profileIdentity,
        "proposal",
        change.changeName,
      ),
    );

    if (state.accepted === accepted || !(await change.getPlanningComplete())) {
      continue;
    }

    targets.push({
      changeDir: change.changeDir,
      changeName: change.changeName,
      state,
      accepted,
      files,
      revision: "",
    });
  }

  return targets;
}

export async function runFullGate(
  reviewCtx: ReviewContext,
  gate: "implementation" | "proposal",
  snapshot: IdleSnapshot,
  deadlineMs: number,
): Promise<GateDecision> {
  const config = gate === "implementation" ? IMPLEMENTATION_CONFIG : PROPOSAL_CONFIG;
  let targets: ReviewTarget[];

  if (gate === "implementation") {
    if (hasPlanningCommand(reviewCtx.request)) {
      return { action: "allow" };
    }

    const implemented: ActiveChangeInfo[] = snapshot.activeChanges.filter(
      (change) => change.isImplemented,
    );
    targets = await selectImplementationTargets(reviewCtx, implemented, snapshot.requestPaths);
  } else {
    targets = await selectProposalTargets(reviewCtx, snapshot);
  }

  if (targets.length === 0) {
    return { action: "allow" };
  }

  const outcome = await runFullReview(reviewCtx, config, targets, snapshot.tips, deadlineMs);
  const gatePath = getGateStatePath(reviewCtx.stateDir, reviewCtx.sessionID, config.gate);

  if (!outcome.isAccepted) {
    const limitReason = await recordStopBlock(
      gatePath,
      outcome.progress,
      MAX_FULL_REVIEW_REVISIONS,
    );
    if (limitReason) {
      return {
        action: "stop",
        stopReason: `${config.title} still fails ${limitReason}.${config.repeatLimitNote}\n\n${outcome.report}`,
        systemMessage: `${config.title} reached its repeat limit. The result was not accepted.`,
      };
    }

    return {
      action: "block",
      feedback: `${AUTOMATIC_REVIEW_PREFIX} ${config.gate}\n${outcome.report}\n\n${outcome.blockInstruction}`,
    };
  }

  const previousBlocks = (await loadState(gatePath)).blocks ?? 0;
  await saveState(gatePath, { blocks: 0 });

  if (config.shouldAlwaysAskForSummary || previousBlocks > 0 || outcome.hasSummaryFindings) {
    const optional = outcome.report
      ? `\n\n${config.optionalFindingsTitle}:\n\n${outcome.report}`
      : "";

    return {
      action: "block",
      feedback: `${AUTOMATIC_REVIEW_PREFIX} ${config.gate}\n${config.title} accepted the ${config.subject}.${optional}\n\n${config.summaryInstruction}`,
    };
  }

  return {
    action: "allow",
    systemMessage: outcome.report
      ? `${config.title} accepted the ${config.subject}. ${config.optionalFindingsTitle}:\n\n${outcome.report}`
      : undefined,
  };
}

function mergeGateDecisions(decisions: readonly GateDecision[]): GateDecision {
  const stopDecisions = decisions.filter((decision) => decision.action === "stop");
  const blockDecisions = decisions.filter((decision) => decision.action === "block");

  if (stopDecisions.length > 0) {
    const details = [
      ...stopDecisions.map((decision) => decision.stopReason ?? decision.systemMessage ?? ""),
      ...blockDecisions.map((decision) => decision.feedback ?? ""),
    ].filter(Boolean);
    const messages = stopDecisions.map((decision) => decision.systemMessage ?? "").filter(Boolean);

    return {
      action: "stop",
      stopReason: details.join("\n\n") || undefined,
      systemMessage: messages.join(" ") || undefined,
    };
  }

  if (blockDecisions.length > 0) {
    const feedbacks = blockDecisions.map((decision) => decision.feedback ?? "").filter(Boolean);

    return {
      action: "block",
      feedback: feedbacks.join("\n\n") || undefined,
    };
  }

  const notes = decisions.map((decision) => decision.systemMessage ?? "").filter(Boolean);
  return { action: "allow", systemMessage: notes.length > 0 ? notes.join("\n\n") : undefined };
}

export async function runAllIdleGates(
  reviewCtx: ReviewContext,
  options?: { planText?: string },
): Promise<GateDecision> {
  if (options?.planText) {
    return runPlanGate(reviewCtx, options.planText);
  }

  const snapshot = await buildIdleSnapshot(reviewCtx.root, reviewCtx.request);
  const quickGates: GateName[] = [
    "necessity",
    "diff",
    "architecture",
    "code-shape",
    "documentation",
    "interface",
  ];
  const deadlineMs = Date.now() + FULL_REVIEW_BUDGET_MS;

  const decisions = await Promise.all([
    ...quickGates.map((gate) => runQuickGate(reviewCtx, gate, snapshot)),
    runFullGate(reviewCtx, "proposal", snapshot, deadlineMs),
    runFullGate(reviewCtx, "implementation", snapshot, deadlineMs),
  ]);

  return mergeGateDecisions(decisions);
}

export async function runManualReview(
  reviewCtx: Omit<ReviewContext, "sessionID" | "reply" | "request" | "isManual">,
  changeName?: string,
): Promise<{ exitCode: number; report: string }> {
  const activeChanges = await getActiveChanges(reviewCtx.root);
  const matching = changeName
    ? activeChanges.filter((dir) => path.basename(dir) === changeName)
    : activeChanges;

  if (changeName && matching.length === 0) {
    return { exitCode: 2, report: `No active OpenSpec change is named \`${changeName}\`.` };
  }

  const implementedDirs: string[] = [];
  for (const changeDir of matching) {
    if (await isImplemented(changeDir)) {
      implementedDirs.push(changeDir);
    }
  }

  if (implementedDirs.length === 0) {
    const names = matching.map((dir) => `\`${path.basename(dir)}\``).join(", ") || "none";
    return {
      exitCode: 2,
      report: `No active OpenSpec change has every task checked. Active changes: ${names}.`,
    };
  }

  const manualCtx: ReviewContext = {
    ...reviewCtx,
    sessionID: "manual-review",
    reply: MANUAL_REVIEW_CANDIDATE,
    request: { prompt: MANUAL_REVIEW_REQUEST },
    isManual: true,
  };

  const targets = await selectImplementationTargets(
    manualCtx,
    implementedDirs.map((changeDir) => ({
      changeDir,
      changeName: path.basename(changeDir),
      prefix: `${path.relative(reviewCtx.root, changeDir).split(path.sep).join("/")}/`,
      getScope: () => getChangeScope(changeDir).catch(() => null),
    })),
    null,
  );
  const sections: string[] = [];

  for (const target of targets) {
    const reviewed = getReviewedPaths(Object.keys(target.files));
    for (const [gate, predicate] of Object.entries(CONTENT_GATE_PREDICATES)) {
      if (gate !== "documentation" && predicate && !reviewed.some(predicate)) {
        sections.push(
          `${target.changeName}: ${gate} skipped, no relevant edits in the scoped patch.`,
        );
      }
    }
  }

  const tips = (await getRevisions(reviewCtx.root)).tips;
  const outcome = await runFullReview(
    manualCtx,
    IMPLEMENTATION_CONFIG,
    targets,
    tips,
    Date.now() + FULL_REVIEW_BUDGET_MS,
  );

  if (outcome.isAccepted) {
    const optional = outcome.report
      ? ` ${IMPLEMENTATION_CONFIG.optionalFindingsTitle}:\n\n${outcome.report}`
      : "";
    sections.push(`${IMPLEMENTATION_CONFIG.title} accepted the change.${optional}`);
  } else {
    sections.push(outcome.report);
  }

  const verdict = outcome.isAccepted
    ? "Result: the review accepted the change in its current state."
    : "Result: the review did not accept the change. Fix the findings above, then run `mise run review` again.";

  return {
    exitCode: outcome.isAccepted ? 0 : 1,
    report: [...sections, verdict].join("\n\n"),
  };
}
