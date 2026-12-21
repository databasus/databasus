import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempDisposableSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { _electron } from "../../frontend/node_modules/@playwright/test/index.mjs";
import { installation, profileRoot, resources, sql, withPostgres } from "./backend-cluster.js";
import { executable, isWindows } from "../src/tools.js";
import { listen } from "./listener.js";

function createHome() {
  return mkdtempDisposableSync(join(isWindows ? process.env.LOCALAPPDATA : tmpdir(), "Desktop é "));
}

function getBackendPids(home) {
  if (isWindows) {
    const query = `Get-CimInstance Win32_Process -Filter "Name='databasus.exe'" -ErrorAction Stop |
      Where-Object { $_.CommandLine -and $_.CommandLine.Contains($env:DESKTOP_TEST_PROFILE) } |
      Select-Object -ExpandProperty ProcessId`;
    const pids = execFileSync(
      "powershell.exe",
      ["-NoProfile", "-NonInteractive", "-Command", query],
      {
        env: { ...process.env, DESKTOP_TEST_PROFILE: join(home.path, "Databasus") },
        encoding: "utf8",
      },
    );

    return pids.match(/\d+/g)?.map(Number) ?? [];
  }

  const processes = execFileSync("ps", ["-ww", "-C", "databasus", "-o", "pid=,args="], {
    encoding: "utf8",
  });

  return processes
    .split("\n")
    .filter((line) => line.includes("--desktop-profile " + join(home.path, "databasus")))
    .map((line) => Number.parseInt(line, 10));
}

async function withWindow({ context, home, isLogin = false }, run) {
  const options = {
    args: isLogin ? ["--autostart"] : [],
    executablePath: executable(join(installation, "electron")),
    env: {
      ...process.env,
      DATABASUS_DESKTOP_TEST: "1",
      LOCALAPPDATA: home.path,
      HOME: home.path,
      XDG_DATA_HOME: home.path,
    },
    chromiumSandbox: true,
    locale: "en-US",
  };
  const desktop = await _electron.launch(options);

  async function reopen(args = []) {
    await using launch = await desktop.evaluateHandle(({ app }) => {
      const request = { hasArrived: false };
      app.once("second-instance", () => {
        request.hasArrived = true;
      });

      return request;
    });

    const second = spawn(options.executablePath, args, {
      env: options.env,
      stdio: "ignore",
      timeout: 30000,
    });

    assert.deepEqual(await once(second, "exit"), [0, null]);
    await context.waitFor(() => launch.evaluate((request) => request.hasArrived).then(assert.ok));
  }

  async function getWindow() {
    const page = await desktop.firstWindow({ timeout: 120000 });
    await page.waitForURL("http://127.0.0.1/**");

    const window = await desktop.browserWindow(page);
    if (!isLogin) {
      await context.waitFor(() => window.evaluate((w) => w.isVisible()).then(assert.ok));
    }

    return { page, window };
  }

  const child = desktop.process();
  try {
    await run({ desktop, getWindow, reopen });
  } finally {
    using _deadline = setTimeout(() => child.kill("SIGKILL"), 30000);

    await desktop.close();

    assert.equal(child.exitCode, 0);
  }
}

test("keeps login hidden until a manual launch", async (context) => {
  using home = createHome();
  await withWindow({ context, home, isLogin: true }, async ({ desktop, getWindow, reopen }) => {
    await using visibility = await desktop.evaluateHandle(({ app, BrowserWindow }) => {
      if (BrowserWindow.getAllWindows().length) throw new Error("Missed window creation");

      const startup = { hasShown: false };
      app.once("browser-window-created", (_, window) => {
        startup.hasShown = window.isVisible();
        window.once("show", () => {
          startup.hasShown = true;
        });
      });

      return startup;
    });

    const { window } = await getWindow();

    await reopen(["--autostart"]);

    assert.equal(await visibility.evaluate((startup) => startup.hasShown), false);
    assert.equal(await window.evaluate((w) => w.isVisible()), false);

    await reopen();

    await context.waitFor(() => window.evaluate((w) => w.isFocused()).then(assert.ok));

    await reopen(["--autostart"]);

    assert.ok(await window.evaluate((w) => w.isVisible()));
    assert.equal(desktop.windows().length, 1);
  });
});

