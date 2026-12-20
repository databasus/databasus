import assert from "node:assert/strict";
import { ChildProcess } from "node:child_process";
import fs from "node:fs";
import { dirname } from "node:path";
import { mock } from "node:test";

export function observePassword(root, handoff, tracker = mock) {
  const launch = ChildProcess.prototype.spawn;
  tracker.method(ChildProcess.prototype, "spawn", function (options) {
    if (options.file.endsWith("/initdb")) {
      const file = options.args.find((arg) => arg.startsWith("--pwfile=")).slice(9);
      assert.equal(dirname(file), root);
      for (const path of [root, file]) {
        assert.equal(fs.statSync(path).mode & 0o077, 0);
        assert.equal(fs.statSync(path).uid, process.getuid());
      }
      assert.ok(fs.statSync(file).size > 0);
      handoff(file);
    }

    return launch.call(this, options);
  });
}
