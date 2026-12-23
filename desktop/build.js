import { fileURLToPath } from "node:url";
import { execFileSync } from "node:child_process";
import { lstatSync } from "node:fs";
import { copyFile, cp, mkdir, rm, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { extract } from "@electron-internal/extract-zip";
import { downloadArtifact } from "@electron/get";
import checksums from "electron/checksums.json" with { type: "json" };
import electron from "electron/package.json" with { type: "json" };
import manifest from "./package.json" with { type: "json" };

const version = process.env.VITE_APP_VERSION || undefined;
const metadata = version ? { ...manifest, version, main: "version.cjs" } : manifest;

const { targets, outputRoot, uiSource, revision } = JSON.parse(process.argv[2]);

function buildBackend({ platform, arch, resources }) {
  const isWindows = platform === "win32";
  const binary = resolve(resources, isWindows ? "databasus.exe" : "databasus");

  execFileSync("go", ["build", "-mod=readonly", "-trimpath", "-o", binary, "./cmd/databasus"], {
    cwd: "backend",
    stdio: "inherit",
    env: {
      ...process.env,
      CGO_ENABLED: "0",
      GOOS: isWindows ? "windows" : "linux",
      GOARCH: arch === "x64" ? "amd64" : arch,
    },
  });
}

for (const [target, tools] of Object.entries(targets)) {
  if (!/^[a-z0-9]+-[a-z0-9]+$/.test(target) || !revision) {
    throw new Error("Missing Desktop build revision or invalid target");
  }

  const [platform, arch] = target.split("-");
  const output = resolve(outputRoot, "desktop", target);
  const resources = resolve(output, "resources");
  const app = resolve(resources, "app");

  const archive = await downloadArtifact({
    artifactName: "electron",
    version: electron.version,
    platform,
    arch,
    checksums,
  });

  const record = join(output, "build.json");
  if (lstatSync(output, { throwIfNoEntry: false })?.isDirectory()) {
    await rm(record, { force: true });
  }

  await rm(output, { recursive: true, force: true });
  await extract(archive, { dir: output });

  await mkdir(app);
  await cp("desktop/src", join(app, "src"), { recursive: true });

  await writeFile(join(app, "package.json"), JSON.stringify(metadata));
  if (version) await copyFile("desktop/version.cjs", join(app, "version.cjs"));

  if (platform === "win32") {
    const source = dirname(fileURLToPath(import.meta.resolve("koffi")));
    const binding = "win32_x64/koffi.node";
    const destination = join(app, "node_modules/koffi");
    for (const file of [
      "package.json",
      "LICENSE.txt",
      "index.cjs",
      "src/koffi/index.cjs",
      "src/koffi/src/static.cjs",
    ]) {
      await cp(join(source, file), join(destination, file));
    }

    await cp(
      join(source, "../@koromix/koffi-win32-x64", binding),
      join(destination, "build/koffi", binding),
    );
  }

  await copyFile("assets/logo-square.png", resolve(resources, "icon.png"));

  buildBackend({ platform, arch, resources });

  const ui = resolve(resources, "ui/build");
  await cp(uiSource, ui, { recursive: true });
  await writeFile(resolve(ui, "runtime-config.js"), "window.__RUNTIME_CONFIG__ = {};\n");

  await cp(resolve(outputRoot, "desktop-tools", tools, "bundle"), resources, { recursive: true });

  await writeFile(record, JSON.stringify({ target, revision, version }));
  console.log(output);
}
