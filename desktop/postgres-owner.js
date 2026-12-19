import fs from "node:fs";
import { join } from "node:path";
import { hasSafeFile, prepareDirectory } from "./profile.js";

export const clusterProblem =
  "The postgres folder or desktop.json is missing or invalid. Check both before retrying.";
export const conflict = "PostgreSQL owner unknown. Check the process before retrying.";
const read = (file) => fs.readFileSync(file, "utf8");

function usesCluster(processPath, cluster) {
  try {
    if (fs.statSync(processPath).uid !== process.getuid()) return false;

    const directory = fs.statSync(processPath + "/cwd");
    return directory.dev === cluster.dev && directory.ino === cluster.ino;
  } catch (error) {
    if (error.code === "ENOENT" || error.code === "ESRCH") return false;
    if (error.code === "EACCES") {
      // PostgreSQL 17 catches SIGQUIT (bit 2) before entering its data directory.
      const mask = read(processPath + "/status").match(/^SigCgt:\s*([a-f0-9]+)$/m);
      if (mask && !(BigInt("0x" + mask[1]) & 4n)) return false;
    }

    throw new Error(conflict);
  }
}

function ownsListener(processPath, port) {
  const address = "0100007F:" + port.toString(16).toUpperCase().padStart(4, "0");
  const fds = processPath + "/fd/";
  const sockets = fs.readdirSync(fds).map((fd) => fs.readlinkSync(fds + fd));

  return read("/proc/net/tcp")
    .split("\n")
    .some((line) => {
      const [, local, , state, , , , , , inode] = line.trim().split(/\s+/);
      return local === address && state === "0A" && sockets.includes("socket:[" + inode + "]");
    });
}

export function getServer({ root, saved, bin }) {
  const path = join(root, "postgres");
  const cluster = fs.lstatSync(path, { throwIfNoEntry: false });
  if (!saved && !cluster) return;

  if (!saved || !cluster?.isDirectory()) throw new Error(clusterProblem);

  prepareDirectory(path);

  try {
    return getOwnerId({ path, cluster, saved, bin });
  } catch {
    throw new Error(conflict);
  }
}

function getOwnerId({ path, cluster, saved, bin }) {
  const file = join(path, "postmaster.pid");
  const [id, directory, , port, , , , status] = hasSafeFile(file) ? read(file).split("\n") : [];
  if (id && (!/^-?[1-9]\d*$/.test(id) || directory !== path)) throw new Error(conflict);

  const processPath = "/proc/" + id?.replace(/^-/, "");
  if (id && fs.statSync(processPath, { throwIfNoEntry: false })) {
    if (
      id.startsWith("-") ||
      !usesCluster(processPath, cluster) ||
      fs.readlinkSync(processPath + "/exe") !== join(bin, "postgres") ||
      Number(port) !== saved.postgresPort ||
      status?.trim() !== "ready" ||
      !ownsListener(processPath, saved.postgresPort)
    ) {
      throw new Error(conflict);
    }

    return id;
  }

  for (const pid of fs.readdirSync("/proc")) {
    if (/^\d+$/.test(pid) && usesCluster("/proc/" + pid, cluster)) throw new Error(conflict);
  }
}
