import { execFile } from "node:child_process";
import { access, constants } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);

export interface MiseToolResult {
  exitCode: number;
  stdout: string;
  stderr: string;
}

export async function findMiseBinary(options?: {
  pathEnv?: string;
  homeDir?: string;
}): Promise<string | null> {
  const pathEnv = options?.pathEnv ?? process.env.PATH ?? "";
  const homeDir = options?.homeDir ?? os.homedir();
  const candidates = [
    ...pathEnv
      .split(path.delimiter)
      .filter(Boolean)
      .map((dir) => path.join(dir, "mise")),
    path.join(homeDir, ".local", "bin", "mise"),
  ];

  for (const candidate of candidates) {
    try {
      await access(candidate, constants.X_OK);
      return candidate;
    } catch {
      continue;
    }
  }

  return null;
}

export async function runViaMise(
  root: string,
  args: string[],
  timeoutMs: number,
  options?: { pathEnv?: string; homeDir?: string },
): Promise<MiseToolResult> {
  const miseBinary = await findMiseBinary(options);
  if (!miseBinary) {
    throw new Error(
      `mise is required to run pinned ${args[0]} without auto-installing, but mise was not found. Run \`mise run doctor\`.`,
    );
  }

  const commandArgs = ["exec", "--", ...args];
  const env: NodeJS.ProcessEnv = {
    ...process.env,
    MISE_EXEC_AUTO_INSTALL: "false",
    PYTHONDONTWRITEBYTECODE: "1",
  };

  try {
    const { stdout, stderr } = await execFileAsync(miseBinary, commandArgs, {
      cwd: root,
      env,
      timeout: timeoutMs,
      maxBuffer: 8 * 1024 * 1024,
    });

    return { exitCode: 0, stdout, stderr };
  } catch (error: unknown) {
    const err = error as NodeJS.ErrnoException & {
      code?: number | string;
      stdout?: string;
      stderr?: string;
      killed?: boolean;
    };

    if (err.code === "ENOENT") {
      throw new Error(`Missing required tool: ${args[0]}`);
    }

    if (err.killed) {
      throw new Error(
        `Command timed out after ${Math.round(timeoutMs / 1000)}s: ${args.join(" ")}`,
      );
    }

    return {
      exitCode: typeof err.code === "number" ? err.code : 1,
      stdout: err.stdout ?? "",
      stderr: err.stderr ?? String(error),
    };
  }
}

export async function checkPinnedTool(root: string, tool: string): Promise<string | null> {
  const miseBinary = await findMiseBinary();
  if (!miseBinary) {
    return null;
  }

  try {
    const { stdout } = await execFileAsync(miseBinary, ["which", tool], {
      cwd: root,
      env: { ...process.env, MISE_EXEC_AUTO_INSTALL: "false" },
      timeout: 15_000,
    });

    return stdout.trim() || null;
  } catch {
    return null;
  }
}
