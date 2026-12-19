const { once } = require("node:events");
const { join, resolve } = require("node:path");
const { app, dialog } = require("electron");
const { prepareDirectory, prepareProfileRoot } = require("./profile.js");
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

  try {
    const root = prepareProfileRoot();
    logs = join(root, "logs/postgres.log");
    const browser = prepareDirectory(join(root, "browser"));

    app.setPath("userData", browser);
    app.setPath("sessionData", browser);

    if (!app.requestSingleInstanceLock()) return app.exit();

    const resources = process.defaultApp
      ? resolve(__dirname, "../temp/desktop/linux-" + process.arch + "/resources")
      : process.resourcesPath;

    if (process.defaultApp || !app.isPackaged) delete process.env.DATABASUS_INSTALLATION_METHOD;

    const startup = new AbortController();
    app.on("window-all-closed", () => {});
    app.on("before-quit", (event) => {
      event.preventDefault();
      startup.abort();
    });

    await app.whenReady();

    async function runWindow({ address }) {
      message = "The window could not open. Restart Databasus. If it recurs, check the logs.";
      workspace = createWorkspace(resources);
      await workspace.open(address);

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

    function onProfileReady() {
      message = "The internal database could not start. Check the database log and disk space.";
    }

    await withPostgres(runBackend, { root, resources, onProfileReady, signal: startup.signal });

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
