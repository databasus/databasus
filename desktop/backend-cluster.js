import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { join, resolve } from "node:path";

export const resources = resolve("../temp/desktop-tools/x64/bundle");
export const saved = (root) => JSON.parse(fs.readFileSync(join(root, "desktop.json"), "utf8"));
const psql = join(resources, "assets/tools/x64/postgresql/postgresql-17/bin/psql");

export function sql(root, query, database = "databasus") {
  const { postgresPort, postgresPassword } = saved(root);
  const args = ["-XAtw", "-h127.0.0.1", "-p" + postgresPort, "-Upostgres", database, "-c", query];
  const env = { PGPASSWORD: postgresPassword };
  return execFileSync(psql, args, { env, encoding: "utf8", timeout: 5000 }).trim();
}
