import { spawnSync } from "node:child_process";
import fs from "node:fs";
import { isAbsolute, join, resolve } from "node:path";

export function getProfileDirectory(override) {
  if (override === "") throw new Error("Empty Desktop profile path");
  if (override !== undefined) return resolve(override);

  const { XDG_DATA_HOME, HOME } = process.env;
  if (isAbsolute(XDG_DATA_HOME ?? "")) return join(XDG_DATA_HOME, "databasus");
  if (isAbsolute(HOME ?? "")) return join(HOME, ".local/share/databasus");

  throw new Error("Missing Desktop profile location");
}

export function prepareProfileRoot(root = getProfileDirectory()) {
  return prepareDirectoryTree(root, true);
}

function prepareDirectoryTree(root, isPrivate) {
  if (root === "/") throw new Error("Unsafe Desktop profile root");

  let path = "/";
  for (const directory of root.split("/").slice(1)) {
    path = join(path, directory);
    prepareDirectory(path, isPrivate && path === root);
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

  checkFile(entry, isSecret);
  return true;
}

function checkFile(entry, isSecret) {
  if (
    !entry.isFile() ||
    entry.uid !== process.getuid() ||
    entry.nlink !== 1 ||
    (isSecret ? (entry.mode & 0o777) !== 0o600 : (entry.mode & 0o022) !== 0)
  ) {
    throw new Error("Unsafe Desktop file");
  }
}

export function writeAutostartEntry(contents) {
  const { XDG_CONFIG_HOME, HOME } = process.env;
  const config = isAbsolute(XDG_CONFIG_HOME ?? "") ? XDG_CONFIG_HOME : join(HOME, ".config");
  if (!isAbsolute(config)) throw new Error("Invalid configuration directory");

  const directory = prepareDirectoryTree(join(config, "autostart"), false);
  const path = join(directory, "databasus.desktop");
  const { O_CREAT, O_WRONLY, O_NOFOLLOW, O_NONBLOCK } = fs.constants;
  const file = fs.openSync(path, O_CREAT | O_WRONLY | O_NOFOLLOW | O_NONBLOCK, 0o600);
  try {
    checkFile(fs.fstatSync(file), false);
    fs.ftruncateSync(file);
    fs.writeFileSync(file, contents);
  } finally {
    fs.closeSync(file);
  }
}

export function lockProfile(root) {
  const lock = fs.openSync(root, fs.constants.O_DIRECTORY | fs.constants.O_NOFOLLOW);
  const { status } = spawnSync("/usr/bin/flock", ["-n", "3"], {
    stdio: ["ignore", "ignore", "ignore", lock],
  });
  if (status === 0) return lock;

  fs.closeSync(lock);
  if (status !== 1) throw new Error("Cannot lock Desktop profile");
}

export function isLockedRoot(root, lock) {
  return fs.statSync(root).ino === fs.fstatSync(lock).ino;
}

export const readText = (file) => fs.readFileSync(file, "utf8");

function usesCluster(processPath, cluster) {
  try {
    if (fs.statSync(processPath).uid !== process.getuid()) return false;

    const directory = fs.statSync(processPath + "/cwd");
    return directory.dev === cluster.dev && directory.ino === cluster.ino;
  } catch (error) {
    if (error.code === "ENOENT" || error.code === "ESRCH") return false;
    if (error.code === "EACCES") {
      // PostgreSQL 17 catches SIGQUIT (bit 2) before entering its data directory.
      const mask = readText(processPath + "/status").match(/^SigCgt:\s*([a-f0-9]+)$/m);
      if (mask && !(BigInt("0x" + mask[1]) & 4n)) return false;
    }

    throw error;
  }
}

function ownsListener(processPath, port) {
  const address = "0100007F:" + port.toString(16).toUpperCase().padStart(4, "0");
  const fds = processPath + "/fd/";
  const sockets = fs.readdirSync(fds).map((fd) => fs.readlinkSync(fds + fd));

  return readText("/proc/net/tcp")
    .split(/\r?\n/)
    .some((line) => {
      const [, local, , state, , , , , , inode] = line.trim().split(/\s+/);
      return local === address && state === "0A" && sockets.includes("socket:[" + inode + "]");
    });
}

export function getServerPid({ pid, cluster, bin, port }) {
  const processPath = "/proc/" + pid;
  if (pid && fs.statSync(processPath, { throwIfNoEntry: false })) {
    if (
      !usesCluster(processPath, cluster) ||
      fs.readlinkSync(processPath + "/exe") !== join(bin, "postgres") ||
      !ownsListener(processPath, port)
    )
      throw new Error("Cannot verify PostgreSQL");

    return pid;
  }

  for (const candidate of fs.readdirSync("/proc")) {
    if (/^\d+$/.test(candidate) && usesCluster("/proc/" + candidate, cluster))
      throw new Error("PostgreSQL directory in use");
  }
}
