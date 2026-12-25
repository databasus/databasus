import { platform } from "./platform.js";
import { once } from "node:events";
import { executable, getTools, isWindows } from "./tools.js";
import { execFile, spawn } from "node:child_process";
import fs from "node:fs";
import { join } from "node:path";
import { promisify } from "node:util";
import { hasSafeFile, prepareDirectory } from "./profile.js";
import { conflict, getServer } from "./postgres-owner.js";
import { recoverPostgres } from "./postgres-recovery.js";

const execute = promisify(execFile);

async function initialize({ root, candidate, run, signal, bin }) {
  const password = join(root, "initdb.pw");
  const file = fs.openSync(password, "wx", 0o600);
  try {
    prepareDirectory(root);
    if (!hasSafeFile(password) || fs.lstatSync(password).ino !== fs.fstatSync(file).ino) {
      throw new Error("Unsafe initdb password file");
    }

    fs.writeFileSync(file, candidate.postgresPassword);

    const args = ["-D", "postgres", "--encoding=UTF8", "--locale=C"];
    if (isWindows) args.push(...platform.getInitdbOptions(bin));
    args.push("--username=postgres", "--auth=scram-sha-256", "--pwfile=" + password);
    await run("initdb", args, { signal });
  } finally {
    fs.closeSync(file);
    fs.unlinkSync(password);
  }
}

function prepareLog(root, name = "postgres.log") {
  prepareDirectory(join(root, "logs"));
  const log = join(root, "logs", name);
  if (!hasSafeFile(log)) fs.closeSync(fs.openSync(log, "wx", 0o600));

  return log;
}

function inspectPostgres({ root, saved, lock }, { resources = process.resourcesPath, signal }) {
  const bin = join(getTools(resources), isWindows ? "bin" : "lib/postgresql/17/bin");

  let owner = getServer({ root, saved, bin });
  let managed = owner && saved;

  const limits = { cwd: root, timeout: 60000, killSignal: "SIGKILL", windowsHide: true };
  const run = (tool, args, options) =>
    execute(executable(join(bin, tool)), args, { ...limits, ...options });

  async function control(...args) {
    const output = fs.openSync(prepareLog(root, "control.log"), "a");
    try {
      // A detached pg_ctl leaves its cmd.exe child to create a new, visible console.
      const child = spawn(
        executable(join(bin, "pg_ctl")),
        [...args, "-D", "postgres", "-w", "-t", "30"],
        { ...limits, stdio: ["ignore", output, output] },
      );
      const [code] = await once(child, "exit");
      if (code !== 0) throw new Error("PostgreSQL control failed");
    } finally {
      fs.closeSync(output);
    }
  }

  async function start(candidate) {
    if (!saved) await initialize({ root, candidate, run, signal, bin });

    if (getServer({ root, saved: candidate, bin }) !== owner) throw new Error(conflict);

    const log = prepareLog(root);
    if (owner) return;

    if (saved) {
      await recoverPostgres({ root, saved, bin, lock, log, signal });
      if (getServer({ root, saved, bin })) throw new Error(conflict);
    }

    signal?.throwIfAborted();
    const options = `-h 127.0.0.1 -p ${candidate.postgresPort} ${isWindows ? "" : "-k ''"} -c jit=off`;
    managed = candidate;
    await control("start", "-l", "logs/postgres.log", "-o", options);

    owner = getServer({ root, saved: managed, bin });
    if (!owner) throw new Error(conflict);
  }

  async function stop() {
    if (!managed) return;

    try {
      const active = getServer({ root, saved: managed, bin });
      if (owner && active !== owner) throw new Error(conflict);

      if (active) await control("stop", "-m", "fast");
    } catch {
      throw new Error("PostgreSQL shutdown uncertain. " + conflict);
    }
  }

  return { port: managed?.postgresPort, start, stop };
}

export async function withPostgres(profile, operation, options = {}) {
  const postgres = inspectPostgres(profile, options);

  try {
    const settings = await profile.prepareSettings(postgres.port);
    await postgres.start(settings);
    options.signal?.throwIfAborted();
    profile.publish(settings);

    return await operation({ ...profile, candidate: settings });
  } finally {
    await postgres.stop();
  }
}
