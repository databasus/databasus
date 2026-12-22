import { readFile } from "node:fs/promises";
import path from "node:path";
import { getTree, runGit } from "./git.ts";
import { USER_API_CONTRACT } from "./path-filters.ts";

const LOCK_FILES = new Set([
  "aube-lock.yaml",
  "go.sum",
  "mise.lock",
  "package-lock.json",
  "pnpm-lock.yaml",
  "uv.lock",
]);

export interface ChangeScope {
  baseline: string;
  ownedPaths: Set<string>;
  impact: string;
}

export function getOwnedPaths(impact: string): Set<string> {
  const compacted = impact.replace(/^[ \t]*\n/gm, "");
  const match = compacted.match(/^Owned paths:\n((?:- .+(?:\n|$))+)/m);
  if (!match) {
    throw new Error("List Owned paths in Impact.");
  }

  const paths = new Set<string>();
  for (const line of match[1].trimEnd().split("\n")) {
    const relativePath = line.slice(2);
    const normalized = path.posix.normalize(relativePath);
    const segments = relativePath.split("/");

    if (
      relativePath === "." ||
      relativePath === "" ||
      path.posix.isAbsolute(relativePath) ||
      segments.includes("..") ||
      normalized !== relativePath
    ) {
      throw new Error(`Use a repository-relative file path for '${relativePath}'.`);
    }

    paths.add(relativePath);
  }

  return paths;
}

export function isCountedPath(relativePath: string): boolean {
  if (
    relativePath === USER_API_CONTRACT ||
    relativePath.startsWith("openspec/changes/") ||
    relativePath.startsWith("openspec/specs/") ||
    relativePath.startsWith(".mise/locks/")
  ) {
    return false;
  }

  const fileName = path.posix.basename(relativePath);

  return (
    !LOCK_FILES.has(fileName) &&
    !fileName.includes(".gen.") &&
    !(relativePath.startsWith("assets/desktop/") && fileName === "SHA256SUMS")
  );
}

export async function getChangeScope(changeDir: string): Promise<ChangeScope> {
  const proposal = await readFile(path.join(changeDir, "proposal.md"), "utf8");
  const sectionMatch = proposal.match(/(?:^|\n)## Impact\n([\s\S]*?)(?=\n## |$)/);
  const impact = sectionMatch ? sectionMatch[1] : "";
  const baselineMatch = impact.match(/^Change baseline: ([0-9a-f]{40})$/m);

  if (!baselineMatch) {
    throw new Error("Record the full Change baseline commit in Impact.");
  }

  return {
    baseline: baselineMatch[1],
    ownedPaths: getOwnedPaths(impact),
    impact,
  };
}

export async function measureChange(
  root: string,
  changeDir: string,
): Promise<{ report: string; accepted: boolean }> {
  const { baseline, ownedPaths, impact } = await getChangeScope(changeDir);
  const countedPaths = new Set([...ownedPaths].filter(isCountedPath));
  const tree = await getTree(root, baseline, countedPaths);
  const stats = await runGit(root, ["diff", "--numstat", "-z", "-M", baseline, tree]);

  let additions = 0;
  const binaries: string[] = [];
  const entries = stats.split("\0");
  if (entries.at(-1) === "") {
    entries.pop();
  }

  for (let index = 0; index < entries.length; index += 1) {
    const entry = entries[index];
    const firstTab = entry.indexOf("\t");
    const secondTab = entry.indexOf("\t", firstTab + 1);
    if (firstTab === -1 || secondTab === -1) {
      continue;
    }

    const added = entry.slice(0, firstTab);
    let filePath = entry.slice(secondTab + 1);
    if (!filePath && index + 2 < entries.length) {
      filePath = `${entries[index + 1]} -> ${entries[index + 2]}`;
      index += 2;
    }

    if (added === "-") {
      binaries.push(filePath);
    } else {
      additions += Number.parseInt(added, 10);
    }
  }

  let report = `${additions} additions`;
  if (binaries.length > 0) {
    report += `. Binary files: ${binaries.join(", ")}`;
  }

  if (additions > 500) {
    if (!impact.split("\n").includes("Behavior-preserving refactor: yes")) {
      return {
        report: `${report}. Simplify and remeasure. Split by outcome if still above 500.`,
        accepted: false,
      };
    }
  } else if (additions > 300 && !/^Size rationale: \S/m.test(impact)) {
    return {
      report:
        `${report}. Simplify and remeasure. Only if 301–500 lines remain, use Size rationale ` +
        "in Impact to explain what you tried to cut and what further cuts would lose.",
      accepted: false,
    };
  }

  return { report, accepted: true };
}

export async function checkChangeBudget(
  root: string,
  changeDir: string,
): Promise<{ report: string; accepted: boolean }> {
  const changeName = path.basename(changeDir);

  try {
    const result = await measureChange(root, changeDir);
    return { report: `${changeName}: ${result.report}`, accepted: result.accepted };
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : String(error);
    return { report: `${changeName}: Cannot measure change: ${message}`, accepted: false };
  }
}
