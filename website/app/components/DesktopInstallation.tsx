import { useEffect, useState } from "react";
import { detectArchitecture, detectSystem } from "./desktopDetection";
import {
  type Architecture,
  type DesktopSystem,
  getArchitectures,
  getInstallerName,
  systems,
} from "./desktopInstallers";
import {
  type InstallationReleases,
  RELEASES_URL,
} from "./installationReleases";
import { InstallationHeader } from "./InstallationHeader";
import { InstallationTile } from "./InstallationTile";
import { InstallerSelect } from "./InstallerSelect";
import type { InstallationTexts } from "./InstallationComponent";
import { InstallIcon } from "./InstallIcon";

export function DesktopInstallation({
  texts,
  releases,
}: {
  texts: InstallationTexts;
  releases: InstallationReleases;
}) {
  const [detectedSystem, setDetectedSystem] =
    useState<ReturnType<typeof detectSystem>>(null);
  const [selectedSystem, setSelectedSystem] = useState<DesktopSystem>();
  const [selectedArchitecture, setSelectedArchitecture] =
    useState<Architecture>();
  const [selectedVersion, setSelectedVersion] = useState("latest");

  useEffect(() => {
    const controller = new AbortController();

    detectArchitecture().then((architecture) => {
      if (controller.signal.aborted) return;

      const requestedSystem = new URLSearchParams(window.location.search).get(
        "os",
      );
      setDetectedSystem(
        systems.find(({ icon }) => icon === requestedSystem) ?? detectSystem(),
      );
      setSelectedArchitecture((choice) => choice ?? architecture);
    });

    return () => controller.abort();
  }, []);

  const architectures = getArchitectures(selectedSystem?.format);
  const architecture =
    selectedArchitecture && architectures.includes(selectedArchitecture)
      ? selectedArchitecture
      : architectures[0];

  const version =
    selectedVersion === "latest"
      ? releases.desktopVersions[0]
      : selectedVersion;
  const installer =
    selectedSystem &&
    version &&
    getInstallerName({ version, format: selectedSystem.format, architecture });

  return (
    <div
      id="desktop-download"
      className="@container/panel flex min-w-0 scroll-mt-24 flex-col gap-5 p-4 @[950px]:p-7 @[1100px]:p-8"
    >
      <InstallationHeader
        target="desktops"
        texts={texts}
        versions={releases.desktopVersions}
        version={selectedVersion}
        onVersionChange={setSelectedVersion}
      />
      {!selectedSystem && detectedSystem && (
        <p className="text-sm text-gray-400">
          {texts.suggestedSystem.replace("{system}", detectedSystem.name)}
        </p>
      )}
      <div
        role="group"
        aria-label={texts.chooseSystem}
        className="grid grid-cols-3 gap-2 @[375px]/panel:grid-cols-5 @[470px]/panel:gap-3"
      >
        {systems.map((systemOption) => (
          <InstallationTile
            key={systemOption.name}
            icon={`${systemOption.icon}.svg`}
            label={systemOption.name}
            isSquare
            isSelected={selectedSystem === systemOption}
            onSelect={() => setSelectedSystem(systemOption)}
          />
        ))}
        <a
          href={RELEASES_URL}
          className="relative col-span-3 flex items-center justify-center gap-2 rounded-xl py-1 text-center text-sm font-medium text-blue-400 transition-colors hover:bg-white/6 hover:text-blue-300 @[375px]/panel:col-span-1 @[375px]/panel:aspect-square @[375px]/panel:flex-col @[375px]/panel:px-1 @[375px]/panel:text-xs @[375px]/panel:leading-tight @[375px]/panel:text-gray-400 @[470px]/panel:text-sm"
        >
          <span className="hidden @[375px]/panel:block">
            <InstallIcon name="releases" size={26} />
          </span>
          {texts.releases}
          <span className="@[375px]/panel:absolute @[375px]/panel:top-1.5 @[375px]/panel:right-1.5">
            <InstallIcon name="arrow" size={14} />
          </span>
        </a>
      </div>
      {selectedSystem && (
        <fieldset
          aria-label={texts.desktops}
          className="flex min-w-0 flex-col gap-5"
        >
          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-white/10 pt-5">
            <div
              className="flex items-center gap-2 text-sm text-gray-400"
              aria-live="polite"
            >
              <span className="font-medium text-white">
                {selectedSystem.name}
              </span>
              <span className="rounded-md bg-white/8 px-2 py-1 font-mono text-xs leading-none text-gray-300">
                .{selectedSystem.format}
              </span>
            </div>
            <InstallerSelect
              label={texts.architecture}
              options={architectures}
              value={architecture}
              onChange={(value) =>
                setSelectedArchitecture(value as Architecture)
              }
            />
          </div>
          <a
            href={
              installer
                ? `${RELEASES_URL}/download/v${version}/${installer}`
                : `${RELEASES_URL}/latest`
            }
            title={installer ?? undefined}
            aria-label={
              installer
                ? texts.downloadFor.replace("{system}", selectedSystem.name)
                : texts.latestRelease
            }
            className="flex min-h-11 w-full items-center justify-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-center font-medium leading-tight transition-colors hover:bg-blue-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-300"
          >
            <InstallIcon name={installer ? "download" : "arrow"} size={20} />
            {installer ? texts.download : texts.latestRelease}
          </a>
        </fieldset>
      )}
    </div>
  );
}
