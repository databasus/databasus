import { platform } from "./platform.js";

function getDesktopEntry() {
  const executable = process.execPath
    .replace(/["`$\\]/g, "\\$&")
    .replaceAll("\\", "\\\\")
    .replaceAll("%", "%%")
    .replaceAll("\n", "\\n")
    .replaceAll("\r", "\\r");

  return `[Desktop Entry]
Type=Application
Name=Databasus
Exec="${executable}" --autostart
`;
}

export function enableAutostart(app) {
  if (process.defaultApp || process.env.DATABASUS_DESKTOP_TEST === "1") return;

  try {
    if (process.platform === "win32") {
      app.setLoginItemSettings({
        name: "Databasus",
        openAtLogin: true,
        enabled: true,
        path: process.execPath,
        args: ["--autostart"],
      });
    } else {
      platform.writeAutostartEntry(getDesktopEntry());
    }
  } catch {
    console.warn(
      "Could not enable Databasus startup at sign-in. Quit Desktop and start it again to retry.",
    );
  }
}
