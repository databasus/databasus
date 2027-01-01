import type { ReactNode } from "react";

const features = {
  ssh: {
    number: 12,
    image: "/images/index/feature-ssh.svg",
    alt: "",
    className: "md:border-r",
  },
  mcp: {
    number: 13,
    image: "/images/index/feature-agents.svg",
    alt: "Claude, Codex, OpenCode, Grok, Gemini",
    className: "lg:border-r",
  },
  desktop: {
    number: 14,
    image: "/images/index/feature-desktop.svg",
    alt: "",
    className: "md:col-span-2 lg:col-span-1",
  },
} as const;

export default function FeatureCard({
  feature,
  title,
  children,
}: {
  feature: keyof typeof features;
  title: string;
  children: ReactNode;
}) {
  const { number, image, alt, className } = features[feature];

  return (
    <div
      className={`flex flex-col border-t border-[#ffffff20] p-5 md:p-6 ${className}`}
    >
      <div className="flex items-center justify-center w-6 h-6 rounded text-sm font-semibold mb-4 border border-[#ffffff20]">
        {number}
      </div>

      <h3 className="text-lg md:text-xl 2xl:text-2xl font-bold mb-4 md:mb-5">
        {title}
      </h3>

      <p className="text-gray-400 text-sm md:text-base mb-4">{children}</p>

      <img
        src={image}
        alt={alt}
        loading="lazy"
        className="mt-auto h-11 self-start"
      />
    </div>
  );
}
