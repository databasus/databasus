import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { join, resolve } from "node:path";

import { executable, getTools, isWindows } from "../src/tools.js";
import { withPostgres as runPostgres } from "../src/postgres.js";
import { withProfile } from "../src/profile.js";

export function withPostgres(operation, options) {
  return withProfile((profile) => runPostgres(profile, operation, options), options.root);
}

process.env.IS_DISABLE_ANONYMOUS_TELEMETRY = "true";

export const installation =
  process.env.DATABASUS_DESKTOP_APP ??
  resolve("../temp/desktop/" + process.platform + "-" + process.arch);
export const resources = join(installation, "resources");
export const profileRoot = (home) => (isWindows ? join(home, "Databasus") : home);
export const saved = (root) => JSON.parse(fs.readFileSync(join(root, "desktop.json"), "utf8"));
const psql = executable(join(getTools(resources), "bin/psql"));

export function sql(root, query, database = "databasus", password) {
  const { postgresPort, postgresPassword } = saved(root);
  const args = ["-XAtw", "-h127.0.0.1", "-p" + postgresPort, "-Upostgres", database, "-c", query];
  const env = { PGPASSWORD: password ?? postgresPassword };
  return execFileSync(psql, args, { env, encoding: "utf8", timeout: 5000 }).trim();
}
