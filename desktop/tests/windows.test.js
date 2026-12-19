import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { join } from "node:path";
import test from "node:test";
import { isWindows } from "../src/tools.js";
import { withProfile } from "../src/profile.js";
import { resources, sql, withPostgres } from "./backend-cluster.js";
import { observeResets } from "./resets.js";

const temporaryHome = () => fs.mkdtempDisposableSync(join(process.env.LOCALAPPDATA, "Desktop é "));
const windows = { skip: !isWindows };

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
  "refuses conflicting ownership and missing WAL on Windows without resetting",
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

    let segment;
    await open(() => {
      assert.equal(fs.readFileSync(pid, "latin1"), record);
      sql(root, "checkpoint", "postgres");
      segment = sql(root, "select pg_walfile_name(pg_current_wal_insert_lsn())", "postgres");
    });
    fs.unlinkSync(join(cluster, "pg_wal", segment));
    await assert.rejects(open(assert.fail), /PostgreSQL control failed/);
    assert.ok(saved.equals(fs.readFileSync(settings)));
    assert.equal(resets(), 0);
  },
);
