import assert from "node:assert/strict";
import { execFileSync, fork } from "node:child_process";
import { once } from "node:events";
import fs from "node:fs";
import { request } from "node:http";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { withBackend } from "../src/backend.js";
import { resources, sql, saved, profileRoot, withPostgres } from "./backend-cluster.js";
import { listen } from "./listener.js";
import { executable, isWindows } from "../src/tools.js";
import { withProfile } from "../src/profile.js";

const temporaryDirectory = () => fs.mkdtempDisposableSync(join(tmpdir(), "desktop backend "));
const options = { resources };
const backend = executable(join(resources, "databasus"));

test("cancels a stalled database connection at the startup deadline", async () => {
  using home = temporaryDirectory();
  await using stalled = createServer();
  stalled.listen(0, "127.0.0.1");
  await once(stalled, "listening");

  await withProfile(async (session) => {
    const candidate = await session.prepareSettings(stalled.address().port);
    session.publish(candidate);

    const startup = { ...options, startupTimeout: 30000 };
    const deadline = AbortSignal.timeout(startup.startupTimeout + 5000);
    const start = withBackend({ ...session, candidate }, assert.fail, startup);
    const timeout = assert.rejects(start, { name: "AbortError" });

    const [socket] = await once(stalled, "connection", { signal: deadline });
    socket.resume();

    try {
      await once(socket, "close", { signal: deadline });
    } finally {
      socket.destroy();
      await timeout;
      deadline.throwIfAborted();
    }
  }, profileRoot(home.path));
  await withProfile(() => {}, profileRoot(home.path));
});

for (const hasCrashed of [false, true]) {
  const scenario = hasCrashed ? "launcher death" : "orderly shutdown";

  test("drains an accepted signup after " + scenario, async (context) => {
    using home = temporaryDirectory();
    const root = profileRoot(home.path);
    const cluster = { root, resources };

    if (hasCrashed) {
      await withPostgres(() => sql(root, "CREATE DATABASE databasus_other", "postgres"), cluster);
    }

    const launcher = fork("tests/backend-launcher.js", [root]);
    const exit = once(launcher, "exit");
    const message = (signal) => Promise.race([once(launcher, "message", { signal }), exit]);

    let signup, ready;
    try {
      [ready] = await message();
      assert.equal(ready.address, "127.0.0.1:" + saved(root).backendPort);

      const url = "http://" + ready.address + "/api/v1/users";
      const email = "owner@example.com";
      const body = JSON.stringify({ name: "Desktop", email, password: "desktop-password-123" });
      const headers = { "Content-Type": "application/json", Expect: "100-continue" };
      signup = request(url, { method: "POST", headers });
      const response = once(signup, "response").catch((error) => [error]);
      await once(signup, "continue");

      const deadline = AbortSignal.timeout(16000);
      deadline.onabort = () => signup.destroy(deadline.reason);
      const stopped = hasCrashed ? exit : message(deadline).catch((error) => [error]);

      if (hasCrashed) {
        launcher.kill("SIGKILL");
        await stopped;
      } else launcher.send("shutdown");

      const isRefused = (error) => error.cause?.code === "ECONNREFUSED";
      await context.waitFor(() => assert.rejects(fetch(url), isRefused));
      const pending = join(root, "desktop.json.tmp");
      fs.writeFileSync(pending, "pending", { mode: 0o600 });
      await assert.rejects(withProfile(assert.fail, root), /still in use/);
      assert.equal(fs.readFileSync(pending, "utf8"), "pending");
      assert.equal(sql(root, "select 1"), "1");

      signup.end(body);
      const [reply] = await response;
      if (reply instanceof Error) throw reply;
      reply.resume();
      assert.equal(reply.statusCode, 201);

      const checkExit = () => assert.throws(() => process.kill(ready.pid, 0), { code: "ESRCH" });
      const checkAccount = () => {
        const args = ["--desktop-profile", root, "--list-admins"];
        assert.ok(execFileSync(backend, args, { env: {}, timeout: 5000 }).includes(email));
      };

      if (hasCrashed) await context.waitFor(checkExit, { timeout: 16000 });
      else assert.equal((await stopped)[0], "stopped");
      checkExit();
      deadline.throwIfAborted();

      if (!hasCrashed) {
        checkAccount();

        launcher.send("finish");
        assert.deepEqual(await exit, [0, null]);
        assert.ok(!fs.existsSync(join(root, "postgres/postmaster.pid")));
      }

      async function reopen(session) {
        checkAccount();

        if (hasCrashed || isWindows) return;

        fs.chmodSync(join(root, "databasus-data/databasus.log"), 0o400);
        const accepted = [];
        const port = session.candidate.backendPort;
        await using _listener = await listen(port, accepted);
        const failure = new Error("Desktop backend failed at bind 127.0.0.1:" + port);

        await assert.rejects(withBackend(session, assert.fail, options), failure);
        assert.deepEqual(accepted, []);
      }

      if (hasCrashed) await context.waitFor(() => withProfile(() => {}, root), { timeout: 16000 });
      await withPostgres(reopen, cluster);
    } finally {
      signup?.destroy();
      launcher.kill("SIGKILL");
      await exit;

      const running =
        !isWindows && fs.statSync("/proc/" + ready?.pid + "/exe", { throwIfNoEntry: false });
      if (running?.ino === fs.statSync(backend).ino) process.kill(ready.pid, "SIGKILL");

      if (fs.existsSync(join(root, "postgres/postmaster.pid"))) {
        await context.waitFor(() => withProfile(() => {}, root), { timeout: 16000 });
        await withPostgres(() => {}, cluster);
      }
    }
  });
}
