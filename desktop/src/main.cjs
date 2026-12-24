const { once } = require("node:events");
const { join, resolve } = require("node:path");
const { app, dialog } = require("electron");
const { enableAutostart } = require("./autostart.js");
const { withProfile } = require("./profile.js");
const { getRecoveryMessage } = require("./recovery.js");
const { withPostgres } = require("./postgres.js");
const { withBackend } = require("./backend.js");
const { createWorkspace } = require("./window.js");

async function launch() {
  let title = "Databasus could not start";
  let message = "Cannot open profile. Close other copies and check settings and permissions.";
  let logs;
  let workspace;
  const quit = once(app, "before-quit");

  let shouldShow = !process.argv.includes("--autostart");

  function claimInstance(root) {
    app.setPath("userData", root);

    if (!app.requestSingleInstanceLock({ shouldShow })) return false;

    app.on("second-instance", (_event, _args, _directory, intent) => {
      if (!intent?.shouldShow) return;

      shouldShow = true;
      workspace?.show();
    });

    return true;
  }

  async function start(profile) {
    const { root } = profile;
    logs = join(root, "logs/postgres.log");

    app.setPath("userData", profile.browser);
    app.setPath("sessionData", profile.browser);

    const resources = process.defaultApp
      ? resolve(__dirname, `../../temp/desktop/${process.platform}-${process.arch}/resources`)
      : process.resourcesPath;

    if (process.defaultApp || !app.isPackaged) delete process.env.DATABASUS_INSTALLATION_METHOD;

    const startup = new AbortController();
    app.on("window-all-closed", () => {});
    app.on("before-quit", (event) => {
      event.preventDefault();
      startup.abort();
    });

    await app.whenReady();

    enableAutostart(app);

    async function runWindow({ address }) {
      message = "The window could not open. Restart Databasus. If it recurs, check the logs.";
      workspace = createWorkspace(resources, root);
      await workspace.open(address);

      if (shouldShow) workspace.show();

      title = "Databasus stopped";
      message = "The local service stopped. Check the logs before restarting Databasus.";
      await quit;

      title = "Databasus could not quit";
      message = "Shutdown failed. Check the logs before starting Databasus again.";
      await workspace.close();
    }

    async function runBackend(profile) {
      logs += "\nBackend log: " + join(root, "databasus-data/databasus.log");
      message = "The local service could not start. Check the logs and restart Databasus.";
      await withBackend(profile, runWindow, { resources }).finally(() => workspace?.close());
    }

    message = "The internal database could not start. Check the database log and disk space.";
    await withPostgres(profile, runBackend, { resources, signal: startup.signal });
  }

  try {
    await withProfile(start, undefined, claimInstance);
    app.exit();
  } catch (error) {
    await app.whenReady();

    message = getRecoveryMessage(error, message);
    if (logs) message += "\nPostgreSQL log: " + logs;

    await dialog.showMessageBox({ type: "error", title, message, buttons: ["Close"] });

    app.exit(1);
  }
}

launch();
