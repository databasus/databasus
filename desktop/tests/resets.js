import { channel } from "node:diagnostics_channel";
import { basename } from "node:path";
import { executable } from "../src/tools.js";

export function observeResets(context) {
  const children = channel("child_process");
  let resets = 0;
  function observe({ process: child }) {
    child.once("spawn", () => {
      if (basename(child.spawnfile) === executable("pg_resetwal")) resets++;
    });
  }

  children.subscribe(observe);
  context.after(() => children.unsubscribe(observe));
  return () => resets;
}
