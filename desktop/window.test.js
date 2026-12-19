import assert from "node:assert/strict";
import { mkdtempDisposableSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";
import { _electron } from "../frontend/node_modules/@playwright/test/index.mjs";
import { listen } from "./listener.js";

test("isolates the packaged window when the local service is ready", async () => {
  using home = mkdtempDisposableSync(join(tmpdir(), "desktop-window-"));
  const connections = [];
  await using listener = await listen(0, connections);
  const foreign = "http://127.0.0.1:" + listener.address().port;
  const desktop = await _electron.launch({
    executablePath: resolve("../temp/desktop/linux-x64/electron"),
    env: { ...process.env, HOME: home.path, XDG_DATA_HOME: home.path },
    chromiumSandbox: true,
  });

  try {
    const page = await desktop.firstWindow();
    await page.waitForURL("http://127.0.0.1/**");

    const window = await desktop.browserWindow(page);
    const prefs = await window.evaluate((w) => w.webContents.getLastWebPreferences());

    assert.ok(prefs.sandbox && prefs.contextIsolation && !prefs.nodeIntegration);
    assert.equal(await page.evaluate(() => typeof process + typeof require), "undefinedundefined");
    assert.equal(await page.evaluate((url) => open(url) === null, foreign), true);

    const read = async () => void (await navigator.clipboard.readText());
    const fetchUrl = (url) => fetch(url, { mode: "no-cors" });

    await assert.rejects(page.evaluate(read), /NotAllowedError/);
    await assert.rejects(page.evaluate(fetchUrl, foreign), /Failed to fetch/);
    assert.deepEqual(connections, []);
    assert.equal(desktop.windows().length, 1);
  } finally {
    const child = desktop.process();
    using _deadline = setTimeout(() => child.kill("SIGKILL"), 30000);

    await desktop.close();

    assert.equal(child.exitCode, 0);
  }
});
