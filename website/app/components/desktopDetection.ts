import { type Architecture, systems } from "./desktopInstallers";

export function detectSystem() {
  const platform = `${navigator.userAgent} ${navigator.platform}`;

  if (/Android|iPhone|iPad|CrOS|Windows Phone/i.test(platform)) return null;

  return systems.find(({ pattern }) => pattern.test(platform)) ?? null;
}

export async function detectArchitecture(): Promise<Architecture> {
  const { userAgentData } = navigator as Navigator & {
    userAgentData?: {
      getHighEntropyValues(keys: string[]): Promise<{ architecture?: string; bitness?: string }>;
    };
  };

  const hints = await userAgentData
    ?.getHighEntropyValues(["architecture", "bitness"])
    .catch(() => null);
  const isArm64 = hints?.architecture === "arm" && hints.bitness === "64";

  return isArm64 || /aarch64|arm64/i.test(`${navigator.userAgent} ${navigator.platform}`)
    ? "ARM64"
    : "x64";
}
