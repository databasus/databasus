import { once } from "node:events";
import { resources } from "./backend-cluster.js";
import { withBackend } from "./backend.js";
import { withPostgres } from "./postgres.js";

const [root, installation] = process.argv.slice(2);

async function hold(message) {
  process.send(message);
  await once(process, "message");
}

async function holdPostgres(profile) {
  await withBackend(profile, hold, { resources: installation });
  await hold("stopped");
}

await withPostgres(holdPostgres, { root, resources });
