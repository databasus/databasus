import { busy } from "./profile.js";
import { clusterProblem, conflict } from "./postgres-owner.js";
import { uncertainRecovery as uncertain } from "./postgres-recovery.js";
import { invalidSettings } from "./settings.js";
import { unavailablePorts } from "./ports.js";

export function getRecoveryMessage({ message: reason }, fallback) {
  if (reason.startsWith("PostgreSQL shutdown uncertain"))
    return "The internal database may still be running. Check PostgreSQL before restarting.";

  const known = [busy, invalidSettings, unavailablePorts, clusterProblem, conflict, uncertain];
  if (known.includes(reason)) return reason;

  if (reason === "Desktop backend failed at profile")
    return "Cannot access the profile. Check the data and temporary directories and their permissions.";

  const client = reason.match(/^Desktop backend failed at clients(?: ([A-Za-z0-9._ -]+))?$/);
  if (client) return (client[1] ?? "Backup tools") + " unavailable. Reinstall Databasus.";

  const bind = reason.match(/^Desktop backend failed at bind (127[.]0[.]0[.]1:[0-9]+)$/);
  return bind ? "Cannot listen on " + bind[1] + ". Free the port or restart Databasus." : fallback;
}
