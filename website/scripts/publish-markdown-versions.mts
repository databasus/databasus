import { readdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";

import { NodeHtmlMarkdown, type TranslatorConfigFactory } from "node-html-markdown";
import { parse, type HTMLElement } from "node-html-parser";

const SITE_URL = "https://databasus.com";
const OUTPUT_DIRECTORY = path.resolve(import.meta.dirname, "..", "out");
const PAGE_FILE_NAME = "index.html";
const MARKDOWN_FILE_NAME = "index.md";

const WIDE_SCREEN_DISPLAY_CLASS =
  /^(sm|md|lg|xl|2xl):(block|flex|grid|inline|inline-block|inline-flex|table)$/;

// The converter's own link translator percent-encodes "_" and "*" in URLs, which breaks copying them.
const verbatimLinkTranslator: TranslatorConfigFactory = ({ node, visitor }) => {
  const href = node.getAttribute("href");

  if (!href) {
    return {};
  }

  const destination = href.replaceAll("(", "%28").replaceAll(")", "%29");

  return {
    childTranslators: visitor.instance.aTagTranslators,
    prefix: "[",
    postfix: `](${destination})`,
    postprocess: ({ content }) => content.replace(/(?:\r?\n)+/g, " "),
  };
};

const markdownConverter = new NodeHtmlMarkdown(
  {
    bulletMarker: "-",
    ignore: ["button", "dialog", "fieldset", "script", "style", "svg", "noscript", "template"],
  },
  { a: verbatimLinkTranslator },
);

markdownConverter.tableCellTranslators.set("a", verbatimLinkTranslator);
markdownConverter.tableCellTranslators.set("code", markdownConverter.translators.get("code"));

async function listPagePaths(): Promise<string[]> {
  const entries = await readdir(OUTPUT_DIRECTORY, { recursive: true });

  return entries
    .filter((entry) => path.basename(entry) === PAGE_FILE_NAME)
    .map((entry) => path.join(OUTPUT_DIRECTORY, entry))
    .sort();
}

function getPageUrl(pagePath: string): string {
  const pageDirectory = path.relative(OUTPUT_DIRECTORY, path.dirname(pagePath));

  if (pageDirectory === "") {
    return `${SITE_URL}/`;
  }

  return `${SITE_URL}/${pageDirectory.split(path.sep).join("/")}/`;
}

function makeUrlsAbsolute(main: HTMLElement, pageUrl: string): void {
  for (const [attribute, selector] of [
    ["href", "[href]"],
    ["src", "[src]"],
  ] as const) {
    for (const element of main.querySelectorAll(selector)) {
      const url = element.getAttribute(attribute) ?? "";

      if (url.startsWith("/") && !url.startsWith("//")) {
        element.setAttribute(attribute, `${SITE_URL}${url}`);
      } else if (url.startsWith("#")) {
        element.setAttribute(attribute, `${pageUrl}${url}`);
      }
    }
  }
}

// The Markdown follows the narrow layout: a block shown only from a breakpoint up
// repeats a block the narrow layout places elsewhere, as the home page's Security card does.
function removeWideScreenOnlyBlocks(main: HTMLElement): void {
  for (const element of main.querySelectorAll("[class]")) {
    const classNames = element.classList.value;

    if (
      classNames.includes("hidden") &&
      classNames.some((className) => WIDE_SCREEN_DISPLAY_CLASS.test(className))
    ) {
      element.remove();
    }
  }
}

function buildFrontMatter(title: string, description: string, pageUrl: string): string {
  return [
    "---",
    `title: ${JSON.stringify(title)}`,
    `description: ${JSON.stringify(description)}`,
    `url: ${pageUrl}`,
    "---",
  ].join("\n");
}

function insertMarkdownLink(html: string, markdownUrl: string): string {
  const markdownLink = `<link rel="alternate" type="text/markdown" href="${markdownUrl}"/>`;

  if (html.includes(markdownLink)) {
    return html;
  }

  return html.replace("</head>", `${markdownLink}</head>`);
}

async function publishMarkdownVersion(
  pagePath: string,
  problems: string[],
): Promise<string | null> {
  const html = await readFile(pagePath, "utf8");
  const document = parse(html);
  const mains = document.querySelectorAll("main");

  if (mains.length === 0) {
    return null;
  }

  const relativePagePath = path.relative(OUTPUT_DIRECTORY, pagePath);

  if (mains.length !== 1) {
    problems.push(`${relativePagePath}: ${mains.length} <main> elements, expected one`);
    return null;
  }

  const main = mains[0];
  const headingCount = main.querySelectorAll("h1").length;

  if (headingCount !== 1) {
    problems.push(`${relativePagePath}: <main> holds ${headingCount} <h1> elements, expected one`);
    return null;
  }

  const pageUrl = getPageUrl(pagePath);
  const canonicalUrl = document.querySelector('head link[rel="canonical"]')?.getAttribute("href");

  if (canonicalUrl !== pageUrl) {
    problems.push(
      `${relativePagePath}: canonical URL ${canonicalUrl ?? "is missing"}, expected ${pageUrl}`,
    );
    return null;
  }

  const title = document.querySelector("head title")?.text.trim() ?? "";
  const description =
    document.querySelector('head meta[name="description"]')?.getAttribute("content") ?? "";

  removeWideScreenOnlyBlocks(main);
  main.querySelector("[data-installation-picker]")?.remove();
  makeUrlsAbsolute(main, pageUrl);

  const frontMatter = buildFrontMatter(title, description, pageUrl);
  const body = markdownConverter.translate(main.innerHTML).trim();
  const markdown = `${frontMatter}\n\n${body}\n`;
  const markdownPath = path.join(path.dirname(pagePath), MARKDOWN_FILE_NAME);
  const markdownUrl = `${pageUrl}${MARKDOWN_FILE_NAME}`;

  await writeFile(markdownPath, markdown);
  await writeFile(pagePath, insertMarkdownLink(html, markdownUrl));

  return markdownUrl;
}

async function findSitemapPagesWithoutMarkdown(
  publishedMarkdownUrls: Set<string>,
): Promise<string[]> {
  const sitemap = await readFile(path.join(OUTPUT_DIRECTORY, "sitemap.xml"), "utf8");
  const sitemapPageUrls = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => match[1]);

  return sitemapPageUrls
    .filter((pageUrl) => !publishedMarkdownUrls.has(`${pageUrl}${MARKDOWN_FILE_NAME}`))
    .map((pageUrl) => `${pageUrl}: listed in the sitemap but has no Markdown version`);
}

const problems: string[] = [];
const publishedMarkdownUrls = new Set<string>();

for (const pagePath of await listPagePaths()) {
  const markdownUrl = await publishMarkdownVersion(pagePath, problems);

  if (markdownUrl) {
    publishedMarkdownUrls.add(markdownUrl);
  }
}

problems.push(...(await findSitemapPagesWithoutMarkdown(publishedMarkdownUrls)));

if (problems.length > 0) {
  console.error(
    `Markdown versions failed:\n${problems.map((problem) => `- ${problem}`).join("\n")}`,
  );
  process.exit(1);
}

console.log(`Published ${publishedMarkdownUrls.size} Markdown versions`);
