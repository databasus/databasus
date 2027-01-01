"use client";

import type { Locale } from "@/app/i18n";
import { CopyButton } from "./CopyButton";
import { getAiInstallationDescription } from "./InstallationComponent";
import { getAiInstallationPrompt } from "./serverInstallations";

export function AiInstallationPrompt({ lang }: { lang: Locale | "en" }) {
  const prompt = getAiInstallationPrompt();

  return (
    <>
      <p>{getAiInstallationDescription(lang)}</p>
      <div className="relative my-6">
        <pre>
          <code className="pt-7! whitespace-pre-wrap! wrap-anywhere!">{prompt}</code>
        </pre>
        <CopyButton text={prompt} lang={lang} className="absolute top-2 right-2" />
      </div>
    </>
  );
}
