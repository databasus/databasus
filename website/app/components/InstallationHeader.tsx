import { InstallIcon } from "./InstallIcon";
import { InstallerSelect } from "./InstallerSelect";
import type { InstallationTexts } from "./InstallationComponent";

type InstallationHeaderProps = {
  target: "servers" | "desktops";
  texts: InstallationTexts;
  versions: string[];
  version: string;
  onVersionChange: (version: string) => void;
};

export function InstallationHeader({
  target,
  texts,
  versions,
  version,
  onVersionChange,
}: InstallationHeaderProps) {
  return (
    <div className="grid min-h-11 grid-cols-1 items-center gap-3 @[320px]/panel:grid-cols-[minmax(0,1fr)_auto] @[320px]/panel:min-h-14 @[420px]/panel:min-h-11">
      <h3 className="flex items-center gap-2.5 text-xl font-semibold @[420px]/panel:text-2xl">
        <span className="text-blue-400">
          <InstallIcon name={target} size={24} />
        </span>
        {texts[target]}
      </h3>
      <fieldset className="min-w-0">
        <InstallerSelect
          label={texts.version}
          options={["latest", ...versions]}
          value={version}
          onChange={onVersionChange}
        />
      </fieldset>
    </div>
  );
}