test("refocuses and isolates the same packaged window on relaunch", async (context) => {
  const connections = [];
  await using listener = await listen(0, connections);
  const foreign = "http://127.0.0.1:" + listener.address().port;

  using home = createHome();
  await withWindow({ context, home, isLogin: true }, async ({ desktop, getWindow, reopen }) => {
    let navigation;
    await desktop.context().route(
      "http://127.0.0.1/",
      (route) => {
        navigation = route;
      },
      { times: 1 },
    );
    await context.waitFor(() => assert.ok(navigation), polling);

    let originalBackends;
    try {
      originalBackends = getBackendPids(home);
      assert.equal(originalBackends.length, 1);

      await reopen();
    } finally {
      await navigation.continue();
    }

    const { page, window } = await getWindow();

    await context.waitFor(() => window.evaluate((w) => w.isFocused()).then(assert.ok));
    assert.deepEqual(getBackendPids(home), originalBackends);

    await window.evaluate((w) => w.close());

    assert.equal(await window.evaluate((w) => w.isVisible()), false);

    await reopen();

    await context.waitFor(() =>
      window.evaluate((w) => w.isVisible() && w.isFocused()).then(assert.ok),
    );
    assert.equal(desktop.windows()[0], page);
    assert.deepEqual(getBackendPids(home), originalBackends);
    assert.ok(await page.evaluate(async () => (await fetch("/")).ok));

    const prefs = await window.evaluate((w) => w.webContents.getLastWebPreferences());

    assert.ok(prefs.sandbox && prefs.contextIsolation && !prefs.nodeIntegration);
    assert.equal(await page.evaluate(() => typeof process + typeof require), "undefinedundefined");
    assert.equal(await page.evaluate((url) => open(url) === null, foreign), true);

    const read = async () => void (await navigator.clipboard.readText());
    const fetchUrl = (url) => fetch(url, { mode: "no-cors" });

    await assert.rejects(page.evaluate(read), /NotAllowedError/);
    await assert.rejects(page.evaluate(fetchUrl, foreign), /Failed to fetch/);
    assert.deepEqual(connections, []);
    assert.equal(desktop.windows().length, 1);
  });
});

const polling = { interval: 500, timeout: 120000 };
const account = {
  name: "Desktop",
  email: "owner@example.com",
  password: "desktop-password-123",
};

