import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import {
  access,
  constants,
  lstat,
  mkdir,
  mkdtemp,
  readdir,
  readFile,
  readlink,
  rm,
  writeFile,
} from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);
const MAX_GIT_BUFFER = 16 * 1024 * 1024;

export async function runGit(
  root: string,
  args: string[],
  env?: NodeJS.ProcessEnv,
): Promise<string> {
  const { stdout } = await execFileAsync("git", args, {
    cwd: root,
    env: env ?? process.env,
    maxBuffer: MAX_GIT_BUFFER,
  });

  return stdout;
}

export async function findRepoRoot(directory: string): Promise<string> {
  try {
    const stdout = await runGit(directory, ["rev-parse", "--show-toplevel"]);
    return stdout.trim() || directory;
  } catch {
    return directory;
  }
}

export async function resolveGitStateDir(directory: string): Promise<string> {
  try {
    const stdout = await runGit(directory, ["rev-parse", "--git-path", "opencode-review"]);
    const raw = stdout.trim();
    return path.isAbsolute(raw) ? raw : path.resolve(directory, raw);
  } catch {
    return path.join(directory, ".git", "opencode-review");
  }
}

export async function isStateDirWritable(stateDir: string): Promise<boolean> {
  try {
    await mkdir(stateDir, { recursive: true });
    await access(stateDir, constants.W_OK);

    const probeFile = path.join(stateDir, `.doctor-probe-${process.pid}`);
    await writeFile(probeFile, "ok\n", "utf8");
    await rm(probeFile, { force: true });

    return true;
  } catch {
    return false;
  }
}

export async function getRevisions(root: string): Promise<{ head: string; tips: string }> {
  const resolveRef = async (ref: string): Promise<string> => {
    try {
      return (await runGit(root, ["rev-parse", "--revs-only", ref])).trim();
    } catch {
      return "";
    }
  };

  const [head, develop] = await Promise.all([resolveRef("HEAD"), resolveRef("refs/heads/develop")]);

  return {
    head,
    tips: `HEAD=${head || "unavailable"} develop=${develop || "unavailable"}`,
  };
}

export async function getEmptyTreeHash(root: string): Promise<string> {
  const stdout = await runGit(root, ["hash-object", "-t", "tree", "/dev/null"]);
  return stdout.trim();
}

export async function getUntrackedPaths(root: string): Promise<string[]> {
  try {
    const stdout = await runGit(root, ["ls-files", "--others", "--exclude-standard", "-z"]);
    return stdout.split("\0").filter(Boolean);
  } catch {
    return [];
  }
}

export async function getChangedPaths(root: string, revision = "HEAD"): Promise<Set<string>> {
  const [diffOut, untracked] = await Promise.all([
    runGit(root, ["diff", "--no-renames", "--name-only", "-z", revision, "--"]),
    getUntrackedPaths(root),
  ]);

  const diffPaths = diffOut.split("\0").filter(Boolean);

  return new Set([...diffPaths, ...untracked]);
}

export async function getFileHashes(
  root: string,
  relativePaths: Iterable<string>,
): Promise<Record<string, string>> {
  const hashes: Record<string, string> = {};

  for (const relativePath of relativePaths) {
    const fullPath = path.join(root, relativePath);
    try {
      const stat = await lstat(fullPath);
      const content = stat.isSymbolicLink()
        ? Buffer.from(await readlink(fullPath), "utf8")
        : await readFile(fullPath);
      const mode = (stat.mode & 0o170100).toString(8);
      const digest = createHash("sha256").update(content).digest("hex");
      hashes[relativePath] = `${mode}:${digest}`;
    } catch {
      hashes[relativePath] = "missing";
    }
  }

  return hashes;
}

export function getPathsChangedSince(
  reviewedFiles: Record<string, string>,
  currentFiles: Record<string, string>,
): string[] {
  const allPaths = new Set([...Object.keys(reviewedFiles), ...Object.keys(currentFiles)]);
  const changed: string[] = [];

  for (const item of allPaths) {
    if (reviewedFiles[item] !== currentFiles[item]) {
      changed.push(item);
    }
  }

  return changed.sort();
}

async function listFilesRecursive(dir: string): Promise<string[]> {
  const entries = await readdir(dir, { withFileTypes: true });
  const files: string[] = [];

  for (const entry of entries) {
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await listFilesRecursive(fullPath)));
    } else if (entry.isFile() || entry.isSymbolicLink()) {
      files.push(fullPath);
    }
  }

  return files.sort();
}

export async function getChangeFileHashes(
  root: string,
  changeDir: string,
): Promise<Record<string, string>> {
  const files = await listFilesRecursive(changeDir);
  const relativePaths = files.map((filePath) =>
    path.relative(root, filePath).split(path.sep).join("/"),
  );

  return getFileHashes(root, relativePaths);
}

