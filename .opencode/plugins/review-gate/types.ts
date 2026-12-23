import type { Plugin } from "@opencode/plugin";

export type ReviewGateContext = {
  readonly location: Pick<Plugin.Context["location"], "directory">;
  readonly model: Pick<Plugin.Context["model"], "list" | "default" | "transform">;
  readonly agent: Pick<Plugin.Context["agent"], "list">;
  readonly tool: Pick<Plugin.Context["tool"], "list" | "transform" | "hook">;
  readonly permission: Pick<Plugin.Context["permission"], "hook">;
  readonly session: Pick<
    Plugin.Context["session"],
    | "list"
    | "create"
    | "get"
    | "remove"
    | "switchAgent"
    | "switchModel"
    | "prompt"
    | "synthetic"
    | "interrupt"
    | "wait"
    | "context"
    | "hook"
  >;
  readonly rpc: Pick<Plugin.Context["rpc"], "register">;
};

export type SdkModelInfo = Awaited<ReturnType<ReviewGateContext["model"]["list"]>>["data"][number];
export type SdkAgentInfo = Awaited<ReturnType<ReviewGateContext["agent"]["list"]>>["data"][number];
export type SdkSessionInfo = Awaited<ReturnType<ReviewGateContext["session"]["get"]>>;
export type SdkSessionMessage = Awaited<
  ReturnType<ReviewGateContext["session"]["context"]>
>[number];

export interface ModelRef {
  providerID: string;
  id: string;
  variant?: string;
}

export type GateName =
  | "plan"
  | "necessity"
  | "diff"
  | "architecture"
  | "code-shape"
  | "documentation"
  | "interface"
  | "implementation"
  | "proposal";

export interface Finding {
  category: string;
  file: string;
  summary: string;
}

export interface QuickReviewResult {
  ok: boolean;
  reason: string;
}

export interface FullReviewResult {
  findings: Finding[];
}

export type ReviewSubmission = QuickReviewResult | FullReviewResult;

export interface HookState {
  tree?: string;
  revision?: string;
  baseline_files?: Record<string, string>;
  prompt?: string;
  turn_id?: string;
  feedback?: string;
  blocks?: number;
  unresolved?: number | string;
  stage?: string;
  unparsed_plans?: number;
  stalled_repeats?: number;
  accepted?: string;
  partial_findings?: Record<string, Finding[]>;
  reviewed_files_by_role?: Record<string, Record<string, string>>;
  unavailable_roles?: string[];
}

export interface ReviewProfile {
  providerID: string;
  modelID: string;
  quickVariant: string;
  fullVariant: string;
}

export interface ReviewProgress {
  unresolved: number | string;
  stage: string;
  unparsedPlans: number;
  hasReplacementOutage: boolean;
}

export interface ReviewTarget {
  changeDir: string;
  changeName: string;
  state: HookState;
  accepted: string;
  files: Record<string, string>;
  revision: string;
}

export interface ReviewJob {
  changeName: string;
  role: string;
  prompt: string;
  allowed: readonly string[];
  isFull: boolean;
}

export interface FullReviewOutcome {
  isAccepted: boolean;
  report: string;
  blockInstruction: string;
  hasSummaryFindings: boolean;
  progress: ReviewProgress;
}

export interface GateDecision {
  action: "allow" | "block" | "stop";
  feedback?: string;
  systemMessage?: string;
  stopReason?: string;
}
