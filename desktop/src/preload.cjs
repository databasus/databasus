const { contextBridge, ipcRenderer } = require("electron");

if (process.argv.includes("--desktop-updates")) {
  contextBridge.exposeInMainWorld("watchDesktopUpdate", (listener) => {
    const receive = (_event, state) => listener(state);

    ipcRenderer.on("update", receive);
    ipcRenderer.send("update-state");

    return () => {
      ipcRenderer.off("update", receive);
    };
  });

  window.addEventListener(
    "click",
    (event) => {
      if (!event.isTrusted) return;

      const button = event.target.closest?.("button[data-update]");

      if (button && !button.disabled)
        ipcRenderer.send("update-action", {
          action: button.dataset.update,
          version: button.dataset.version,
        });
    },
    true,
  );
}

function followLink(event) {
  const link = event.target.closest?.("a[href]");
  if (!link) return;

  if (link.origin === location.origin) {
    if (event.isTrusted && !link.hasAttribute("download")) link.target = "_self";

    return;
  }

  event.preventDefault();

  if (event.isTrusted && link.protocol === "https:") ipcRenderer.send("external", link.href);
}

window.addEventListener("click", followLink, true);
