import { Fragment, useState } from "react";
import { getLocalizedHref, type Locale } from "@/app/i18n";
import { CopyCommand } from "./CopyCommand";
import { InstallationHeader } from "./InstallationHeader";
import { InstallationTile } from "./InstallationTile";
import type { InstallationTexts } from "./InstallationComponent";
import { getInstallationMethods, type InstallMethod, methods } from "./serverInstallations";
import { InstallIcon } from "./InstallIcon";

type ServerProps = {
  texts: InstallationTexts;
  lang: Locale | "en";
  versions: string[];
  isGuide: boolean;
};

export function ServerInstallation({ texts, lang, versions, isGuide }: ServerProps) {
  const [selectedMethod, setSelectedMethod] = useState<InstallMethod>(methods[0]);
  const [selectedVariant, setSelectedVariant] = useState(0);
  const [selectedVersion, setSelectedVersion] = useState("latest");

  const installations = getInstallationMethods(texts, selectedVersion);
  const installation = installations[selectedMethod];
  const code =
    typeof installation.code === "string"
      ? installation.code
      : installation.code[selectedVariant].code;

  const guidePath = isGuide ? "" : getLocalizedHref(lang, "installation");
  const guideAnchor =
    selectedMethod === "AI" ? "#option-5-ai" : isGuide ? "#server-installation" : "";

  return (
    <div className="@container/panel flex min-w-0 flex-col gap-5 self-stretch border-b border-white/10 p-4 @[660px]:border-r @[660px]:border-b-0 @[950px]:p-7 @[1100px]:p-8">
      <InstallationHeader
        target="servers"
        texts={texts}
        versions={versions}
        version={selectedVersion}
        onVersionChange={setSelectedVersion}
      />
      <div className="flex flex-1 flex-col gap-5">
        <div className="min-w-0">
          <div className="flex flex-wrap gap-2 *:flex-[1_1_28%] @[390px]/panel:grid @[390px]/panel:grid-cols-5 @[470px]/panel:gap-3">
            {methods.map((method) => (
              <InstallationTile
                key={method}
                icon={installations[method].icon}
                label={installations[method].label}
                isSelected={selectedMethod === method}
                onSelect={() => {
                  setSelectedMethod(method);
                  setSelectedVariant(0);
                }}
              />
            ))}
          </div>
          <p className="mt-5 text-[15px] leading-relaxed text-[#b3bac6] @[480px]/panel:text-base">
            {installation.description}
          </p>
        </div>
        <div className="min-w-0 flex-1 rounded-xl bg-[#090b0f]">
          <div className="flex flex-wrap items-center gap-1 border-b border-white/8 px-2 py-2">
            {typeof installation.code === "string" ? (
              <span className="px-2 font-mono text-sm text-gray-400">{installation.codeLabel}</span>
            ) : (
              installation.code.map((variant, index) => (
                <button
                  key={variant.label}
                  aria-pressed={selectedVariant === index}
                  onClick={() => setSelectedVariant(index)}
                  className="cursor-pointer rounded-md px-1.5 py-1.5 text-sm font-medium text-gray-400 hover:text-white aria-pressed:bg-white/10 aria-pressed:text-white @[480px]/panel:px-2.5"
                >
                  {variant.label}
                </button>
              ))
            )}
            <CopyCommand key={code} code={code} texts={texts} lang={lang} />
          </div>
          <pre className="px-4 py-3 font-mono text-[13px] leading-5 whitespace-pre-wrap wrap-anywhere text-gray-200 @[480px]/panel:text-sm">
            <code>
              {code.split(/(?<=\/)(?=\w)/).map((part, index) => (
                <Fragment key={index}>
                  {index > 0 && <wbr />}
                  {part}
                </Fragment>
              ))}
            </code>
          </pre>
        </div>
        <a
          href={`${guidePath}${guideAnchor}`}
          className="flex w-fit items-center gap-1 text-sm font-medium text-blue-400 transition-colors hover:text-blue-300"
        >
          {texts.readMore}
          <InstallIcon name="arrow" size={16} />
        </a>
      </div>
    </div>
  );
}
