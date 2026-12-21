import assert from "node:assert/strict";
import { once } from "node:events";
import * as fs from "node:fs";
import { connect } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { listen } from "./listener.js";
import { withProfile } from "../src/profile.js";

test("protects the Linux profile through creation, port conflicts and failed restarts", async (context) => {
  if (process.platform !== "linux") return context.skip("requires Linux profile permissions");
  using home = fs.mkdtempDisposableSync(join(tmpdir(), "databasus-"));
  context.mock.property(process, "env", { ...process.env, XDG_DATA_HOME: home.path });
  const root = join(home.path, "databasus");
  const file = join(root, "desktop.json");
  const env = join(root, ".env");
  const optOut = "IS_DISABLE_ANONYMOUS_TELEMETRY=true";
  const read = () => fs.readFileSync(file, "utf8");
  const mode = (path) => fs.statSync(path).mode & 0o777;

  const target = fs.mkdtempSync(join(home.path, "target-"));
  for (const directory of [root, join(root, "browser")]) {
    fs.symlinkSync(target, directory);

    await assert.rejects(withProfile(assert.fail), /Unsafe/);
    assert.deepEqual(fs.readdirSync(target), []);
    assert.equal(mode(target), 0o700);

    fs.unlinkSync(directory);
    if (directory === root) fs.mkdirSync(root, { mode: 0o700 });
  }

  fs.writeFileSync(env, optOut);
  for (const permissions of [0o644, 0]) {
    fs.chmodSync(env, permissions);

    await withProfile(async ({ prepareSettings, publish }) => publish(await prepareSettings()));

    assert.equal(mode(env), permissions);
  }

  fs.chmodSync(env, 0o600);
  assert.equal(fs.readFileSync(env, "utf8"), optOut);
  for (const directory of [root, join(root, "logs"), join(root, "browser")]) {
    assert.equal(mode(directory), 0o700);
  }

  function parsePublishedSettings(text) {
    const settings = JSON.parse(text);
    const { backendPort, postgresPort } = settings;
    assert.notEqual(backendPort, postgresPort);

    for (const port of [backendPort, postgresPort]) {
      assert.ok(Number.isInteger(port) && port >= 47300 && port <= 47499);
    }

    return settings;
  }

  assert.equal(mode(file), 0o600);
  const valid = read();
  const { backendPort, postgresPort, postgresPassword } = parsePublishedSettings(valid);
  assert.ok(typeof postgresPassword === "string" && postgresPassword.length > 0);

  for (const port of [backendPort, postgresPort]) {
    const accepted = [];
    const listener = await listen(port, accepted);
    context.after(async () => {
      await using occupant = listener;
      const control = connect(occupant.address().port, "127.0.0.1");
      await once(control, "connect");
      const controlPort = control.localPort;
      await once(control, "end");

      assert.deepEqual(accepted, [controlPort]);
    });

    const settingsInode = fs.statSync(file).ino;
    await withProfile(async ({ prepareSettings, publish }) => {
      const candidate = await prepareSettings();
      assert.ok(read() === valid);
      assert.notEqual(candidate.backendPort, candidate.postgresPort);

      publish(candidate);
    });

    assert.notEqual(fs.statSync(file).ino, settingsInode);
    const saved = parsePublishedSettings(read());
    assert.ok(saved.postgresPassword === postgresPassword);
    assert.equal(saved.postgresPort === postgresPort, port === backendPort);

    for (const replacement of [saved.backendPort, saved.postgresPort]) {
      await using probe = await listen(replacement);
      assert.equal(probe.address().port, replacement);
    }

    fs.writeFileSync(file, valid);
  }

  await withProfile(async ({ prepareSettings, publish }) => {
    const candidate = await prepareSettings();
    fs.writeFileSync(file, "{");
    assert.throws(() => publish(candidate), /desktop.json/);
    assert.ok(read() === "{");
  });

  fs.writeFileSync(file, valid);
  const temporary = file + ".tmp";
  await withProfile(async () => {
    fs.writeFileSync(temporary, "pending", { mode: 0o600 });
    await assert.rejects(withProfile(assert.fail), /still in use/);
    assert.ok(fs.existsSync(temporary));
  });

  const duplicate = '{"backendPort":1,' + valid.slice(1);
  for (const damaged of [duplicate, valid.replace("backendPort", "BackendPort")]) {
    fs.writeFileSync(file, damaged);

    await assert.rejects(
      withProfile(assert.fail),
      (error) =>
        error.message.includes("desktop.json") && !error.message.includes(postgresPassword),
    );
    assert.ok(read() === damaged);
    assert.ok(!fs.existsSync(temporary));
  }

  fs.chmodSync(file, 0o644);
  await assert.rejects(withProfile(assert.fail), /Unsafe/);
  assert.equal(mode(file), 0o644);

  fs.unlinkSync(file);
  fs.symlinkSync(env, file);
  await assert.rejects(withProfile(assert.fail), /Unsafe/);
  assert.equal(read(), optOut);
  assert.equal(mode(file), 0o600);
});
