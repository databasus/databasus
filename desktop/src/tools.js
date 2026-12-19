import { join } from "node:path";

export const isWindows = process.platform === "win32";
export const executable = (path) => (isWindows ? path + ".exe" : path);

export function getTools(resources) {
  const arch = isWindows ? "windows-x64" : process.arch === "arm64" ? "arm" : "x64";
  return join(resources, "assets/tools", arch, "postgresql/postgresql-17");
}
