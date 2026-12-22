import {
  AUTOMATIC_REVIEW_PREFIX,
  hasPlanningCommand,
  type IdleSnapshot,
  MAX_REVISIONS,
  recordStopBlock,
  type ReviewContext,
} from "./changes.ts";
import { getFileHashes, getRevisions, getTree, runGit } from "./git.ts";
import {
  isCodePath,
  isDocumentationPath,
  isInterfacePath,
  isReviewedPath,
} from "./path-filters.ts";
import { buildQuickReviewPrompt } from "./prompts.ts";
import {
  describeReviewerError,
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
import type { GateDecision, GateName } from "./types.ts";

export const CONTENT_GATE_PREDICATES: Partial<Record<GateName, (filePath: string) => boolean>> = {
  "code-shape": isCodePath,
  documentation: isDocumentationPath,
  interface: isInterfacePath,
};

const NECESSITY_PATH_PATTERN =
  /^openspec\/changes\/(?!archive\/)[^/]+\/((proposal|design)\.md|specs\/.+)$/;

export async function runQuickReviewer(
  reviewCtx: ReviewContext,
  prompt: string,
  title: string,
): Promise<{ accepted: boolean; reason: string }> {
  try {
    const raw = await reviewCtx.tracker.runReviewer({
      ctx: reviewCtx.ctx,
      pluginDir: reviewCtx.pluginDir,
      prompt,
      model: reviewCtx.quickModel,
      schemaFile: "review-result.schema.json",
      timeoutMs: QUICK_TIMEOUT_MS,
      title,
    });

    const ok = raw.ok === true;
    const reason = typeof raw.reason === "string" ? raw.reason.trim() : "";

    if (ok) {
      return { accepted: true, reason };
    }

    return {
      accepted: false,
      reason: reason || "The reviewer rejected the result without a reason.",
    };
  } catch (error: unknown) {
    return { accepted: false, reason: describeReviewerError(error) };
  }
}

export async function runPlanGate(
  reviewCtx: ReviewContext,
  planText: string,
): Promise<GateDecision> {
  const trimmedPlan = planText.trim();
  if (!trimmedPlan) {
    return { action: "allow" };
  }

  const tips = (await getRevisions(reviewCtx.root)).tips;
  const gatePath = getGateStatePath(reviewCtx.stateDir, reviewCtx.sessionID, "plan");
  const state = await loadState(gatePath);

  const planGates: GateName[] = ["plan", "necessity", "architecture"];
  const results = await Promise.all(
    planGates.map(async (gate) => {
      const prompt = await buildQuickReviewPrompt({
        pluginDir: reviewCtx.pluginDir,
        root: reviewCtx.root,
        gate,
        request: reviewCtx.request,
        reply: reviewCtx.reply,
        tips,
        paths: [],
        plan: trimmedPlan,
      });
      const result = await runQuickReviewer(reviewCtx, prompt, `review:${gate}`);
      return { gate, result };
    }),
  );

  const reasons = results
    .filter(({ result }) => !result.accepted)
    .map(({ gate, result }) => `[${gate}] ${result.reason}`);

  if (reasons.length === 0) {
    await saveState(gatePath, { blocks: 0 });
    return { action: "allow" };
  }

  const combined = reasons.join("\n\n");
  const blocks = (state.blocks ?? 0) + 1;
  await saveState(gatePath, { blocks });

  if (blocks > MAX_REVISIONS) {
    return {
      action: "stop",
      stopReason: `Automatic plan review still fails after ${MAX_REVISIONS} revisions: ${combined}`,
      systemMessage: "Automatic plan review reached its revision limit. The plan was not accepted.",
    };
  }

  return {
    action: "block",
    feedback: `${AUTOMATIC_REVIEW_PREFIX} plan\n${combined}\nRevise the plan and show it again.`,
  };
}

export async function runQuickGate(
  reviewCtx: ReviewContext,
  gate: GateName,
  snapshot: IdleSnapshot,
): Promise<GateDecision> {
  const paths = new Set(snapshot.requestPaths);
  const planningCommand = hasPlanningCommand(reviewCtx.request);

  for (const change of snapshot.activeChanges) {
    const artifacts = [...paths].filter((item) => item.startsWith(change.prefix));

    if (gate === "necessity" && artifacts.length > 0) {
      const implState = await loadState(
        getChangeStatePath(
          reviewCtx.stateDir,
          reviewCtx.profileIdentity,
          "implementation",
          change.changeName,
        ),
      );
      if (implState.partial_findings) {
        for (const item of artifacts) {
          paths.delete(item);
        }
      }
    }

    if (artifacts.length > 0 && change.isUnstarted && (await change.getPlanningComplete())) {
      for (const item of artifacts) {
        paths.delete(item);
      }
    } else if (change.isImplemented && !planningCommand) {
      for (const item of artifacts) {
        paths.delete(item);
      }

      const scope = await change.getScope();
      if (scope) {
        for (const owned of scope.ownedPaths) {
          paths.delete(owned);
        }
      }
    }
  }

  let candidatePaths = [...paths];
  if (gate === "necessity") {
    candidatePaths = candidatePaths.filter((item) => NECESSITY_PATH_PATTERN.test(item));
  }

  const predicate = CONTENT_GATE_PREDICATES[gate] ?? isReviewedPath;
  const selected = candidatePaths.filter((item) => isReviewedPath(item) && predicate(item)).sort();

  const gatePath = getGateStatePath(reviewCtx.stateDir, reviewCtx.sessionID, gate);
  if (selected.length === 0) {
    return { action: "allow" };
  }

  const fileHashes = await getFileHashes(reviewCtx.root, selected);
  const digest = fingerprint({
    files: fingerprint(fileHashes),
    profile: reviewCtx.profileIdentity,
    request: reviewCtx.request.prompt ?? "",
    tips: gate === "diff" ? snapshot.tips : "",
  });

  const existing = await loadState(gatePath);
  if (existing.accepted === digest) {
    return { action: "allow" };
  }

  let patch = "";
  const baselineFiles = reviewCtx.request.baseline_files ?? {};
  const pendingSelected = selected.filter((item) => item in baselineFiles);
  if (pendingSelected.length > 0 && reviewCtx.request.tree) {
    const startTree = reviewCtx.request.tree;
    const endTree = await getTree(reviewCtx.root, startTree, new Set(pendingSelected));
    const diff = await runGit(reviewCtx.root, ["diff", "--no-ext-diff", "-U0", startTree, endTree]);
    patch = `For pending files judge only this diff:\n${diff}`;
  }

  const prompt = await buildQuickReviewPrompt({
    pluginDir: reviewCtx.pluginDir,
    root: reviewCtx.root,
    gate,
    request: reviewCtx.request,
    reply: reviewCtx.reply,
    tips: snapshot.tips,
    paths: selected,
    patch,
  });

  const result = await runQuickReviewer(reviewCtx, prompt, `review:${gate}`);
  const isUnavailable = result.reason.startsWith(REVIEWER_ERROR_PREFIX);

  if (result.accepted) {
    await saveState(gatePath, { blocks: 0, accepted: digest });
    return { action: "allow", systemMessage: result.reason || undefined };
  }

  const limitReason = await recordStopBlock(
    gatePath,
    {
      unresolved: isUnavailable ? "" : result.reason,
      stage: "",
      unparsedPlans: 0,
      hasReplacementOutage: false,
    },
    MAX_REVISIONS,
  );

  if (limitReason) {
    return {
      action: "stop",
      stopReason: `Automatic review (${gate}) still fails ${limitReason}: ${result.reason}`,
      systemMessage: `Automatic review (${gate}) reached its revision limit. The result was not accepted.`,
    };
  }

  const instruction = isUnavailable
    ? "Retry the unavailable review. Change files only for a verified finding."
    : `Fix only verified blockers in the ${gate === "necessity" ? "OpenSpec proposal" : "finished change"}. ` +
      "Leave advice optional. Then give the user a summary of the final state, " +
      "without retelling this review, its findings or your fixes. The review will repeat.";

  return {
    action: "block",
    feedback: `${AUTOMATIC_REVIEW_PREFIX} ${gate}\n${result.reason}\n${instruction}`,
  };
}
