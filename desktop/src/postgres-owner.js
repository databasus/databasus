import { platform } from "./platform.js";
import fs from "node:fs";
import { isAbsolute, join, resolve } from "node:path";
import { hasSafeFile, prepareDirectory } from "./profile.js";

export const clusterProblem =
  "The postgres folder or desktop.json is missing or invalid. Check both before retrying.";
export const conflict = "PostgreSQL owner unknown. Check the process before retrying.";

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
  const [id, directory, , port, , , , status] = hasSafeFile(file)
    ? platform.readText(file).split(/\r?\n/)
    : [];
  if (id && (!/^-?[1-9]\d*$/.test(id) || !isAbsolute(directory) || resolve(directory) !== path))
    throw new Error(conflict);

  const owner = platform.getServerPid({
    pid: Math.abs(Number(id)),
    cluster,
    bin,
    path,
    port: saved.postgresPort,
  });
  if (!owner) return;

  if (Number(id) !== owner || Number(port) !== saved.postgresPort || status?.trim() !== "ready")
    throw new Error(conflict);
  return id;
}
