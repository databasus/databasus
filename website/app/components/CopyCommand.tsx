import { useEffect, useState } from "react";
import type { Locale } from "@/app/i18n";
import { COPY_LABELS } from "./copyLabels";
import type { InstallationTexts } from "./InstallationComponent";
import { InstallIcon } from "./InstallIcon";

type CopyCommandProps = { code: string; texts: InstallationTexts; lang: Locale | "en" };

export function CopyCommand({ code, texts, lang }: CopyCommandProps) {
  const [status, setStatus] = useState<"idle" | "copied" | "failed">("idle");

  useEffect(() => {
    if (status === "idle") return;

    const timer = setTimeout(() => setStatus("idle"), 3000);
    return () => clearTimeout(timer);
  }, [status]);

  async function copyCommand() {
    try {
      await navigator.clipboard.writeText(code);
      setStatus("copied");
    } catch {
      setStatus("failed");
    }
  }

  return (
    <button
      onClick={copyCommand}
      aria-live="polite"
      className="ml-auto flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm font-medium text-blue-300 hover:bg-blue-500/10"
    >
      <InstallIcon name={status === "copied" ? "check" : "copy"} size={16} />
      <span className={status === "failed" ? "" : "@max-[480px]/panel:sr-only"}>
        {status === "failed"
          ? texts.copyFailed
          : status === "copied"
            ? COPY_LABELS[lang].copied
            : COPY_LABELS[lang].copy}
      </span>
    </button>
  );
}
