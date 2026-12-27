import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import test from "node:test";
import { _electron } from "./playwright-core/index.mjs";
import * as workspace from "./workspace.mjs";

const isWindows = process.platform === "win32";
const stage = process.argv[2];
const rawInputs = readFileSync(0, "utf8")
  .replace(/^\uFEFF/, "")
  .trim();
const inputs = rawInputs ? JSON.parse(rawInputs) : {};
const method = inputs.method || process.argv[3];
const version = stage === "register" ? inputs.baselineVersion : inputs.candidateVersion;
const launcher =
  inputs.launcher || (isWindows ? process.argv[3] : "/opt/databasus/databasus-desktop");
const serverBinary =
  inputs.serverBinary ||
  (isWindows
    ? join(dirname(launcher), "resources", "databasus.exe")
    : "/opt/databasus/resources/databasus");
const exchangeDir = inputs.exchangeDir || "/tmp";
const s3Endpoint = inputs.s3Endpoint || "http://minio:9000";

function exchangePath(name) {
  return join(exchangeDir, name);
}

async function register(page, owner) {
  await page.getByLabel("Your name").fill(owner.name);
  console.error("Registering administrator");
  await page.getByPlaceholder("your@email.com").fill(owner.email);
  for (const field of await page.locator('input[type="password"]').all()) {
    await field.fill(owner.password);
  }

  await page.getByRole("button", { name: "Sign up", exact: true }).click();
  await page.getByRole("button", { name: "Next", exact: true }).click();

  await page.getByRole("button", { name: "Recover Databasus from backup" }).waitFor();
}

function checkSandbox({ rendererPid, appPid }) {
  if (isWindows) return;

  const renderer = readFileSync("/proc/" + rendererPid + "/status", "utf8");
  const driver = readFileSync("/proc/self/status", "utf8");
  const filters = (status) => Number(status.match(/^Seccomp_filters:\s+(\d+)/m)[1]);

  assert.ok(filters(renderer) > filters(driver));
  assert.match(renderer, /^NSpid:\s+\d+\s+\d+/m);
  assert.match(renderer, /^Seccomp:\s+2$/m);

  assert.notEqual(process.getuid(), 0);

  const app = readFileSync("/proc/" + appPid + "/status", "utf8");

  assert.equal(Number(app.match(/^Uid:\s+(\d+)/m)[1]), process.getuid());
  assert.match(app, /^CapEff:\s+0+$/m);
  assert.match(app, /^NoNewPrivs:\s+1$/m);
}

async function scheduleOrders({ page, context, connection }) {
  const api = workspace.getApi(page);
  const { request } = api;

  await register(page, workspace.account);
  writeFileSync(exchangePath("key"), await api.exportKey(), { mode: 0o600 });
  const workspaceId = await workspace.finishSetup(request);
  await page.reload();

  await workspace.checkIdentity(page, { version, method });

  const { id: storageId } = await request("storages", {
    workspaceId,
    name: "MinIO",
    settings: {
      type: "S3",
      s3Bucket: "backups",
      s3Endpoint,
      s3Region: "us-east-1",
      s3AccessKey: inputs.access,
      s3SecretKey: inputs.secret,
      isVirtualHostedStyle: false,
      isSkipTlsVerify: false,
    },
  });
  const orders = await workspace.createOrders(request, { workspaceId, connection });

  const { schedule } = orders.config.settings;
  schedule.timeOfDay = "07:23";
  console.error("Waiting for the scheduled backup");
  const backup = await workspace.scheduleBackup({ request, context, storageId, orders });

  assert.deepEqual(backup.copies, [{ storageId, status: "STORED" }]);

  const catalog = { workspaceId, storageId, databaseId: orders.id, backupId: backup.id, schedule };
  writeFileSync(exchangePath("catalog"), JSON.stringify(catalog));
}

async function verifyCatalog(request, { workspaceId, storageId, databaseId, backupId, schedule }) {
  assert.equal((await request("workspaces/" + workspaceId)).name, "Original workspace");

  const storage = await request("storages/" + storageId);

  assert.equal(storage.workspaceId, workspaceId);
  assert.equal(storage.settings.s3Endpoint, s3Endpoint);
  assert.equal(storage.settings.s3Bucket, "backups");

  const config = await request("backup-configs/" + databaseId);

  assert.ok(config.isBackupsEnabled);
  assert.equal(config.encryption, "ENCRYPTED");
  assert.deepEqual(config.settings.schedule, schedule);
  assert.equal(config.storages.length, 1);
  assert.equal(config.storages[0].storageId, storageId);

  const backup = await request("logical-backups/" + backupId);

  assert.partialDeepStrictEqual(backup, { id: backupId, databaseId, encryption: "ENCRYPTED" });
  assert.deepEqual(backup.copies, [{ storageId, status: "STORED" }]);
}

