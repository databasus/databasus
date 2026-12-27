import { executable, isWindows } from "./tools.js";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { join } from "node:path";
import { createInterface } from "node:readline";

export async function withBackend(
  { root, lock, candidate },
  operation,
  { resources = process.resourcesPath, signal, startupTimeout = 120000 } = {},
) {
  signal?.throwIfAborted();

  const address = "127.0.0.1:" + candidate.backendPort;
  const child = spawn(executable(join(resources, "databasus")), ["--desktop-profile", root], {
    cwd: root,
    detached: isWindows,
    windowsHide: true,
    env: { ...process.env, DATABASUS_INSTALLATION: "", DATABASUS_DESKTOP_LAUNCH: "1" },
    stdio: ["pipe", "inherit", "pipe", lock],
  });

  const status = createInterface({ input: child.stderr });
  status.on("line", (line) => {
    if (line.startsWith("desktop: ")) status.emit("report", line.slice(9));
  });

  const exited = new Promise((resolve) => child.once("close", resolve));
  const failed = exited.then(() => {
    throw new Error("Desktop backend exited unexpectedly");
  });

  const deadline = AbortSignal.timeout(startupTimeout);
  const startup = signal ? AbortSignal.any([signal, deadline]) : deadline;
  child.on("error", () => status.close());
  child.stdin.on("error", () => status.close());

  try {
    const report = once(status, "report", { signal: startup });
    child.stdin.write("D");
    const [message] = await Promise.race([report, failed]);

    if (message !== "ready " + address) {
      const isKnown = /^(profile|application|clients[ A-Za-z0-9._-]*)$/.test(message);
      const stage = isKnown || message === "bind " + address ? message : "startup";
      throw new Error("Desktop backend failed at " + stage);
    }

    await Promise.race([operation({ address, pid: child.pid }), failed]);
  } finally {
    child.stdin.end();
    const timer = setTimeout(() => child.kill("SIGKILL"), 16000);
    await exited;
    clearTimeout(timer);
  }

  if (child.exitCode !== 0) throw new Error("Desktop backend shutdown failed");
}
