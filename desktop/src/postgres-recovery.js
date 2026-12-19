import { spawn } from "node:child_process";
import { once } from "node:events";
import fs from "node:fs";
import { join } from "node:path";
import { conflict, getServer } from "./postgres-owner.js";
import { hasSafeFile } from "./profile.js";

export const uncertainRecovery =
  "Internal database recovery may still be running. Wait before reopening Databasus.";

function clearProbePid({ root, saved, bin, pid }) {
  if (getServer({ root, saved, bin })) throw new Error(conflict);

  const file = join(root, "postgres/postmaster.pid");
  if (!hasSafeFile(file)) return;

  if (!fs.readFileSync(file, "utf8").startsWith(`-${pid}\n`)) throw new Error(conflict);

  fs.unlinkSync(file);
}

async function resetWal({ bin, options, signal }) {
  const deadline = AbortSignal.timeout(60000);
  const wait = signal ? AbortSignal.any([signal, deadline]) : deadline;
  const reset = spawn(join(bin, "pg_resetwal"), ["-f", "postgres"], options);

  try {
    const [status] = await once(reset, "exit", { signal: wait });
    if (status !== 0) throw new Error("PostgreSQL WAL reset failed");
  } catch (error) {
    if (error.name !== "AbortError") throw error;

    reset.unref();
    throw new Error(uncertainRecovery);
  }
}

export async function recoverPostgres({ root, saved, bin, lock, log, signal }) {
  signal?.throwIfAborted();

  const output = fs.openSync(log, "a", 0o600);
  try {
    const options = { cwd: root, stdio: ["ignore", output, output, lock] };
    const args = ["--single", "-D", "postgres", "-c", "jit=off", "postgres"];
    const probe = spawn(join(bin, "postgres"), args, {
      ...options,
      signal,
      timeout: 60000,
      killSignal: "SIGKILL",
    });
    const [code, reason] = await once(probe, "exit");
    signal?.throwIfAborted();

    if (code === 0) return;

    // PostgreSQL raises SIGABRT when a missing checkpoint causes a PANIC.
    if (probe.killed || (code !== 1 && reason !== "SIGABRT")) {
      throw new Error("PostgreSQL recovery interrupted");
    }

    clearProbePid({ root, saved, bin, pid: probe.pid });

    fs.writeSync(output, "Forcing WAL reset. Data loss or inconsistent data is possible.\n");

    await resetWal({ bin, options, signal });
  } finally {
    fs.closeSync(output);
  }
}
