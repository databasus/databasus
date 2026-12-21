import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { getTools, isWindows } from "../src/tools.js";
import { withProfile } from "../src/profile.js";
import { resources, saved as loadSettings, sql, withPostgres } from "./backend-cluster.js";
import { observeResets } from "./resets.js";

const temporaryHome = () => fs.mkdtempDisposableSync(join(process.env.LOCALAPPDATA, "Desktop é "));
const windows = { skip: !isWindows && "requires Windows profile and process checks" };

test("rejects unsafe Windows roots, permissions and junctions", windows, async (context) => {
  const home = temporaryHome();
  context.after(() => home.remove());
  const env = { ...process.env };
  context.mock.property(process, "env", env);
  for (const location of [undefined, "", "local", "\\local", "C:local", "\\\\server\\share"]) {
    env.LOCALAPPDATA = location;
    await assert.rejects(withProfile(assert.fail), /location/);
  }

  env.LOCALAPPDATA = home.path;
  const root = join(home.path, "Databasus");
  const browser = join(root, "browser");
  const settings = join(root, "desktop.json");
  const acl = (path) => execFileSync("icacls.exe", [path]);
  fs.mkdirSync(root);
  const permissions = acl(root);
  await assert.rejects(withProfile(assert.fail), /access/);
  assert.deepEqual(acl(root), permissions);
  assert.deepEqual(fs.readdirSync(root), []);
  fs.rmdirSync(root);

  await withProfile(async (profile) => profile.publish(await profile.prepareSettings()));
  const contents = fs.readFileSync(settings);
  const target = join(home.path, "target");
  fs.mkdirSync(target);
  const original = acl(target);
  fs.rmdirSync(browser);
  fs.symlinkSync(target, browser, "junction");
  await assert.rejects(withProfile(assert.fail), /access/);
  assert.deepEqual(acl(target), original);
  assert.deepEqual(fs.readdirSync(target), []);
  assert.ok(fs.lstatSync(browser).isSymbolicLink());
  fs.unlinkSync(browser);

  execFileSync("icacls.exe", [settings, "/grant", "*S-1-1-0:R"]);
  const shared = acl(settings);
  await assert.rejects(withProfile(assert.fail), /access/);
  assert.deepEqual(acl(settings), shared);
  assert.ok(contents.equals(fs.readFileSync(settings)));
});

test(
  "rejects conflicting owners and resets WAL only after ordinary Windows recovery fails",
  windows,
  async (context) => {
    const home = temporaryHome();
    context.after(() => home.remove());
    const root = join(home.path, "Databasus");
    const cluster = join(root, "postgres");
    const pid = join(cluster, "postmaster.pid");
    const settings = join(root, "desktop.json");
    const open = (operation) => withPostgres(operation, { root, resources });
    const resets = observeResets(context);
    await open(() => sql(root, "create table commits as select 1 as id", "postgres"));

    let record;
    await assert.rejects(
      open(() => {
        assert.equal(sql(root, "select id from commits", "postgres"), "1");
        record = fs.readFileSync(pid, "latin1");
        fs.writeFileSync(pid, record.replace(/^\d+/, String(process.pid)), "latin1");
      }),
      /shutdown uncertain/,
    );
    const saved = fs.readFileSync(settings);
    try {
      for (const missing of [false, true]) {
        if (missing) fs.unlinkSync(pid);
        await assert.rejects(open(assert.fail), /owner unknown/);
        assert.ok(saved.equals(fs.readFileSync(settings)));
        process.kill(Number(record.split("\n")[0]), 0);
      }
    } finally {
      fs.writeFileSync(pid, record, "latin1");
    }

    const password = loadSettings(root).postgresPassword;
    function verifyRows() {
      assert.equal(sql(root, "select id from commits order by id", "postgres", password), "1\r\n2");
    }

    let isStopped = false;
    await assert.rejects(
      open(() => {
        assert.equal(fs.readFileSync(pid, "latin1"), record);
        sql(root, "insert into commits values (2)", "postgres");

        execFileSync(join(getTools(resources), "bin/pg_ctl.exe"), [
          "stop",
          "-D",
          cluster,
          "-m",
          "immediate",
          "-w",
        ]);
        isStopped = true;
      }),
      /shutdown uncertain/,
    );
    assert.ok(isStopped);

    let segment;
    await open(() => {
      verifyRows();
      sql(root, "checkpoint", "postgres");
      segment = sql(root, "select pg_walfile_name(pg_current_wal_insert_lsn())", "postgres");
    });
    assert.equal(resets(), 0);

    const wal = join(cluster, "pg_wal", segment);
    fs.truncateSync(wal);

    await assert.rejects(open(assert.fail), /recovery interrupted/);
    assert.equal(resets(), 0);

    fs.unlinkSync(wal);
    await open(verifyRows);

    assert.equal(resets(), 1);
    assert.match(fs.readFileSync(join(root, "logs/postgres.log"), "utf8"), /data loss/i);

    await open(verifyRows);
    assert.equal(resets(), 1);
  },
);
