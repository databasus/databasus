import { spawn } from "node:child_process";
import { once } from "node:events";
import fs from "node:fs";
import { join } from "node:path";
import { conflict, getServer } from "./postgres-owner.js";
import { platform } from "./platform.js";
import { executable, isWindows } from "./tools.js";
import { hasSafeFile } from "./profile.js";

export const uncertainRecovery =
  "Internal database recovery may still be running. Wait before reopening Databasus.";

function clearProbePid({ root, saved, bin, pid }) {
  if (getServer({ root, saved, bin })) throw new Error(conflict);

  const file = join(root, "postgres/postmaster.pid");
  if (!hasSafeFile(file)) return;

  if (platform.readText(file).split(/\r?\n/, 1)[0] !== `-${pid}`) throw new Error(conflict);

  fs.unlinkSync(file);
}

async function resetWal({ bin, options, signal }) {
  const deadline = AbortSignal.timeout(60000);
  const wait = signal ? AbortSignal.any([signal, deadline]) : deadline;
  const reset = spawn(executable(join(bin, "pg_resetwal")), ["-f", "postgres"], {
    ...options,
    detached: isWindows,
  });

  try {
    const [status] = await once(reset, "exit", { signal: wait });
    if (status !== 0) throw new Error("PostgreSQL WAL reset failed");
  } catch (error) {
    if (error.name !== "AbortError") throw error;

    reset.unref();
    throw new Error(uncertainRecovery);
  }
}

function hasWindowsRecoveryFailure({ code, output, start, pid }) {
  // External termination can return 1, and the Windows fast-fail code also covers unrelated crashes.
  if (code !== 1 && code !== 0xc0000409) return false;

  const length = fs.fstatSync(output).size - start;
  if (length <= 0 || length > 8192) return false;

  const diagnostics = Buffer.alloc(length);
  if (fs.readSync(output, diagnostics, 0, length, start) !== length) return false;

  const severity = code === 1 ? "FATAL" : "PANIC";
  const [preceding, failure] = diagnostics.toString().split(`[${pid}] ${severity}:`);

  // A failed WAL read can cause the same checkpoint panic as a missing segment.
  if (!failure || /\]\s+\w+:\s+(?!00000:)[A-Z0-9]{5}:/.test(preceding)) return false;

  return /^\s*XX00[01]:/.test(failure) && /LOCATION:\s+\w+, xlog\w*\.c:\d+/.test(failure);
}

export async function recoverPostgres({ root, saved, bin, lock, log, signal }) {
  signal?.throwIfAborted();

  const output = fs.openSync(log, "a+", 0o600);
  try {
    const options = { cwd: root, windowsHide: true, stdio: ["ignore", output, output, lock] };
    const args = ["--single", "-D", "postgres", "-c", "jit=off"];
    if (isWindows) args.push("-c", "log_error_verbosity=verbose", "-c", "log_min_messages=log");

    const start = fs.fstatSync(output).size;
    const probe = spawn(executable(join(bin, "postgres")), [...args, "postgres"], {
      ...options,
      signal,
      timeout: 60000,
      killSignal: "SIGKILL",
    });
    const [code, reason] = await once(probe, "exit");
    signal?.throwIfAborted();

    if (code === 0) return;

    const hasFailedToOpen = isWindows
      ? hasWindowsRecoveryFailure({ code, output, start, pid: probe.pid })
      : code === 1 || reason === "SIGABRT";
    if (probe.killed || !hasFailedToOpen) {
      throw new Error("PostgreSQL recovery interrupted");
    }

    clearProbePid({ root, saved, bin, pid: probe.pid });

    fs.writeSync(output, "Forcing WAL reset. Data loss or inconsistent data is possible.\n");

    await resetWal({ bin, options, signal });
  } finally {
    fs.closeSync(output);
  }
}
