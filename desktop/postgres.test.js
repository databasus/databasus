import assert from "node:assert/strict";
import { execFileSync, spawn, spawnSync } from "node:child_process";
import fs from "node:fs";
import { tmpdir, userInfo } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { setImmediate } from "node:timers/promises";
import { observePassword } from "./password-observer.js";
import { listen } from "./listener.js";
import { withPostgres } from "./postgres.js";

const resources = resolve("../temp/desktop-tools/x64/bundle");
const tools = join(resources, "assets/tools/x64/postgresql/postgresql-17");
const binary = "assets/tools/x64/postgresql/postgresql-17/lib/postgresql/17/bin/postgres";
const read = (file) => fs.readFileSync(file, "utf8");
const profile = () => fs.mkdtempDisposableSync(join(tmpdir(), "Desktop α "));

function checkClusterExit(cluster, shouldKill = false) {
  const executable = join(resources, binary);
  let isRunning = false;
  for (const path of fs.globSync("/proc/[0-9]*")) {
    try {
      if (fs.readlinkSync(path + "/cwd") !== cluster) continue;
      if (fs.readlinkSync(path + "/exe") !== executable) continue;

      isRunning = true;
      if (shouldKill) {
        process.kill(Number(path.slice(6)), "SIGCONT");
        process.kill(Number(path.slice(6)), "SIGKILL");
      }
    } catch (error) {
      if (!["ENOENT", "EACCES", "ESRCH"].includes(error.code)) throw error;
    }
  }

  return !isRunning;
}

test("preserves one authenticated cluster across conflicts, crashes and port changes", async (context) => {
  assert.notEqual(userInfo().username, "postgres");
  const home = profile();
  const root = home.path;
  const cluster = join(root, "postgres");
  const pidFile = join(cluster, "postmaster.pid");
  const settings = join(root, "desktop.json");
  const log = join(root, "logs/postgres.log");
  const open = (operation) => withPostgres(operation, { root, resources });
  const saved = () => JSON.parse(read(settings));
  const pid = () => Number(read(pidFile).split("\n")[0]);
  const stopped = () => checkClusterExit(cluster);

  context.after(async () => {
    await context.waitFor(() => checkClusterExit(cluster, true));
    home.remove();
  });

  function sql(query, password = saved().postgresPassword) {
    const port = String(saved().postgresPort);
    const args = ["-XAtw", "-h127.0.0.1", "-p" + port, "-Upostgres", "-c", query];

    const env = { PGPASSWORD: password };
    const options = { env, encoding: "utf8", stdio: "pipe", timeout: 5000 };
    return execFileSync(join(tools, "bin/psql"), args, options).trim();
  }

  const unrelated = spawn("sleep", ["120"]);
  context.after(() => unrelated.kill());
  const args = ["conflicting-pid.js", root, resources, String(unrelated.pid)];
  const child = spawnSync(process.execPath, args, { timeout: 30000, encoding: "utf8" });

  async function refuse(bundle = resources) {
    const before = read(settings);
    const target = fs.existsSync(cluster) ? pidFile : cluster;
    const changes = [];
    const watcher = fs.watch(dirname(target), (_, name) => {
      if (join(dirname(target), name) === target) changes.push(name);
    });
    context.after(() => watcher.close());

    await assert.rejects(withPostgres(assert.fail, { root, resources: bundle }), /retry/i);
    await setImmediate();
    watcher.close();

    assert.ok(read(settings) === before);
    assert.deepEqual(changes, []);
  }

  const original = saved();
  const accepted = [];
  assert.equal(child.status, 1, child.stderr);
  assert.match(child.stderr, /shutdown.*uncertain/i);
  assert.equal(pid(), unrelated.pid);

  await refuse();

  assert.equal(unrelated.signalCode, null);
  process.kill(unrelated.pid, 0);
  fs.renameSync(pidFile + ".real", pidFile);
  const server = pid();

  fs.cpSync(join(resources, binary), join(root, binary));
  await refuse(root);

  assert.equal(sql("show listen_addresses"), "127.0.0.1");
  assert.equal(sql("show unix_socket_directories"), "");
  assert.throws(() => sql("select 1", "wrong"), /password authentication failed/);

  sql("create table commits(id int); insert into commits values(1)");

  const other = JSON.stringify({
    ...original,
    postgresPort: original.backendPort,
    backendPort: original.postgresPort,
  });
  fs.writeFileSync(settings, other);
  await refuse();
  fs.writeFileSync(settings, JSON.stringify(original));
  verify("1");

  process.kill(server, "SIGSTOP");
  fs.renameSync(pidFile, pidFile + ".hidden");
  await refuse();
  fs.writeFileSync(settings, other);
  await refuse();
  {
    await using _listener = await listen(original.backendPort, accepted);
    await refuse();
  }

  fs.renameSync(pidFile + ".hidden", pidFile);
  fs.writeFileSync(settings, JSON.stringify(original));
  process.kill(server, "SIGCONT");
  await open(() => {
    assert.equal(pid(), server);
    assert.equal(saved().postgresPort, original.postgresPort);
    verify("1");
  });
  assert.ok(!fs.existsSync(pidFile));
  await context.waitFor(stopped);

  function verify(rows) {
    assert.equal(sql("show jit"), "off");
    assert.ok(saved().postgresPassword === original.postgresPassword);
    assert.equal(sql("select inet_server_port()"), String(saved().postgresPort));
    assert.equal(sql("select id from commits order by id"), rows);
  }

  const firstLog = read(log);
  const entry = fs.statSync(log);
  assert.equal(entry.mode & 0o777, 0o600);
  assert.ok(firstLog.length > 0);

  async function changePort(operation) {
    const port = saved().postgresPort;
    await using _listener = await listen(port, accepted);
    await open(() => {
      assert.notEqual(saved().postgresPort, port);
      operation();
    });
  }

  async function crash(reopen, prepare) {
    await reopen(() => {
      prepare?.();
      verify("1\n2");
      process.kill(pid(), "SIGKILL");
    }).catch((error) => assert.match(error.message, /shutdown uncertain/i));

    await context.waitFor(stopped);
  }

  await crash(changePort, () => {
    verify("1");
    assert.equal(fs.statSync(log).ino, entry.ino);
    assert.ok(read(log).startsWith(firstLog) && read(log).length > firstLog.length);

    sql("insert into commits values(2)");
  });
  await crash(open);
  fs.rmSync(pidFile, { force: true });
  await changePort(() => verify("1\n2"));
  assert.deepEqual(accepted, []);

  fs.renameSync(cluster, cluster + ".saved");
  await refuse();
  assert.ok(!fs.existsSync(cluster));
  fs.renameSync(cluster + ".saved", cluster);

  const resetCount = () => read(log).match(/Forcing WAL reset/g)?.length ?? 0;
  let segment;
  await open(() => {
    verify("1\n2");
    sql("checkpoint");
    segment = sql("select pg_walfile_name(pg_current_wal_insert_lsn())");
  });
  assert.equal(resetCount(), 0);

  fs.unlinkSync(join(cluster, "pg_wal", segment));
  await open(() => verify("1\n2"));

  assert.equal(resetCount(), 1);
  assert.match(read(log), /data loss/i);

  await open(() => verify("1\n2"));
  assert.equal(resetCount(), 1);
});

