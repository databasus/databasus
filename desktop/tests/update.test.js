import assert from "node:assert/strict";
import * as fs from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { runInNewContext } from "node:vm";
import { Window } from "../../frontend/node_modules/happy-dom/lib/index.js";
import { createUpdater, registerUpdateActions } from "../src/update.js";

const name = "databasus-desktop_2.10.0_amd64.deb";
const packages = [
  ["linux", "x64", "deb", name],
  ["linux", "arm64", "deb", "databasus-desktop_2.10.0_arm64.deb"],
  ["linux", "x64", "rpm", "databasus-desktop_2.10.0_amd64.rpm"],
  ["linux", "arm64", "rpm", "databasus-desktop_2.10.0_arm64.rpm"],
  ["linux", "x64", "pacman", "databasus-desktop_2.10.0_amd64.pkg.tar.zst"],
  ["win32", "x64", "windows", "Databasus-2.10.0-x64.exe"],
];
const release = {
  tag_name: "v2.10.0",
  assets: packages.map(([, , , name]) => ({ name, size: 4 })),
};
const build = { version: "2.9.0", platform: "linux", arch: "x64", method: "deb" };

test("selects the installed package format and architecture from a release", async (context) => {
  using root = fs.mkdtempDisposableSync(join(tmpdir(), "updates-"));
  const requests = context.mock.method(globalThis, "fetch", async (url) =>
    String(url).endsWith("/latest") ? Response.json(release) : new Response("abcd"),
  );

  for (const [platform, arch, method, filename] of packages) {
    const updater = createUpdater({
      build: { version: build.version, platform, arch, method },
      root: root.path,
      publish() {},
    });

    await updater.check();

    const download = new Request(...requests.mock.calls.at(-1).arguments);

    assert.equal(updater.getState().status, "ready");
    assert.equal(
      download.url,
      `https://github.com/databasus/databasus/releases/download/v2.10.0/${filename}`,
    );
  }
});

test("forwards only trusted activations from the isolated preload", (context) => {
  const window = new Window();
  context.after(() => window.happyDOM.close());

  const target = window.document.createElement("button");
  target.dataset.update = "install";
  target.dataset.version = "2.10.0";
  window.document.body.append(target);

  const clicks = [];
  const sent = [];
  const electron = {
    contextBridge: { exposeInMainWorld() {} },
    ipcRenderer: { send: (...args) => sent.push(args) },
  };

  runInNewContext(fs.readFileSync(new URL("../src/preload.cjs", import.meta.url), "utf8"), {
    require: () => electron,
    process: { argv: ["--desktop-updates"] },
    window: {
      addEventListener(type, listener) {
        if (type === "click") clicks.push(listener);
      },
    },
  });

  for (const click of clicks) click({ target, isTrusted: false });

  assert.equal(sent.length, 0);

  for (const click of clicks) click({ target, isTrusted: true });

  assert.deepEqual(structuredClone(sent), [
    ["update-action", { action: "install", version: "2.10.0" }],
  ]);
});

test("opens only the current installer once and exits only on OS acceptance", async (context) => {
  using root = fs.mkdtempDisposableSync(join(tmpdir(), "updates-"));
  const opening = Promise.withResolvers();
  const shell = {
    openPath: context.mock.fn(() => opening.promise),
    showItemInFolder: context.mock.fn(),
  };
  const exit = context.mock.fn();
  const requests = context.mock.method(globalThis, "fetch", async (url) =>
    String(url).endsWith("/latest") ? Response.json(release) : new Response("abcd"),
  );
  const updater = createUpdater({ build, root: root.path, publish() {}, shell, exit });
  const install = { action: "install", version: "2.10.0" };
  const path = join(root.path, "updates", name);
  const origin = "http://127.0.0.1";
  const handlers = new Map();
  const page = {
    mainFrame: {},
    getURL: () => origin + "/",
    ipc: { on: handlers.set.bind(handlers) },
  };
  registerUpdateActions(page, origin, updater);
  const activate = handlers.get("update-action");
  const event = { senderFrame: page.mainFrame };

  await updater.check();

  await activate({ senderFrame: {} }, install);
  page.getURL = () => origin + ".example.org/";
  await activate(event, install);
  page.getURL = () => origin + "/";
  await activate(event, { ...install, version: "2.8.0" });

  assert.equal(shell.openPath.mock.callCount(), 0);

  const pending = activate(event, install);
  await updater.activate(install);
  await updater.check();
  assert.equal(requests.mock.callCount(), 2);
  assert.equal(shell.openPath.mock.callCount(), 1);
  assert.deepEqual(shell.openPath.mock.calls[0].arguments, [path]);

  opening.resolve("No handler");
  await pending;
  await updater.check();

  assert.equal(requests.mock.callCount(), 3);
  assert.equal(
    requests.mock.calls.at(-1).arguments[0],
    "https://api.github.com/repos/databasus/databasus/releases/latest",
  );
  assert.equal(updater.getState().status, "openFailed");

  await updater.activate({ ...install, action: "reveal" });
  assert.deepEqual(shell.showItemInFolder.mock.calls[0].arguments, [path]);
  assert.equal(exit.mock.callCount(), 0);

  fs.truncateSync(path, 1);
  await updater.activate({ ...install, action: "reveal" });
  assert.equal(shell.showItemInFolder.mock.callCount(), 1);
  assert.equal(shell.openPath.mock.callCount(), 1);

  await updater.check();
  shell.openPath.mock.mockImplementation(async () => "");
  fs.truncateSync(path, 1);

  await updater.activate(install);

  assert.equal(shell.openPath.mock.callCount(), 1);
  assert.equal(exit.mock.callCount(), 0);

  await updater.check();

  assert.equal(updater.getState().status, "ready");

  const replacement = join(root.path, "replacement");
  fs.writeFileSync(replacement, "wxyz", { mode: 0o600 });
  fs.unlinkSync(path);
  fs.linkSync(replacement, path);

  await updater.activate(install);

  assert.equal(shell.openPath.mock.callCount(), 1);
  assert.equal(exit.mock.callCount(), 0);

  fs.unlinkSync(path);
  await updater.check();

  await updater.activate(install);

  assert.deepEqual(exit.mock.calls[0].arguments, [0]);
});

