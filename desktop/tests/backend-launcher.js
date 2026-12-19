import { once } from "node:events";
import { resources, withPostgres } from "./backend-cluster.js";
import { withBackend } from "../src/backend.js";

const [root] = process.argv.slice(2);

async function hold(message) {
  process.send(message);
  await once(process, "message");
}

async function holdPostgres(profile) {
  await withBackend(profile, hold, { resources });
  await hold("stopped");
}

await withPostgres(holdPostgres, { root, resources });
