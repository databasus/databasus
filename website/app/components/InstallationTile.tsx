import { InstallIcon } from "./InstallIcon";

type InstallationTileProps = {
  icon: string;
  label: string;
  isSelected: boolean;
  onSelect: () => void;
  isSquare?: boolean;
};

export function InstallationTile({
  icon,
  label,
  isSelected,
  onSelect,
  isSquare,
}: InstallationTileProps) {
  return (
    <button
      aria-pressed={isSelected}
      onClick={onSelect}
      className={`relative flex min-w-0 cursor-pointer flex-col items-center justify-center gap-2 rounded-xl bg-white/4 text-xs leading-tight font-medium text-gray-300 transition-colors duration-200 hover:bg-white/9 hover:text-white focus-visible:outline-2 focus-visible:outline-blue-300 aria-pressed:bg-blue-500/12 aria-pressed:text-white aria-pressed:ring-1 aria-pressed:ring-blue-400 @[320px]/panel:text-[13px] @[455px]/panel:text-sm ${isSquare ? "aspect-square" : "min-h-20 px-1 py-3 @[455px]/panel:min-h-24"}`}
    >
      <img
        src={`/images/installation/${icon}`}
        alt=""
        width="32"
        height="32"
        className="size-7 object-contain @[320px]/panel:size-8"
      />
      {label}
      {isSelected && (
        <span className="absolute top-1 right-1 rounded-full bg-blue-600 p-0.5">
          <InstallIcon name="check" size={13} />
        </span>
      )}
    </button>
  );
}
