import { readFileSync, renameSync, writeFileSync } from "node:fs";

export const invalidSettings = "Cannot load desktop.json. Check access or restore a valid backup.";

function isPort(value, source) {
  return Number.isInteger(value) && value >= 1 && value <= 65535 && source === String(value);
}

export function readSettings(path) {
  try {
    const text = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(
      readFileSync(path),
    );
    const settings = JSON.parse(text, (key, value, { source }) => {
      if (key === "backendPort" || key === "postgresPort") {
        if (!isPort(value, source)) throw new Error();
      }

      return value;
    });

    // JSON.parse collapses duplicate keys. Count members outside string literals.
    const members = text.replace(/"(?:[^"\\]|\\.)*"/g, "").split(":").length - 1;
    const { backendPort, postgresPort, postgresPassword } = settings;
    if (
      members === 3 &&
      backendPort &&
      postgresPort &&
      backendPort !== postgresPort &&
      typeof postgresPassword === "string" &&
      postgresPassword &&
      !postgresPassword.includes("\0") &&
      postgresPassword.isWellFormed()
    ) {
      return settings;
    }
  } catch {
    // Parser diagnostics can include the password.
  }

  throw new Error(invalidSettings);
}

export function publishSettings({ path, temporary, candidate }) {
  writeFileSync(temporary, JSON.stringify(candidate), { flag: "wx", mode: 0o600 });
  renameSync(temporary, path);
}
