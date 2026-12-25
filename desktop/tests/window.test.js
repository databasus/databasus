import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtempDisposableSync, readFileSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { _electron } from "../../frontend/node_modules/@playwright/test/index.mjs";
import { installation, profileRoot, resources, sql, withPostgres } from "./backend-cluster.js";
import { executable, isWindows } from "../src/tools.js";
import * as workspace from "./workspace.mjs";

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

    if (isWindows) {
      const pidFile = join(profileRoot(home.path), "postgres/postmaster.pid");
      const postgresPid = readFileSync(pidFile, "latin1").split(/\r?\n/, 1)[0];
      execFileSync(process.execPath, ["tests/check-console.js", postgresPid], {
        windowsHide: true,
      });
    }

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
  const externalRequests = [];
  await using externalServer = createServer((request, response) => {
    externalRequests.push(request.url);
    response.writeHead(200, {
      "Access-Control-Allow-Origin": "*",
      "Content-Type": "application/json",
    });
    response.end(JSON.stringify({ tag_name: "v9.9.9" }));
  });
  externalServer.listen(0, "localhost");
  await once(externalServer, "listening");
  const externalReleaseUrl = `http://localhost:${externalServer.address().port}/releases/latest`;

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
    await context.waitFor(() => assert.ok(navigation), workspace.polling);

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
    assert.equal(await page.evaluate((url) => open(url) === null, externalReleaseUrl), true);

    await using navigationCheck = await window.evaluateHandle((w) => {
      const attempt = { hasArrived: false, isPrevented: false };
      w.webContents.once("will-frame-navigate", (event) => {
        attempt.hasArrived = true;
        attempt.isPrevented = event.defaultPrevented;
      });

      return attempt;
    });

    await page.evaluate((url) => {
      window.location.href = url;
    }, externalReleaseUrl);
    await context.waitFor(() =>
      navigationCheck.evaluate((attempt) => attempt.hasArrived).then(assert.ok),
    );

    assert.equal(await navigationCheck.evaluate((attempt) => attempt.isPrevented), true);
    assert.ok(page.url().startsWith("http://127.0.0.1/"));
    assert.deepEqual(externalRequests, []);

    const read = async () => void (await navigator.clipboard.readText());
    await assert.rejects(page.evaluate(read), /NotAllowedError/);

    const release = await page.evaluate(async (url) => {
      const response = await fetch(url);
      return { ok: response.ok, body: await response.json() };
    }, externalReleaseUrl);

    assert.deepEqual(release, { ok: true, body: { tag_name: "v9.9.9" } });
    assert.deepEqual(externalRequests, ["/releases/latest"]);
    assert.ok(page.url().startsWith("http://127.0.0.1/"));
    assert.equal(desktop.windows().length, 1);
  });
});

async function createWorkspace(page) {
  const api = workspace.getApi(page);
  const { request } = api;
  const { userId } = await request("users", workspace.account);
  await page.evaluate((id) => localStorage.setItem("databasus_user_id", id), userId);

  const key = await api.exportKey();
  const workspaceId = await workspace.finishSetup(request);
  const { id: storageId } = await api.createLocalStorage(workspaceId);

  return { ...api, key, workspaceId, storageId };
}

async function prepareRecovery(page, context) {
  const { request, downloadArchive, storageId, key, workspaceId } = await createWorkspace(page);

  async function getCompletedBackup() {
    const [latest] = (await request("instance-backups?limit=1")).items;
    assert.equal(latest?.status, "COMPLETED");
    return latest;
  }

  const backup = await context.waitFor(getCompletedBackup, workspace.polling);
  const archive = await downloadArchive(backup, storageId);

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

    await page.getByRole("button", { name: "Recover from backup", exact: true }).click();
    await workspace.importArchive(page, { archive, key });

    const { version = "dev" } = JSON.parse(readFileSync(join(installation, "build.json")));
    await workspace.signIn(page, { version, method: "dev" });
  });

  if (isWindows) {
    await withWindow({ context, home }, async ({ getWindow }) => {
      const { page } = await getWindow();

      await page.getByText("Original workspace", { exact: true }).first().waitFor();
    });
  }
});

async function scheduleHiddenBackup({ page, window, connection, context }) {
  const { request, workspaceId, storageId } = await createWorkspace(page);
  const orders = await workspace.createOrders(request, { workspaceId, connection });

  const hasReopened = await window.evaluateHandle((w) => {
    w.close();

    let hasShown = false;
    w.once("show", () => {
      hasShown = true;
    });

    return () => hasShown;
  });
  assert.equal(await window.evaluate((w) => w.isVisible()), false);

  const backup = await workspace.scheduleBackup({ request, context, storageId, orders });
  assert.equal(await hasReopened.evaluate((check) => check()), false);

  return { request, backup };
}

test("offline restore uses the encrypted backup scheduled while the window is hidden", async (context) => {
  using cluster = createHome();
  using home = createHome();
  const root = profileRoot(cluster.path);

  await withPostgres(
    async ({ candidate }) => {
      const connection = workspace.seedOrders({ root, candidate, sql });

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

        await workspace.restoreOrders({
          request,
          context,
          connection,
          backupId: backup.id,
          database: "restored",
        });

        const rows = "SELECT * FROM notes ORDER BY 1";
        assert.equal(sql(root, rows, "restored"), sql(root, rows, "orders"));
      });
    },
    { root, resources },
  );
});
