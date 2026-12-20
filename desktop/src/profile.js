import { randomBytes } from "node:crypto";
import * as fs from "node:fs";
import { join } from "node:path";
import { isDeepStrictEqual } from "node:util";
import { selectPorts } from "./ports.js";
import { publishSettings, readSettings } from "./settings.js";
import { platform } from "./platform.js";

export const { prepareDirectory, hasSafeFile } = platform;
export const busy = "This profile is still in use. Wait a moment and open Databasus again.";

export async function withProfile(operation, override, onBusy) {
  const root = platform.prepareProfileRoot(platform.getProfileDirectory(override));
  const browser = join(root, "browser");
  const lock = platform.lockProfile(root);
  if (lock === undefined) {
    if (onBusy && fs.lstatSync(browser, { throwIfNoEntry: false })) {
      prepareDirectory(browser);
      if (!onBusy(browser)) return;
    }
    throw new Error(busy);
  }

  let isActive = true;
  try {
    const path = join(root, "desktop.json");
    const temporary = path + ".tmp";
    if (hasSafeFile(temporary)) fs.unlinkSync(temporary);

    const loadSettings = () => (hasSafeFile(path) ? readSettings(path) : undefined);
    const saved = Object.freeze(loadSettings());
    hasSafeFile(join(root, ".env"), { isSecret: false });
    prepareDirectory(join(root, "logs"));
    prepareDirectory(browser);

    async function prepareSettings(postgresPort) {
      const ports = await selectPorts(saved, postgresPort);
      return Object.freeze({
        ...ports,
        postgresPassword: saved?.postgresPassword ?? randomBytes(32).toString("hex"),
      });
    }

    function publish(candidate) {
      if (!isActive) throw new Error("Desktop profile lock released");

      if (isDeepStrictEqual(saved, candidate)) return;

      platform.prepareProfileRoot(root);
      if (!platform.isLockedRoot(root, lock) || !isDeepStrictEqual(loadSettings(), saved)) {
        throw new Error("Desktop profile changed before publishing desktop.json");
      }

      publishSettings({ path, temporary, candidate });
    }

    return await operation({ root, browser, lock, saved, prepareSettings, publish });
  } finally {
    isActive = false;
    fs.closeSync(lock);
  }
}
