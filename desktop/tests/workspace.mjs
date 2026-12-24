import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";

export const polling = { interval: 500, timeout: 120000 };
export const postgres = {
  type: "POSTGRES_LOGICAL",
  username: "postgres",
  sslMode: "disable",
  sshTunnel: { isEnabled: false },
  cpuCount: 1,
};
export const account = {
  name: "Desktop",
  email: "owner@example.com",
  password: "desktop-password-123",
};

export function getApi(page) {
  async function callApi({ path, body, method, token }) {
    const url = "/api/v1/" + path + (token ? "?token=" + encodeURIComponent(token) : "");
    const response = await fetch(url, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

    if (path === "instance-backups" && method === "POST" && response.status === 409) {
      if ((await response.json()).code === "already_running") return null;
    }

    if (!response.ok) throw new Error(path + " returned " + response.status);

    return token ? response.bytes() : response.json();
  }

  const request = (path, body, method = body ? "POST" : "GET") =>
    page.evaluate(callApi, { path, body, method });
  const download = (path, { token }) => page.evaluate(callApi, { path, token });

  function createLocalStorage(workspaceId) {
    return request("storages", { workspaceId, name: "Archive", settings: { type: "LOCAL" } });
  }

  async function exportKey() {
    return download("master-key-downloads", await request("master-key-exports", {}));
  }

  async function downloadArchive({ id, copies }, storageId) {
    const copyId = copies.find((copy) => copy.storageId === storageId).id;
    const token = await request("instance-backups/" + id + "/download-tokens", { copyId });

    return Buffer.from(await download("instance-backup-downloads", token));
  }

  return { request, createLocalStorage, exportKey, downloadArchive };
}

export async function startArchive(request) {
  const deadline = performance.now() + polling.timeout;

  while (performance.now() < deadline) {
    const backup = await request("instance-backups", undefined, "POST");
    if (backup !== null) return backup;

    while (performance.now() < deadline) {
      await delay(polling.interval);
      const [latest] = (await request("instance-backups?limit=1")).items;
      if (latest?.status !== "IN_PROGRESS") break;
    }
  }

  throw new Error("Timed out waiting to start the installation archive");
}

export async function importArchive(page, { archive, key }) {
  const button = (name) => page.getByRole("button", { name, exact: true });
  const dialog = page.getByRole("dialog");

  await dialog.locator('input[type="file"]').setInputFiles({
    name: "desktop.dbbackup",
    mimeType: "application/octet-stream",
    buffer: Buffer.from(archive),
  });

  const field = dialog.getByLabel("Master key of the source installation", { exact: true });
  await field.evaluate((input, keyBytes) => {
    const clipboardData = new DataTransfer();
    clipboardData.setData("text/plain", new TextDecoder().decode(keyBytes));
    const paste = new ClipboardEvent("paste", {
      clipboardData,
      bubbles: true,
      cancelable: true,
    });
    input.dispatchEvent(paste);
  }, key);

  await button("Upload and check").click();
  await dialog.getByRole("checkbox").check({ timeout: 120000 });
  await button("Replace this installation").click();
}

export async function signIn(page, identity, password = account.password) {
  const button = (name) => page.getByRole("button", { name, exact: true });

  await page.getByPlaceholder("your@email.com").fill(account.email, { timeout: 120000 });
  await page.getByPlaceholder("********", { exact: true }).fill(password);
  await button("Sign in").click();

  await page.getByText("Original workspace", { exact: true }).first().waitFor();
  await checkIdentity(page, identity);
}

export async function expectSignInRejected(page, password) {
  await page.getByPlaceholder("your@email.com").fill(account.email, { timeout: 120000 });
  await page.getByPlaceholder("********", { exact: true }).fill(password);

  const [response] = await Promise.all([
    page.waitForResponse(
      (res) => res.request().method() === "POST" && res.url().endsWith("/api/v1/sessions"),
    ),
    page.getByRole("button", { name: "Sign in", exact: true }).click(),
  ]);

  assert.equal(response.status(), 401);
  await page.getByRole("button", { name: "Sign in", exact: true }).waitFor();
}

export async function checkIdentity(page, { version, method }) {
  const { request } = getApi(page);

  assert.equal((await request("system/version")).version, version);

  for (const text of ["v" + version, "desktop-" + process.arch + "-" + method]) {
    await page.getByText(text, { exact: true }).first().waitFor();
  }
}

export async function finishSetup(request) {
  const { pendingOnboardingSteps } = await request("instance-backup-statuses");
  for (const step of pendingOnboardingSteps) {
    await request("onboarding-steps/" + step, { isCompleted: true }, "PUT");
  }

  const { id: workspaceId } = await request("workspaces", { name: "Original workspace" });

  return workspaceId;
}

export async function createOrders(request, { workspaceId, connection }) {
  const { id } = await request("databases", {
    workspaceId,
    name: "Orders",
    notifierIds: [],
    settings: {
      ...connection,
      database: "orders",
      includeSchemas: [],
      excludeTables: [],
      excludeTableData: [],
      isSkipUserMappings: false,
    },
  });

  const path = "backup-configs/" + id;
  const config = await request(path);

  assert.equal(config.isBackupsEnabled, false);

  return { id, path, config };
}

export async function scheduleBackup({ request, context, storageId, orders }) {
  const { id, path, config } = orders;

  await request(
    path,
    {
      isBackupsEnabled: true,
      encryption: "ENCRYPTED",
      storages: [{ storageId }],
      settings: config.settings,
    },
    "PUT",
  );

  const backup = await context.waitFor(async () => {
    const [latest] = (await request("logical-backups?databaseId=" + id)).items;

    assert.equal(latest?.status, "COMPLETED");

    return latest;
  }, polling);

  assert.equal(backup.encryption, "ENCRYPTED");

  return backup;
}

export async function restoreOrders({ request, context, connection, backupId, database }) {
  const restore = await request("restores", {
    backupId,
    target: {
      ...connection,
      database,
      isExcludeExtensions: false,
      isRestoreOwnership: false,
      isRestorePrivileges: false,
    },
  });

  await context.waitFor(async () => {
    assert.equal((await request("restores/" + restore.id)).status, "COMPLETED");
  }, polling);
}

async function waitForSuccessfulOutcome(scope, operation) {
  const successful = scope.getByText("Successful", { exact: true }).filter({ visible: true });
  const failed = scope.getByText("Failed", { exact: true }).filter({ visible: true });

  await successful.or(failed).first().waitFor({ timeout: polling.timeout });

  assert.equal(await failed.count(), 0, `${operation} failed in UI`);
}

async function readDownloadBytes(desktop, trigger) {
  const dir = mkdtempSync(join(tmpdir(), "databasus-download-"));
  const targetPath = join(dir, "download.bin");

  try {
    const downloaded = desktop.evaluate(
      ({ session }, savePath) =>
        new Promise((resolve, reject) => {
          session.defaultSession.once("will-download", (_event, item) => {
            item.setSavePath(savePath);
            item.once("done", (_doneEvent, state) => {
              if (state === "completed") resolve();
              else reject(new Error("Electron download ended with " + state));
            });
          });
        }),
      targetPath,
    );

    await trigger();
    await downloaded;

    return readFileSync(targetPath);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

export async function verifyCatalogInUi(page) {
  const selectedWorkspace = page.getByRole("combobox", { name: "Selected workspace" });
  await selectedWorkspace.waitFor();
  assert.match(await selectedWorkspace.innerText(), /Original workspace/);

  await page.getByRole("link", { name: "Storages", exact: true }).click();
  await page.getByRole("button", { name: "MinIO", exact: true }).waitFor();

  await page.getByRole("link", { name: "Databases", exact: true }).click();
  await page.getByText("Orders", { exact: true }).first().waitFor();
  await waitForSuccessfulOutcome(page, "scheduled backup");
}

export async function restoreOrdersInUi(page, { connection, database }) {
  await page.getByRole("link", { name: "Databases", exact: true }).click();
  await waitForSuccessfulOutcome(page, "scheduled backup");

  await page
    .getByRole("button", { name: "Restore from backup" })
    .filter({ visible: true })
    .first()
    .click();

  const dialog = page.getByRole("dialog", { name: "Restore from backup" });
  await dialog.getByRole("button", { name: "Select database to restore to" }).click();
  await dialog.getByLabel("Host", { exact: true }).fill(String(connection.host));
  await dialog.getByLabel("Port", { exact: true }).fill(String(connection.port));
  await dialog.getByLabel("Username", { exact: true }).fill(connection.username);
  await dialog.getByLabel("Password", { exact: true }).fill(connection.password);
  await dialog.getByLabel("DB name", { exact: true }).fill(database);
  await dialog.getByRole("button", { name: "Restore to this DB" }).click();

  await waitForSuccessfulOutcome(dialog, "database restore");
  await dialog.getByRole("button", { name: "Close", exact: true }).last().click();
  await dialog.waitFor({ state: "hidden" });
}

export async function createLocalStorageInUi(page, name = "Archive") {
  await page.getByRole("link", { name: "Storages", exact: true }).click();
  await page.getByRole("button", { name: "Add storage", exact: true }).click();

  const dialog = page.getByRole("dialog", { name: "Add storage", exact: true });
  await dialog.getByRole("textbox", { name: "Name", exact: true }).fill(name);
  await dialog.getByRole("button", { name: "Test connection", exact: true }).click();
  await dialog.getByRole("button", { name: "Save", exact: true }).click();

  await dialog.waitFor({ state: "hidden" });
  await page.getByRole("button", { name, exact: true }).waitFor();
}

export async function createAndDownloadArchiveInUi(desktop, page, { context, version }) {
  const { request } = getApi(page);

  await page.goto("http://127.0.0.1/databasus-settings");

  const startButton = page.getByRole("button", { name: "Back up now", exact: true });
  await context.waitFor(async () => {
    assert.ok(await startButton.isVisible());
    assert.ok(await startButton.isEnabled());
  }, polling);

  const [created] = await Promise.all([
    page.waitForResponse(
      (res) =>
        res.request().method() === "POST" &&
        res.url().endsWith("/api/v1/instance-backups") &&
        res.ok(),
    ),
    startButton.click(),
  ]);
  const { id } = await created.json();

  await context.waitFor(async () => {
    const backup = await request("instance-backups/" + id);
    assert.partialDeepStrictEqual(backup, { id, status: "COMPLETED", sourceRelease: version });
  }, polling);

  await page.reload();
  const downloadButton = page.getByRole("button", { name: /^Download the backup of / }).first();
  await downloadButton.waitFor({ timeout: polling.timeout });

  const archive = await readDownloadBytes(desktop, () => downloadButton.click());
  return { id, archive };
}

export async function downloadLatestArchiveInUi(desktop, page) {
  await page.goto("http://127.0.0.1/databasus-settings");

  const downloadButton = page.getByRole("button", { name: /^Download the backup of / }).first();
  await downloadButton.waitFor({ timeout: polling.timeout });

  return readDownloadBytes(desktop, () => downloadButton.click());
}

export async function exportMasterKeyInUi(desktop, page) {
  await page.goto("http://127.0.0.1/databasus-settings");
  await page.getByRole("button", { name: "Download master key", exact: true }).click();

  const dialog = page.getByRole("dialog");
  const downloadButton = dialog.getByRole("button", { name: "Download", exact: true });
  await downloadButton.waitFor({ timeout: polling.timeout });

  const key = await readDownloadBytes(desktop, () => downloadButton.click());
  await dialog.getByRole("button", { name: "Close", exact: true }).last().click();
  await dialog.waitFor({ state: "hidden" });

  return key;
}

export function seedOrders({ root, candidate, sql }) {
  assert.match(sql(root, "SHOW server_version", "postgres"), /^17\./);

  sql(root, "CREATE DATABASE orders", "postgres");
  sql(root, "CREATE DATABASE restored", "postgres");
  sql(root, "CREATE TABLE notes AS VALUES (1, 'draft'), (2, 'paid')", "orders");

  const { postgresPort: port, postgresPassword: password } = candidate;
  return { ...postgres, host: "127.0.0.1", port, password };
}
