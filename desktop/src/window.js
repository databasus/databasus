import { join } from "node:path";
import { app, BrowserWindow, Menu, shell, Tray } from "electron";
import { setTimeout } from "node:timers/promises";
import { createUpdater, registerUpdateActions } from "./update.js";
import metadata from "../package.json" with { type: "json" };

const origin = "http://127.0.0.1";

function restrictPage(page) {
  const session = page.session;
  page.setWebRTCIPHandlingPolicy("disable_non_proxied_udp");
  session.setPermissionCheckHandler(() => false);
  session.setPermissionRequestHandler((_contents, _permission, answer) => answer(false));

  page.on("will-frame-navigate", (event) => {
    if (!event.url.startsWith(origin + "/")) event.preventDefault();
  });
  page.setWindowOpenHandler(() => ({ action: "deny" }));
  page.ipc.on("external", (event, href) => {
    if (event.senderFrame !== page.mainFrame || !page.getURL().startsWith(origin + "/")) return;

    const target = URL.parse(href);
    if (target?.protocol === "https:") shell.openExternal(target.href).catch(() => {});
  });
}

export function createWorkspace(resources, root) {
  const icon = join(resources, "icon.png");
  const preload = join(import.meta.dirname, "preload.cjs");
  const canUpdate =
    app.isPackaged &&
    !process.defaultApp &&
    metadata.installationMethod &&
    /^\d+\.\d+\.\d+$/.test(metadata.version);
  const webPreferences = {
    preload,
    sandbox: true,
    contextIsolation: true,
    nodeIntegration: false,
    additionalArguments: canUpdate ? ["--desktop-updates"] : [],
  };
  const window = new BrowserWindow({ show: false, icon, webPreferences });
  const page = window.webContents;
  const session = page.session;
  let tray;
  let interval;

  if (canUpdate) {
    const publish = (state) => {
      if (!page.isDestroyed() && page.getURL().startsWith(origin + "/")) page.send("update", state);
    };
    const updater = createUpdater({
      root,
      build: {
        version: metadata.version,
        method: metadata.installationMethod,
        platform: process.platform,
        arch: process.arch,
      },
      publish,
      shell,
      exit: (code) => app.exit(code),
    });

    page.ipc.on("update-state", (event) => {
      if (event.senderFrame === page.mainFrame) publish(updater.getState());
    });
    registerUpdateActions(page, origin, updater);

    void updater.check();
    interval = setInterval(updater.check, 3600000);
  }

  restrictPage(page);
  window.removeMenu();
  window.on("close", (event) => {
    event.preventDefault();
    window.hide();
  });

  function show() {
    if (!tray || window.isDestroyed()) return;

    if (window.isMinimized()) window.restore();
    window.show();
  }

  async function open(address) {
    await session.setProxy({
      proxyRules: "http=" + address,
      proxyBypassRules: "*,<-loopback>,[::1],localhost",
    });

    const deadline = setTimeout(120000, undefined, { ref: false }).then(() => {
      throw new Error("Navigation timed out");
    });

    await Promise.race([window.loadURL(origin), deadline]);

    if (window.isDestroyed()) return;

    tray = new Tray(icon);
    const menu = Menu.buildFromTemplate([
      { label: "Open Databasus", click: show },
      { label: "Quit", click: () => app.quit() },
    ]);

    tray.setContextMenu(menu);
  }

  async function close() {
    clearInterval(interval);
    if (window.isDestroyed()) return;

    tray?.destroy();
    session.webRequest.onBeforeRequest((_, answer) => answer({ cancel: true }));
    session.flushStorageData();
    window.destroy();
    await session.closeAllConnections();
    await session.cookies.flushStore();
  }

  return { open, show, close };
}