test("downloads once, reuses the installer and removes it after the upgrade", async (context) => {
  using root = fs.mkdtempDisposableSync(join(tmpdir(), "updates-"));
  const directory = join(root.path, "updates");
  const halfway = Promise.withResolvers();
  const stream = new TransformStream();
  const writer = stream.writable.getWriter();
  const assetUrl = "https://release-assets.githubusercontent.com/releases/installer";
  const requests = context.mock.method(globalThis, "fetch", async (url) => {
    if (String(url).endsWith("/latest")) return Response.json(release);
    if (String(url) === assetUrl) return new Response(stream.readable);
    return Response.redirect(assetUrl);
  });
  const options = {
    build,
    root: root.path,
    publish(state) {
      if (state?.percent === 50) halfway.resolve();
    },
  };
  const updater = createUpdater(options);

  const checking = updater.check();
  await writer.write(Buffer.from("ab"));
  await halfway.promise;
  await updater.check();
  assert.equal(requests.mock.callCount(), 3);

  await writer.write(Buffer.from("cd"));
  await writer.close();
  await checking;

  assert.equal(updater.getState().status, "ready");
  assert.equal(fs.readFileSync(join(directory, name), "utf8"), "abcd");

  const restarted = createUpdater(options);
  fs.writeFileSync(join(directory, "notes"), "keep");
  fs.writeFileSync(join(directory, name + ".part"), "", { mode: 0o600 });
  await restarted.check();

  assert.equal(requests.mock.callCount(), 4);
  assert.equal(restarted.getState().status, "ready");
  await createUpdater({ ...options, build: { ...build, version: "2.10.0" } }).check();
  assert.deepEqual(fs.readdirSync(directory), ["notes"]);
});

test("rejects wrong packages, unsafe redirects, short transfers and linked destinations", async (context) => {
  using root = fs.mkdtempDisposableSync(join(tmpdir(), "updates-"));
  const directory = join(root.path, "updates");
  const updater = createUpdater({ build, root: root.path, publish() {} });
  const responses = [
    Response.json({ ...release, assets: [{ name: "other.rpm", size: 4 }] }),
    Response.json(release),
    Response.redirect("https://example.org/"),
    Response.json(release),
    new Response("abc"),
    Response.json(release),
  ];
  const requests = context.mock.method(globalThis, "fetch", async () => responses.shift());

  for (const count of [1, 3, 5]) {
    await updater.check();

    assert.equal(requests.mock.callCount(), count);
    assert.equal(updater.getState().status, "unavailable");
    assert.deepEqual(fs.readdirSync(directory), []);
  }

  const download = new Request(...requests.mock.calls[2].arguments);
  assert.equal(download.redirect, "manual");
  assert.equal(
    download.url,
    `https://github.com/databasus/databasus/releases/download/v2.10.0/${name}`,
  );
  assert.ok(
    requests.mock.calls.every((call) => new URL(call.arguments[0]).hostname !== "example.org"),
  );

  const target = join(root.path, "original");
  fs.writeFileSync(target, "safe", { mode: 0o600 });
  fs.linkSync(target, join(directory, name));
  await updater.check();

  assert.equal(requests.mock.callCount(), 6);
  assert.equal(updater.getState().status, "unavailable");
  assert.equal(fs.readFileSync(target, "utf8"), "safe");
});
