import { spawnSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import * as fs from "node:fs";
import { isAbsolute, join, resolve } from "node:path";
import { isDeepStrictEqual } from "node:util";
import { selectPorts } from "./ports.js";
import { publishSettings, readSettings } from "./settings.js";

function getProfileDirectory(override) {
  if (override === "") throw new Error("Empty Desktop profile path");
  if (override !== undefined) return resolve(override);

  const { XDG_DATA_HOME, HOME } = process.env;
  if (isAbsolute(XDG_DATA_HOME ?? "")) return join(XDG_DATA_HOME, "databasus");
  if (isAbsolute(HOME ?? "")) return join(HOME, ".local/share/databasus");

  throw new Error("Missing Desktop profile location");
}

export function prepareProfileRoot(root = getProfileDirectory()) {
  if (root === "/") throw new Error("Unsafe Desktop profile root");

  let path = "/";
  for (const directory of root.split("/").slice(1)) {
    path = join(path, directory);
    prepareDirectory(path, path === root);
  }

  return root;
}

export function prepareDirectory(path, isPrivate = true) {
  fs.mkdirSync(path, { recursive: true, mode: 0o700 });
  const entry = fs.lstatSync(path);
  const isOwned = entry.uid === process.getuid();
  const isPrivateDirectory = isOwned && (entry.mode & 0o777) === 0o700;
  const hasStickyBit = (entry.mode & 0o1000) !== 0;
  const isTrusted = (isOwned || entry.uid === 0) && (!(entry.mode & 0o022) || hasStickyBit);

  if (!entry.isDirectory() || !(isPrivate ? isPrivateDirectory : isTrusted)) {
    throw new Error("Unsafe Desktop directory: " + path);
  }

  return path;
}

export function hasSafeFile(path, { isSecret = true } = {}) {
  const entry = fs.lstatSync(path, { throwIfNoEntry: false });
  if (!entry) return false;

  if (
    !entry.isFile() ||
    entry.uid !== process.getuid() ||
    entry.nlink !== 1 ||
    (isSecret ? (entry.mode & 0o777) !== 0o600 : (entry.mode & 0o022) !== 0)
  ) {
    throw new Error("Unsafe Desktop file: " + path);
  }

  return true;
}

export async function withProfile(operation, override) {
  const root = getProfileDirectory(override);
  prepareProfileRoot(root);
  const lock = fs.openSync(root, fs.constants.O_DIRECTORY | fs.constants.O_NOFOLLOW);
  let isActive = true;

  try {
    const { status } = spawnSync("/usr/bin/flock", ["-n", "3"], {
      stdio: ["ignore", "ignore", "ignore", lock],
    });
    if (status !== 0) throw new Error("Cannot lock Desktop profile");

    const path = join(root, "desktop.json");
    const temporary = path + ".tmp";
    if (hasSafeFile(temporary)) fs.unlinkSync(temporary);

    const loadSettings = () => (hasSafeFile(path) ? readSettings(path) : undefined);
    const saved = Object.freeze(loadSettings());
    hasSafeFile(join(root, ".env"), { isSecret: false });
    prepareDirectory(join(root, "logs"));
    prepareDirectory(join(root, "browser"));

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

      prepareProfileRoot(root);
      if (
        fs.statSync(root).ino !== fs.fstatSync(lock).ino ||
        !isDeepStrictEqual(loadSettings(), saved)
      ) {
        throw new Error("Desktop profile changed before publishing desktop.json");
      }

      publishSettings({ path, temporary, candidate });
    }

    return await operation({ root, lock, saved, prepareSettings, publish });
  } finally {
    isActive = false;
    fs.closeSync(lock);
  }
}