for (const scenario of ["directory", "file", "failure", "cancel"]) {
  test("protects the initdb password on " + scenario, async (context) => {
    using home = profile();
    const root = home.path;
    const controller = new AbortController();
    let password, descriptor;
    const open = fs.openSync;
    const unlink = fs.unlinkSync;
    const write = fs.writeSync;
    let bytes,
      starts = 0;
    const isUnsafe = ["directory", "file"].includes(scenario);

    context.mock.method(fs, "openSync", (path, ...args) => {
      const file = open(path, ...args);
      if (args[0] === "wx" && dirname(path) === root) {
        password = path;
        descriptor = file;
        if (scenario === "directory") fs.chmodSync(root, 0o755);
        if (scenario === "file") fs.fchmodSync(file, 0o644);
      }
      return file;
    });

    context.mock.property(fs, "writeSync", (fd, ...args) => {
      if (isUnsafe && fd === descriptor) assert.fail("Write to unsafe credential file");
      return write(fd, ...args);
    });
    context.mock.property(fs, "unlinkSync", (path) => {
      if (path === password) bytes = fs.statSync(path).size;
      return unlink(path);
    });

    function handoff(path) {
      starts++;
      assert.equal(path, password);
      if (scenario === "failure") fs.chmodSync(path, 0);
      if (scenario === "cancel") queueMicrotask(() => controller.abort());
    }
    observePassword(root, handoff, context.mock);

    const startup = withPostgres(assert.fail, { root, resources, signal: controller.signal });
    await assert.rejects(startup, isUnsafe ? /Unsafe/ : /initdb|abort/i);

    assert.equal(starts, isUnsafe ? 0 : 1);
    if (isUnsafe) assert.equal(bytes, 0);
    assert.ok(password && !fs.existsSync(password));
  });
}