async function createWorkspace(page) {
  async function callApi({ path, body, method, token }) {
    const url = "/api/v1/" + path + (token ? "?token=" + encodeURIComponent(token) : "");
    const response = await fetch(url, {
      method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) throw new Error(path + " returned " + response.status);

    return token ? response.bytes() : response.json();
  }

  const request = (path, body, method = body ? "POST" : "GET") =>
    page.evaluate(callApi, { path, body, method });
  const download = (path, { token }) => page.evaluate(callApi, { path, token });

  const { userId } = await request("users", account);
  await page.evaluate((id) => localStorage.setItem("databasus_user_id", id), userId);

  const key = await download("master-key-downloads", await request("master-key-exports", {}));
  const { pendingOnboardingSteps } = await request("instance-backup-statuses");
  for (const step of pendingOnboardingSteps) {
    await request("onboarding-steps/" + step, { isCompleted: true }, "PUT");
  }

  const { id: workspaceId } = await request("workspaces", { name: "Original workspace" });
  const { id: storageId } = await request("storages", {
    workspaceId,
    name: "Archive",
    settings: { type: "LOCAL" },
  });

  return { request, download, key, workspaceId, storageId };
}

async function prepareRecovery(page, context) {
  const { request, download, key, workspaceId } = await createWorkspace(page);

  async function getCompletedBackup() {
    const [latest] = (await request("instance-backups?limit=1")).items;
    assert.equal(latest?.status, "COMPLETED");
    return latest;
  }

  const backup = await context.waitFor(getCompletedBackup, polling);
  const archiveToken = await request("instance-backups/" + backup.id + "/download-tokens", {
    copyId: backup.copies[0].id,
  });
  const archive = await download("instance-backup-downloads", archiveToken);

  const renamed = await request("workspaces/" + workspaceId, { name: "Renamed workspace" }, "PUT");
  assert.equal(renamed.name, "Renamed workspace");

  return { archive, key };
}

test("restores the original workspace in the same packaged window", async (context) => {
  using home = createHome();
  await withWindow({ context, home }, async ({ getWindow }) => {
    const { page } = await getWindow();

    const { archive, key } = await prepareRecovery(page, context);
    await page.goto("http://127.0.0.1/databasus-settings");

    const button = (name) => page.getByRole("button", { name, exact: true });
    await button("Recover from backup").click();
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

    await page.getByPlaceholder("your@email.com").fill(account.email, { timeout: 120000 });
    await page.getByPlaceholder("********", { exact: true }).fill(account.password);
    await button("Sign in").click();

    await page.getByText("Original workspace", { exact: true }).first().waitFor();
  });

  if (isWindows) {
    await withWindow({ context, home }, async ({ getWindow }) => {
      const { page } = await getWindow();

      await page.getByText("Original workspace", { exact: true }).first().waitFor();
    });
  }
});

function prepareDatabases({ root, candidate }) {
  assert.match(sql(root, "SHOW server_version", "postgres"), /^17\./);
  sql(root, "CREATE DATABASE orders", "postgres");
  sql(root, "CREATE DATABASE restored", "postgres");
  sql(root, "CREATE TABLE notes AS VALUES (1, 'draft'), (2, 'paid')", "orders");

  return {
    type: "POSTGRES_LOGICAL",
    host: "127.0.0.1",
    port: candidate.postgresPort,
    username: "postgres",
    password: candidate.postgresPassword,
    sslMode: "disable",
    sshTunnel: { isEnabled: false },
    cpuCount: 1,
  };
}

async function scheduleHiddenBackup({ page, window, connection, context }) {
  const { request, workspaceId, storageId } = await createWorkspace(page);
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

  const hasReopened = await window.evaluateHandle((w) => {
    w.close();

    let hasShown = false;
    w.once("show", () => {
      hasShown = true;
    });

    return () => hasShown;
  });
  assert.equal(await window.evaluate((w) => w.isVisible()), false);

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
  assert.equal(await hasReopened.evaluate((check) => check()), false);

  return { request, backup };
}

test("offline restore uses the encrypted backup scheduled while the window is hidden", async (context) => {
  using cluster = createHome();
  using home = createHome();
  const root = profileRoot(cluster.path);

  await withPostgres(
    async ({ candidate }) => {
      const connection = prepareDatabases({ root, candidate });

      await withWindow({ context, home }, async ({ getWindow, reopen }) => {
        const { page, window } = await getWindow();
        const { request, backup } = await scheduleHiddenBackup({
          page,
          window,
          connection,
          context,
        });

        await reopen();

        await context.waitFor(() => window.evaluate((w) => w.isVisible()).then(assert.ok));

        const restore = await request("restores", {
          backupId: backup.id,
          target: {
            ...connection,
            database: "restored",
            isExcludeExtensions: false,
            isRestoreOwnership: false,
            isRestorePrivileges: false,
          },
        });
        await context.waitFor(async () => {
          assert.equal((await request("restores/" + restore.id)).status, "COMPLETED");
        }, polling);

        const rows = "SELECT * FROM notes ORDER BY 1";
        assert.equal(sql(root, rows, "restored"), sql(root, rows, "orders"));
      });
    },
    { root, resources },
  );
});
