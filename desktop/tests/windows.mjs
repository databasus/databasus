import assert from "node:assert/strict";
import { mkdtempDisposableSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { profileRoot, resources, sql, withPostgres } from "./backend-cluster.js";
import * as workspace from "./workspace.mjs";

const catalog = join(process.env.LOCALAPPDATA, "catalog.json");
const identity = { version: "0.0.2", method: "windows" };
const rows = "SELECT * FROM notes ORDER BY 1";

async function backup({ page, context, connection, root }) {
  const { request, createLocalStorage } = workspace.getApi(page);
  const workspaceId = await workspace.finishSetup(request);
  const { id: storageId } = await createLocalStorage(workspaceId);
  await page.reload();

  await workspace.checkIdentity(page, identity);

  const orders = await workspace.createOrders(request, { workspaceId, connection });
  const source = sql(root, rows, "orders");
  assert.ok(source);

  const { id: backupId } = await workspace.scheduleBackup({ request, context, storageId, orders });

  const { id: archiveId } = await workspace.startArchive(request);
  await context.waitFor(async () => {
    assert.equal((await request("instance-backups/" + archiveId)).status, "COMPLETED");
  }, workspace.polling);

  writeFileSync(catalog, JSON.stringify({ storageId, workspaceId, backupId, archiveId, source }));
}

async function recover({ page, context, connection, root }) {
  const { storageId, workspaceId, backupId, archiveId, source } = JSON.parse(readFileSync(catalog));
  await page.getByText("Original workspace", { exact: true }).first().waitFor();
  const { request, downloadArchive, exportKey } = workspace.getApi(page);
  const archive = await downloadArchive(await request("instance-backups/" + archiveId), storageId);
  const key = await exportKey();

  const path = "workspaces/" + workspaceId;
  await request(path, { name: "Renamed workspace" }, "PUT");

  assert.equal((await request(path)).name, "Renamed workspace");

  await page.goto("http://127.0.0.1/databasus-settings");
  await page.getByRole("button", { name: "Recover from backup", exact: true }).click();
  await workspace.importArchive(page, { archive, key });
  await workspace.signIn(page, identity);

  assert.equal((await request("logical-backups/" + backupId)).id, backupId);

  await workspace.restoreOrders({ request, context, connection, backupId, database: "restored" });

  assert.equal(sql(root, rows, "restored"), source);
}

export async function exerciseWindows({ page, context, stage }) {
  using cluster = mkdtempDisposableSync(join(process.env.LOCALAPPDATA, "orders"));
  const root = profileRoot(cluster.path);

  async function exercise({ candidate }) {
    const connection = workspace.seedOrders({ root, candidate, sql });
    await { backup, recover }[stage]({ page, context, connection, root });
  }

  await withPostgres(exercise, { root, resources });
}
