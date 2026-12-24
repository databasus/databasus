const paths = {
  servers:
    "M5 3h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM5 13h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2ZM7 7h.5M7 17h.5",
  desktops:
    "M4 3h16a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM12 18v4m-5 0h10",
  copy: "M9 9h12v12H9zM15 5V3H3v12h2",
  check: "m5 12 4 4L19 6",
  download: "M12 3v12m-5-5 5 5 5-5M3 16v4h18v-4",
  chevron: "m6 9 6 6 6-6",
  releases: "M3 4h18v5H3zM5 9v11h14V9M10 13h4",
  arrow: "M5 19 19 5M6 5h13v13",
};

export function InstallIcon({ name, size = 18 }: { name: keyof typeof paths; size?: number }) {
  return (
    <svg
      aria-hidden="true"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      className="shrink-0"
    >
      <path d={paths[name]} />
    </svg>
  );
}
