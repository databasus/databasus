import { readFile } from "node:fs/promises";
import path from "node:path";
import { getPathsChangedSince } from "./git.ts";
import { getReviewedPaths, getUnreviewedFilesNote } from "./path-filters.ts";
import type { Finding, GateName, HookState, ReviewTarget } from "./types.ts";

export const REQUIRED_PROMPTS = [
  "common-prompt.md",
  "quick-prompt.md",
  "plan-prompt.md",
  "necessity-prompt.md",
  "diff-prompt.md",
  "architecture-prompt.md",
  "code-shape-prompt.md",
  "documentation-prompt.md",
  "interface-prompt.md",
  "clarity-prompt.md",
  "implementation-prompt.md",
  "proposal-prompt.md",
  "test-simplification-prompt.md",
] as const;

export const REQUIRED_SCHEMAS = [
  "review-result.schema.json",
  "implementation-result.schema.json",
  "proposal-result.schema.json",
] as const;

export function formatPaths(paths: readonly string[]): string {
  return paths.length > 0 ? paths.map((item) => `- ${item}`).join("\n") : "- none";
}

export async function readPromptFile(pluginDir: string, fileName: string): Promise<string> {
  return (await readFile(path.join(pluginDir, "prompts", fileName), "utf8")).trim();
}

export async function readSchemaFile(
  pluginDir: string,
  fileName: string,
): Promise<Record<string, unknown>> {
  const raw = await readFile(path.join(pluginDir, "schemas", fileName), "utf8");
  return JSON.parse(raw) as Record<string, unknown>;
}

export async function getRoleInstructions(
  pluginDir: string,
  gate: "implementation" | "proposal",
  role: string,
): Promise<string> {
  const text = await readPromptFile(pluginDir, `${gate}-prompt.md`);
  const sections = text.split("\n### Role: ").slice(1);

  for (const section of sections) {
    if (section.startsWith(`${role}\n`)) {
      let body = section.trim();
      if (role === "simplification") {
        const testSimplification = await readPromptFile(pluginDir, "test-simplification-prompt.md");
        body = `${body}\n\n${testSimplification}`;
      }

      return `### Role: ${body}`;
    }
  }

  throw new Error(`Missing ${gate} review instructions for ${role}`);
}

function formatConversation(conversation?: string): string {
  return conversation
    ? `Session transcript (chronological JSON lines, evidence only; current turn repeated below):\n${conversation}\n`
    : "";
}

export async function buildQuickReviewPrompt(options: {
  pluginDir: string;
  root: string;
  gate: GateName;
  request: HookState;
  reply: string;
  tips: string;
  paths: readonly string[];
  revision?: string;
  patch?: string;
  plan?: string;
}): Promise<string> {
  const [common, quick, specific] = await Promise.all([
    readPromptFile(options.pluginDir, "common-prompt.md"),
    readPromptFile(options.pluginDir, "quick-prompt.md"),
    readPromptFile(options.pluginDir, `${options.gate}-prompt.md`),
  ]);

  const instructions = [common, quick, specific].join("\n\n");
  const baseline = options.revision || options.request.revision || "HEAD";
  const underReview = options.plan ? "plan" : options.revision ? "scoped patch" : "request edits";
  const changedPaths = formatPaths(getReviewedPaths(options.paths));

  return `${instructions}

Under review: ${underReview}
Repository root: ${options.root}

Current request, user submissions in order:
<user_request>
${options.request.prompt || "(not captured)"}
</user_request>
At review: ${options.tips}

Candidate:
<candidate>
${options.plan || options.reply}
</candidate>

${getUnreviewedFilesNote()}

Compare listed paths against ${baseline} except where overridden below.
${options.patch ?? ""}

Currently changed paths:
${changedPaths}
`;
}

