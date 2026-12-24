import { getArchitectures, getInstallerName, systems } from "./desktopInstallers";

export const RELEASES_URL = "https://github.com/databasus/databasus/releases";

export type InstallationReleases = {
  serverVersions: string[];
  desktopVersions: string[];
};

export const emptyReleases: InstallationReleases = { serverVersions: [], desktopVersions: [] };

function getStableRelease(release: unknown) {
  if (!release || typeof release !== "object") return null;

  const { tag_name: tag, draft, prerelease, assets } = release as Record<string, unknown>;

  if (draft || prerelease || typeof tag !== "string" || !/^v\d+\.\d+\.\d+$/.test(tag)) {
    return null;
  }

  return { version: tag.slice(1), assets: Array.isArray(assets) ? assets : [] };
}

function hasDesktopInstallers({ version, assets }: { version: string; assets: unknown[] }) {
  const names = new Set(assets.map((asset) => (asset as { name?: unknown } | null)?.name));

  return systems.every(({ format }) =>
    getArchitectures(format).every((architecture) =>
      names.has(getInstallerName({ version, format, architecture })),
    ),
  );
}

export async function fetchInstallationReleases(
  signal: AbortSignal,
): Promise<InstallationReleases> {
  const response = await fetch("https://api.github.com/repos/databasus/databasus/releases", {
    signal,
  });
  if (!response.ok) return emptyReleases;

  const releases: unknown = await response.json();
  if (!Array.isArray(releases)) return emptyReleases;

  const stable = releases.map(getStableRelease).filter((release) => release !== null);

  return {
    serverVersions: stable.map(({ version }) => version),
    desktopVersions: stable.filter(hasDesktopInstallers).map(({ version }) => version),
  };
}
