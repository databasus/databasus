import { createHash } from "node:crypto";
import { mkdir, readdir, readFile, rename, rm, writeFile } from "node:fs/promises";
import path from "node:path";
import type { GateName, HookState, ReviewProfile } from "./types.ts";

export const EXECUTION_POLICY_VERSION = 2;

export const ALL_GATES: readonly GateName[] = [
  "plan",
  "necessity",
  "diff",
  "architecture",
  "code-shape",
  "documentation",
  "interface",
  "implementation",
  "proposal",
];

export function fingerprint(value: Record<string, string>): string {
  const sortedKeys = Object.keys(value).sort();
  const ordered: Record<string, string> = {};

  for (const key of sortedKeys) {
    ordered[key] = value[key];
  }

  return createHash("sha256").update(JSON.stringify(ordered)).digest("hex");
}

export function sanitizeSessionKey(sessionID: string): string {
  return (sessionID || "unknown").replace(/[^A-Za-z0-9_.-]/g, "_");
}

export function getRequestStatePath(stateDir: string, sessionID: string): string {
  return path.join(stateDir, `${sanitizeSessionKey(sessionID)}.json`);
}

export function getGateStatePath(stateDir: string, sessionID: string, gate: GateName): string {
  return path.join(stateDir, `${sanitizeSessionKey(sessionID)}.${gate}.json`);
}

export function getChangeStatePath(
  stateDir: string,
  profileIdentity: string,
  gate: GateName,
  changeName: string,
): string {
  return path.join(stateDir, "opencode", profileIdentity, gate, `${changeName}.json`);
}

export async function loadState(filePath: string): Promise<HookState> {
  try {
    const raw = await readFile(filePath, "utf8");
    const parsed: unknown = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return {};
    }

    return parsed as HookState;
  } catch {
    return {};
  }
}

export async function saveState(filePath: string, state: HookState): Promise<void> {
  await mkdir(path.dirname(filePath), { recursive: true });

  const tempPath = `${filePath}.${process.pid}.${Date.now()}.tmp`;
  await writeFile(tempPath, JSON.stringify(state), "utf8");
  await rename(tempPath, filePath);
}

export async function clearSessionGateStates(stateDir: string, sessionID: string): Promise<void> {
  await Promise.all(
    ALL_GATES.map((gate) => rm(getGateStatePath(stateDir, sessionID, gate), { force: true })),
  );
}

export async function computeReviewProfileIdentity(
  pluginDir: string,
  profile: ReviewProfile,
): Promise<string> {
  const promptsDir = path.join(pluginDir, "prompts");
  const schemasDir = path.join(pluginDir, "schemas");
  const digests: Record<string, string> = {};

  for (const [dir, suffix] of [
    [promptsDir, "-prompt.md"],
    [schemasDir, ".schema.json"],
  ] as const) {
    try {
      const entries = (await readdir(dir)).filter((name) => name.endsWith(suffix)).sort();
      for (const entry of entries) {
        const content = await readFile(path.join(dir, entry));
        digests[`${path.basename(dir)}/${entry}`] = createHash("sha256")
          .update(content)
          .digest("hex");
      }
    } catch {
      continue;
    }
  }

  const identity = {
    profile,
    inputs: digests,
    execution_policy: EXECUTION_POLICY_VERSION,
  };

  return createHash("sha256").update(JSON.stringify(identity)).digest("hex");
}
