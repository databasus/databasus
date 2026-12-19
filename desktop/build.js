import { fileURLToPath } from "node:url";
import { execFileSync } from "node:child_process";
import { copyFile, cp, mkdir, rm, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { extract } from "@electron-internal/extract-zip";
import { downloadArtifact } from "@electron/get";
import checksums from "electron/checksums.json" with { type: "json" };
import electron from "electron/package.json" with { type: "json" };

const targets = [
  { platform: "linux", arch: "x64", tools: "x64" },
  { platform: "linux", arch: "arm64", tools: "arm" },
  { platform: "win32", arch: "x64", tools: "windows-x64" },
];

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

for (const { platform, arch, tools } of targets) {
  const output = resolve(`temp/desktop/${platform}-${arch}`);
  const resources = resolve(output, "resources");
  const app = resolve(resources, "app");

  const archive = await downloadArtifact({
    artifactName: "electron",
    version: electron.version,
    platform,
    arch,
    checksums,
  });

  await rm(output, { recursive: true, force: true });
  await extract(archive, { dir: output });

  await mkdir(app);
  await copyFile("desktop/package.json", join(app, "package.json"));
  await cp("desktop/src", join(app, "src"), { recursive: true });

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
  await cp("frontend/dist", ui, { recursive: true });
  await writeFile(resolve(ui, "runtime-config.js"), "window.__RUNTIME_CONFIG__ = {};\n");

  await cp(`temp/desktop-tools/${tools}/bundle`, resources, { recursive: true });
  console.log(output);
}
