import { execFileSync } from "node:child_process";
import { copyFile, cp, mkdir, rm } from "node:fs/promises";
import { resolve } from "node:path";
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
  const modules = ["profile.js", "postgres.js", "postgres-owner.js", "ports.js", "settings.js"];
  for (const file of ["main.cjs", "backend.js", ...modules, "package.json"]) {
    await copyFile(resolve("desktop", file), resolve(app, file));
  }

  await copyFile("assets/logo-square.png", resolve(resources, "icon.png"));

  buildBackend({ platform, arch, resources });
  await cp("frontend/dist", resolve(resources, "ui/build"), { recursive: true });
  await cp(`temp/desktop-tools/${tools}/bundle`, resources, { recursive: true });
  console.log(output);
}