export async function getTree(root: string, baseline: string, files: Set<string>): Promise<string> {
  const tempDir = await mkdtemp(path.join(os.tmpdir(), "review-gate-tree-"));

  try {
    const env: NodeJS.ProcessEnv = {
      ...process.env,
      GIT_LITERAL_PATHSPECS: "1",
      GIT_INDEX_FILE: path.join(tempDir, "index"),
    };

    const currentOut = await runGit(
      root,
      ["ls-files", "--cached", "--others", "--exclude-standard", "-z"],
      env,
    );
    const available = new Set(currentOut.split("\0").filter(Boolean));

    await runGit(root, ["read-tree", baseline], env);

    const trackedOut = await runGit(root, ["ls-files", "-z"], env);
    const tracked = new Set(trackedOut.split("\0").filter(Boolean));

    const present: string[] = [];
    for (const file of files) {
      if (!available.has(file)) {
        continue;
      }
      try {
        const stat = await lstat(path.join(root, file));
        if (stat.isFile() || stat.isSymbolicLink()) {
          present.push(file);
        }
      } catch {
        continue;
      }
    }

    const presentSet = new Set(present);
    const removed = [...files].filter((file) => tracked.has(file) && !presentSet.has(file));

    if (removed.length > 0) {
      await runGit(root, ["update-index", "--force-remove", "--", ...removed], env);
    }

    if (present.length > 0) {
      await runGit(root, ["add", "-f", "--", ...present], env);
    }

    return (await runGit(root, ["write-tree"], env)).trim();
  } finally {
    await rm(tempDir, { recursive: true, force: true });
  }
}

const HEX_SHA_PATTERN = /^[0-9a-f]{40,64}$/i;
const SAFE_REVISION_PATTERN = /^(?!-)[A-Za-z0-9._/@^~-]+$/;

async function resolveSafeRevision(root: string, rawRevision: string): Promise<string> {
  const candidate = rawRevision.trim() || "HEAD";
  if (!SAFE_REVISION_PATTERN.test(candidate) || candidate.includes("..")) {
    throw new Error(`Invalid git revision: ${rawRevision}`);
  }

  const resolved = (
    await runGit(root, ["rev-parse", "--verify", "--end-of-options", `${candidate}^{object}`])
  ).trim();
  if (!HEX_SHA_PATTERN.test(resolved)) {
    throw new Error(`Could not resolve git revision: ${rawRevision}`);
  }

  return resolved;
}

function filterSafePaths(paths: readonly string[] | undefined): string[] {
  const safe: string[] = [];

  for (const raw of paths ?? []) {
    const trimmed = raw.trim();
    if (
      !trimmed ||
      trimmed.startsWith(":") ||
      trimmed.startsWith("-") ||
      path.posix.isAbsolute(trimmed) ||
      trimmed.split(/[\\/]/).includes("..")
    ) {
      throw new Error(`Invalid diff path: ${raw}`);
    }

    if (trimmed !== "backend/api/openapi.yaml" && !path.posix.basename(trimmed).includes(".gen.")) {
      safe.push(trimmed);
    }
  }

  return safe;
}

export async function readSafeGitDiff(
  root: string,
  options?: { revision?: string; paths?: string[]; logCount?: number },
): Promise<string> {
  const revision = await resolveSafeRevision(root, options?.revision ?? "HEAD");
  const safePaths = filterSafePaths(options?.paths);
  const logCount =
    typeof options?.logCount === "number" && Number.isFinite(options.logCount)
      ? Math.max(0, Math.min(50, Math.trunc(options.logCount)))
      : 0;
  const hasExplicitPaths = Boolean(options?.paths && options.paths.length > 0);
  const excludeSpecs = [":(exclude,glob)**/*.gen.*", ":(exclude)backend/api/openapi.yaml"];
  const pathArgs = ["--", ...(safePaths.length > 0 ? safePaths : ["."]), ...excludeSpecs];

  const [status, diff, log] = await Promise.all([
    runGit(root, ["status", "--short"]).catch(() => "(unavailable)"),
    hasExplicitPaths && safePaths.length === 0
      ? Promise.resolve("")
      : runGit(root, ["diff", "--no-ext-diff", revision, ...pathArgs]).catch(
          (error: unknown) => `diff unavailable: ${String(error)}`,
        ),
    logCount > 0
      ? runGit(root, ["log", "-n", String(logCount), "--stat", `${revision}..HEAD`]).catch(() => "")
      : Promise.resolve(""),
  ]);

  const sections = [
    `## git status --short\n${status.trim() || "(clean)"}`,
    `## git diff ${revision}\n${diff.trim() || "(empty)"}`,
  ];

  if (log.trim()) {
    sections.push(`## git log ${revision}..HEAD\n${log.trim()}`);
  }

  return sections.join("\n\n");
}
