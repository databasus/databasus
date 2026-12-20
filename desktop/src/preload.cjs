const { ipcRenderer } = require("electron");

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
