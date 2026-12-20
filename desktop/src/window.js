import { join } from "node:path";
import { app, BrowserWindow, Menu, shell, Tray } from "electron";
import { setTimeout } from "node:timers/promises";

const origin = "http://127.0.0.1";

function restrictPage(page) {
  const session = page.session;
  page.setWebRTCIPHandlingPolicy("disable_non_proxied_udp");
  session.setPermissionCheckHandler(() => false);
  session.setPermissionRequestHandler((_contents, _permission, answer) => answer(false));
  session.webRequest.onBeforeRequest(({ url }, answer) => {
    answer({ cancel: !url.startsWith(origin + "/") && !url.startsWith("blob:" + origin + "/") });
  });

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

export function createWorkspace(resources) {
  const icon = join(resources, "icon.png");
  const preload = join(import.meta.dirname, "preload.cjs");
  const webPreferences = { preload, sandbox: true, contextIsolation: true, nodeIntegration: false };
  const window = new BrowserWindow({ show: false, icon, webPreferences });
  const page = window.webContents;
  const session = page.session;
  let tray;

  restrictPage(page);
  window.removeMenu();
  window.on("close", (event) => {
    event.preventDefault();
    window.hide();
  });

  function show() {
    if (window.isMinimized()) window.restore();
    window.show();
  }

  async function open(address) {
    await session.setProxy({ proxyRules: address, proxyBypassRules: "<-loopback>" });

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
    app.on("second-instance", show);

    show();
  }

  async function close() {
    if (window.isDestroyed()) return;

    app.off("second-instance", show);
    tray?.destroy();
    session.webRequest.onBeforeRequest((_, answer) => answer({ cancel: true }));
    session.flushStorageData();
    window.destroy();
    await session.closeAllConnections();
    await session.cookies.flushStore();
  }

  return { open, close };
}