async function openWorkspace(page) {
  if (stage === "recover") {
    await register(page, {
      ...workspace.account,
      email: "replacement@example.com",
      password: crypto.randomUUID(),
    });

    console.error("Importing the installation archive");
    await page.getByRole("button", { name: "Recover Databasus from backup" }).click();
    await workspace.importArchive(page, {
      archive: readFileSync(exchangePath("archive")),
      key: new Uint8Array(readFileSync(exchangePath("key"))),
    });
  } else {
    await page.context().clearCookies();
    await page.reload();
  }

  console.error("Checking the original account");
  await workspace.signIn(page, { version, method });
}

async function verifyInstalledCli(page) {
  console.error("Verifying installed CLI commands");
  const adminsOutput = execFileSync(serverBinary, ["--list-admins"], {
    encoding: "utf8",
    timeout: 30000,
  });
  assert.ok(
    adminsOutput.includes(workspace.account.email),
    "installed CLI --list-admins did not list the administrator",
  );

  const issuance = spawnSync(
    serverBinary,
    ["--create-api-token", "--email=" + workspace.account.email],
    { encoding: "utf8", timeout: 30000 },
  );

  assert.ok(
    issuance.status === 0 && /^dbs_[A-Za-z0-9_-]+\r?\n?$/.test(issuance.stdout),
    "installed CLI --create-api-token did not return a token",
  );

  const rotatedPassword = "rotated-" + crypto.randomUUID();
  execFileSync(
    serverBinary,
    ["--new-password=" + rotatedPassword, "--email=" + workspace.account.email],
    { encoding: "utf8", timeout: 30000 },
  );

  await page.context().clearCookies();
  await page.reload();

  await workspace.expectSignInRejected(page, workspace.account.password);
  await workspace.signIn(page, { version, method }, rotatedPassword);
}

async function exercise(desktop, page, context) {
  const connection = {
    ...workspace.postgres,
    host: inputs.postgresHost || "postgres",
    port: inputs.postgresPort || 5432,
    password: inputs.password,
  };

  if (stage === "register") return scheduleOrders({ page, context, connection });

  await openWorkspace(page);
  const api = workspace.getApi(page);
  const { catalog } = inputs;

  await workspace.verifyCatalogInUi(page);
  await verifyCatalog(api.request, catalog);

  if (stage === "reinstall") {
    const exportedKey = await workspace.exportMasterKeyInUi(desktop, page);
    assert.ok(readFileSync(exchangePath("key")).equals(exportedKey), "master key changed");

    const downloadedArchive = await workspace.downloadLatestArchiveInUi(desktop, page);
    assert.ok(
      downloadedArchive.equals(readFileSync(exchangePath("archive"))),
      "local backup changed",
    );

    return;
  }

  const database = stage === "upgrade" ? "upgraded" : "recovered";
  console.error("Restoring to", database);
  await workspace.restoreOrdersInUi(page, { connection, database, backupId: catalog.backupId });

  if (stage === "upgrade") {
    console.error("Creating local storage and installation archive through UI");
    await workspace.createLocalStorageInUi(page, "Archive");

    const archive = await workspace.createAndDownloadArchiveInUi(desktop, page, {
      context,
      version,
    });

    writeFileSync(exchangePath("archive"), archive, { mode: 0o600 });

    return;
  }

  if (stage === "recover") {
    await verifyInstalledCli(page);
  }
}

async function run(context) {
  const desktop = await _electron.launch({
    executablePath: launcher,
    chromiumSandbox: true,
    locale: "en-US",
    env: { ...process.env, DATABASUS_DESKTOP_TEST: "1" },
  });
  const child = desktop.process();

  try {
    const page = await desktop.firstWindow({ timeout: 120000 });
    await page.waitForURL("http://127.0.0.1/**");
    const window = await desktop.browserWindow(page);

    assert.ok(await desktop.evaluate(({ app }) => app.isPackaged));
    assert.equal(await desktop.evaluate(({ app }) => app.getVersion()), version);
    await context.waitFor(() => window.evaluate((w) => w.isVisible()).then(assert.ok));

    assert.ok(await window.evaluate((w) => w.webContents.getLastWebPreferences().sandbox));
    checkSandbox({
      rendererPid: await window.evaluate((w) => w.webContents.getOSProcessId()),
      appPid: child.pid,
    });

    console.error("Sandbox and package verified", version);

    if (stage !== "sandbox") await exercise(desktop, page, context);
  } finally {
    await desktop.close();
    assert.equal(child.exitCode, 0);
  }

  console.log("Completed", stage);
}

test(stage, async (context) => {
  try {
    await run(context);
  } catch (error) {
    const report = isWindows ? console.log : console.error;
    report(
      "Failed at",
      stage,
      error.name,
      error.stack.match(/\w+\.m?js:\d+/g)?.join(" "),
      error.message.match(/[a-z-]+ returned \d+/)?.[0] ?? "",
    );
    throw new Error("Desktop stage failed");
  }
});
