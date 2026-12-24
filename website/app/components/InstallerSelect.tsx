import { InstallIcon } from "./InstallIcon";

export function InstallerSelect({
  label,
  options,
  value,
  onChange,
}: {
  label: string;
  options: string[];
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <label className="flex min-w-0 items-center gap-2 text-sm font-medium text-gray-400">
      {label}
      <span className="relative min-w-24">
        <select
          value={value}
          onChange={(event) => onChange(event.target.value)}
          className="h-9 w-full cursor-pointer appearance-none rounded-lg border border-white/10 bg-white/5 pr-8 pl-3 text-sm text-white scheme-dark transition-colors hover:border-white/30 focus-visible:outline-2 focus-visible:outline-blue-400 [&_option]:bg-[#191c22]"
        >
          {options.map((option) => (
            <option key={option}>{option}</option>
          ))}
        </select>
        <span className="pointer-events-none absolute inset-y-0 right-3 flex items-center text-gray-400">
          <InstallIcon name="chevron" size={16} />
        </span>
      </span>
    </label>
  );
}