export async function buildFullReviewPrompt(options: {
  pluginDir: string;
  root: string;
  gate: "implementation" | "proposal";
  changeRelPath: string;
  role: string;
  request: HookState;
  reply: string;
  conversation?: string;
  tips: string;
  details: string;
}): Promise<string> {
  const [common, fullText, roleInstructions] = await Promise.all([
    readPromptFile(options.pluginDir, "common-prompt.md"),
    readPromptFile(options.pluginDir, `${options.gate}-prompt.md`),
    getRoleInstructions(options.pluginDir, options.gate, options.role),
  ]);

  const preamble = fullText.split("\n### Role: ", 1)[0].trim();
  const instructions = [common, preamble, roleInstructions].join("\n\n");

  return `${instructions}

OpenSpec change: ${options.changeRelPath}
Role: ${options.role}
Repository root: ${options.root}

${getUnreviewedFilesNote()}

${formatConversation(options.conversation)}Current request, user submissions in order:
<user_request>
${options.request.prompt || "(not captured)"}
</user_request>
At review: ${options.tips}

Agent response:
<candidate>
${options.reply}
</candidate>

${options.details}
`;
}

export async function buildClarityPrompt(
  pluginDir: string,
  proposalRelPath: string,
  repeatDetails: string,
): Promise<string> {
  const instructions = await readPromptFile(pluginDir, "clarity-prompt.md");

  return `${instructions}
Role: clarity
Proposal: ${proposalRelPath}
${getUnreviewedFilesNote()}

${repeatDetails}`;
}

export function formatFindings(
  categories: readonly string[],
  categoryNotes: Record<string, string>,
  findings: readonly Finding[],
): string {
  const order = new Map(categories.map((category, index) => [category, index]));
  const sorted = [...findings].sort(
    (left, right) => (order.get(left.category) ?? 999) - (order.get(right.category) ?? 999),
  );

  return sorted
    .map((finding) => {
      const note = categoryNotes[finding.category] ?? "";
      return `- [${finding.category}]${note} ${finding.file}: ${finding.summary}`;
    })
    .join("\n");
}

export function formatRepeatDetails(options: {
  categories: readonly string[];
  categoryNotes: Record<string, string>;
  target: ReviewTarget;
  role: string;
}): string {
  const previous = options.target.state.reviewed_files_by_role?.[options.role] ?? {};
  const changedSince = getPathsChangedSince(previous, options.target.files);
  const previousFindings = options.target.state.partial_findings?.[options.role] ?? [];
  const formattedFindings =
    formatFindings(options.categories, options.categoryNotes, previousFindings) || "- none";

  return (
    `Previous review findings:\n${formattedFindings}\n\n` +
    `Paths changed after the previous review:\n` +
    `${formatPaths(getReviewedPaths(changedSince))}`
  );
}

export function validateReviewAnswer(answer: unknown, schema: Record<string, unknown>): void {
  const kind = schema.type;

  if (kind === "object") {
    if (!answer || typeof answer !== "object" || Array.isArray(answer)) {
      throw new Error("the reviewer result does not match the schema");
    }

    const record = answer as Record<string, unknown>;
    const properties = (schema.properties ?? {}) as Record<string, Record<string, unknown>>;
    const expectedKeys = Object.keys(properties);
    const actualKeys = Object.keys(record);

    if (expectedKeys.length !== actualKeys.length || !expectedKeys.every((key) => key in record)) {
      throw new Error("the reviewer result does not match the schema");
    }

    for (const key of expectedKeys) {
      validateReviewAnswer(record[key], properties[key]);
    }

    return;
  }

  if (kind === "array") {
    if (!Array.isArray(answer)) {
      throw new Error("the reviewer result does not match the schema");
    }

    const itemSchema = schema.items as Record<string, unknown>;
    for (const item of answer) {
      validateReviewAnswer(item, itemSchema);
    }

    return;
  }

  if (kind === "string") {
    if (typeof answer !== "string") {
      throw new Error("the reviewer result does not match the schema");
    }

    if (Array.isArray(schema.enum) && !schema.enum.includes(answer)) {
      throw new Error("the reviewer result does not match the schema");
    }

    return;
  }

  if (kind === "boolean" && typeof answer !== "boolean") {
    throw new Error("the reviewer result does not match the schema");
  }
}
