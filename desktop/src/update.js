import * as fs from "node:fs";
import { join } from "node:path";
import { pipeline } from "node:stream/promises";
import { hasSafeFile, prepareDirectory } from "./profile.js";

const repository = "databasus/databasus";
const releaseUrl = `https://api.github.com/repos/${repository}/releases/latest`;
const installerPattern =
  /^(Databasus-\d+\.\d+\.\d+-x64\.exe|databasus-desktop_\d+\.\d+\.\d+_(amd64|arm64)\.(deb|rpm|pkg\.tar\.zst))(\.part)?$/;

export function registerUpdateActions(page, origin, updater) {
  page.ipc.on("update-action", (event, request) => {
    if (event.senderFrame !== page.mainFrame || !page.getURL().startsWith(origin + "/")) return;

    return updater.activate(request);
  });
}

function getInstallerName({ version, method, platform, arch }) {
  if (platform === "win32" && arch === "x64" && method === "windows")
    return `Databasus-${version}-x64.exe`;

  if (platform !== "linux" || !["x64", "arm64"].includes(arch)) return;
  if (!["rpm", "deb"].includes(method) && !(method === "pacman" && arch === "x64")) return;

  const suffix = method === "pacman" ? "pkg.tar.zst" : method;
  return `databasus-desktop_${version}_${arch === "x64" ? "amd64" : "arm64"}.${suffix}`;
}

async function download({ version, name, size, path, progress }) {
  let url = new URL(`https://github.com/${repository}/releases/download/v${version}/${name}`);
  const signal = AbortSignal.timeout(30 * 60_000);
  for (let redirects = 0; redirects <= 3; redirects++) {
    const response = await fetch(url, { redirect: "manual", signal, credentials: "omit" });
    if (response.status === 200 && response.body) {
      let received = 0;
      await pipeline(
        response.body,
        async function* (chunks) {
          for await (const chunk of chunks) {
            received += chunk.length;
            if (received > size) throw new Error("Oversized installer");
            yield chunk;
            progress(Math.floor((received * 100) / size));
          }
        },
        fs.createWriteStream(path, { flags: "wx", mode: 0o600 }),
      );
      if (received !== size) throw new Error("Incomplete installer");
      return;
    }

    await response.body?.cancel();
    const location = response.headers.get("location");
    if (!location || ![301, 302, 303, 307, 308].includes(response.status)) break;

    url = new URL(location, url);
    if (
      url.username ||
      url.password ||
      ![
        "https://release-assets.githubusercontent.com",
        "https://objects.githubusercontent.com",
      ].includes(url.origin)
    )
      break;
  }
  throw new Error("Installer unavailable");
}

export function createUpdater({ root, build, publish, shell, exit }) {
  const directory = join(root, "updates");
  let state = null;
  let isChecking = false;
  let installer;

  function setState(next) {
    state = next;
    publish(state);
  }

  function clean(keep) {
    prepareDirectory(directory);
    for (const name of fs.readdirSync(directory)) {
      if (name === keep || !installerPattern.test(name)) continue;

      const path = join(directory, name);
      if (hasSafeFile(path)) fs.unlinkSync(path);
    }
  }

  async function check() {
    if (isChecking || state?.status === "opening") return;
    isChecking = true;

    try {
      const response = await fetch(releaseUrl, {
        redirect: "error",
        signal: AbortSignal.timeout(30000),
      });
      if (!response.ok) return;

      const release = await response.json();
      const version = /^v(\d+\.\d+\.\d+)$/.exec(release.tag_name)?.[1];
      if (!version || release.prerelease || release.draft || state?.status === "opening") return;

      if (version.localeCompare(build.version, "en", { numeric: true }) <= 0) {
        setState(null);
        clean();
        return;
      }

      const name = getInstallerName({ ...build, version });
      const assets = release.assets?.filter((asset) => asset.name === name);
      const size = assets?.[0]?.size;
      if (!name || assets?.length !== 1 || !Number.isSafeInteger(size) || size <= 0) {
        setState({ version, status: "unavailable" });
        clean();
        return;
      }

      const path = join(directory, name);
      const temporary = path + ".part";
      try {
        clean(name);
        if (!hasSafeFile(path) || fs.lstatSync(path).size !== size) {
          setState({ version, status: "downloading", percent: 0 });
          await download({
            version,
            name,
            size,
            path: temporary,
            progress(percent) {
              if (state.percent !== percent) setState({ version, status: "downloading", percent });
            },
          });
          fs.renameSync(temporary, path);
        } else if (
          state?.status === "openFailed" &&
          state.version === version &&
          installer.size === size
        ) {
          return;
        }

        installer = { path, size };
        setState({ version, status: "ready" });
      } catch {
        setState({ version, status: "unavailable" });
        prepareDirectory(directory);
        if (hasSafeFile(temporary)) fs.unlinkSync(temporary);
      }
    } catch {
      // Keep the last known release on lookup failure. The next interval retries.
    } finally {
      isChecking = false;
    }
  }

  async function activate({ action, version }) {
    if (!installer || state?.version !== version) return;

    const canReveal = action === "reveal" && state.status === "openFailed";
    if (!canReveal && !(action === "install" && state.status === "ready")) return;

    const { path, size } = installer;
    try {
      prepareDirectory(directory);
      if (!hasSafeFile(path) || fs.lstatSync(path).size !== size)
        return setState({ version, status: "unavailable" });

      if (canReveal) return shell.showItemInFolder(path);

      setState({ version, status: "opening" });
      const error = await shell.openPath(path);
      if (error === "") return exit(0);
    } catch {
      if (state.status !== "opening") return setState({ version, status: "unavailable" });
    }

    setState({ version, status: "openFailed" });
  }

  return { check, activate, getState: () => state };
}
