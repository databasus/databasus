export const systems = [
  {
    name: "Windows",
    icon: "windows",
    format: "exe",
    pattern: /Windows NT|Win32|Win64/i,
  },
  { name: "Ubuntu", icon: "ubuntu", format: "deb", pattern: /Ubuntu/i },
  { name: "Debian", icon: "debian", format: "deb", pattern: /Debian/i },
  { name: "Fedora", icon: "fedora", format: "rpm", pattern: /Fedora/i },
  {
    name: "Arch Linux",
    icon: "arch",
    format: "pkg.tar.zst",
    pattern: /\bArch(?: Linux)?\b/i,
  },
  {
    name: "Rocky Linux",
    icon: "rocky",
    format: "rpm",
    pattern: /Rocky Linux/i,
  },
  { name: "AlmaLinux", icon: "alma", format: "rpm", pattern: /AlmaLinux/i },
  { name: "CentOS", icon: "centos", format: "rpm", pattern: /CentOS/i },
  { name: "openSUSE", icon: "opensuse", format: "rpm", pattern: /openSUSE/i },
] as const;

export type DesktopSystem = (typeof systems)[number];
export type Architecture = "x64" | "ARM64";

export function getArchitectures(format?: DesktopSystem["format"]): Architecture[] {
  return format === "exe" || format === "pkg.tar.zst" ? ["x64"] : ["x64", "ARM64"];
}

export function getInstallerName({
  version,
  format,
  architecture,
}: {
  version: string;
  format: DesktopSystem["format"];
  architecture: Architecture;
}) {
  if (format === "exe") return `Databasus-${version}-x64.exe`;

  const suffix = architecture === "ARM64" ? "arm64" : "amd64";
  return `databasus-desktop_${version}_${suffix}.${format}`;
}
