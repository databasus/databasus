import assert from "node:assert/strict";
import fs from "node:fs";
import { join } from "node:path";
import { observePassword } from "./password-observer.js";
import { withPostgres } from "./backend-cluster.js";

const [, , root, resources, unrelated] = process.argv;
const file = join(root, "postgres/postmaster.pid");
const settings = join(root, "desktop.json");
let before, password;
observePassword(root, (file) => (password = file));

function replacePid() {
  before = fs.readFileSync(settings);
  assert.ok(password && !fs.existsSync(password));

  fs.copyFileSync(file, file + ".real");
  fs.writeFileSync(file, fs.readFileSync(file, "utf8").replace(/^\d+/, unrelated));
}

try {
  await withPostgres(replacePid, { root, resources });
} finally {
  assert.ok(before?.equals(fs.readFileSync(settings)));
}
