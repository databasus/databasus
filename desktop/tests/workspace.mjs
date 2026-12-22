import assert from "node:assert/strict";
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
  await field.evaluate((input, key) => {
    const clipboardData = new DataTransfer();
    clipboardData.setData("text/plain", new TextDecoder().decode(key));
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

export async function signIn(page, identity) {
  const button = (name) => page.getByRole("button", { name, exact: true });

  await page.getByPlaceholder("your@email.com").fill(account.email, { timeout: 120000 });
  await page.getByPlaceholder("********", { exact: true }).fill(account.password);
  await button("Sign in").click();

  await page.getByText("Original workspace", { exact: true }).first().waitFor();
  await checkIdentity(page, identity);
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

export function seedOrders({ root, candidate, sql }) {
  assert.match(sql(root, "SHOW server_version", "postgres"), /^17\./);

  sql(root, "CREATE DATABASE orders", "postgres");
  sql(root, "CREATE DATABASE restored", "postgres");
  sql(root, "CREATE TABLE notes AS VALUES (1, 'draft'), (2, 'paid')", "orders");

  const { postgresPort: port, postgresPassword: password } = candidate;
  return { ...postgres, host: "127.0.0.1", port, password };
}
