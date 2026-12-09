# Design

## Context

See proposal.md, Why. The constraints that shape the approach:

- The website is a Next.js 16 static export (`output: "export"`, `trailingSlash: true`) in `website/next.config.ts`. GitHub Pages serves `website/out` as it is, with no server code and no custom response headers. `.github/workflows/deploy-website.yml` runs `pnpm build` and uploads `out/`.
- GitHub Pages picks the `Content-Type` from the file extension through the mime-db database, which maps `.md` to `text/markdown`. No GitHub Pages site serving a raw `.md` file was found to confirm the exact header, so the check after the first deployment confirms it (see Migration Plan).
- `out/` holds 195 `index.html` files. The 184 content pages each have exactly one `<main>`. The 11 others have none: the 404 and not-found pages, and the redirect pages `blog`, `discord`, `cloudflare-r2-storage`, `notifier-slack`, `notifier-teams` and the four `postgresus-vs-*` pages.
- On the four landing pages `<main>` wraps only the hero. In `website/app/(en)/page.tsx:301-390` it closes before the sections at `:393` to `:1748`, and the footer follows at `:1750`. `mysql-backup/page.tsx:167-248`, `mongodb-backup/page.tsx:165-246`, `sqlite-backup/page.tsx:167-249` and every `app/[lang]/.../content/<locale>.tsx` copy of these four pages have the same shape. The documentation pages already wrap their article in `<main>`, with the navigation and the sidebars outside it.
- The pages link to one another with plain `<a>` elements, not `next/link`, so every navigation loads a whole HTML document. No client-side navigation reuses a `<head>`.
- Code blocks carry a "Copy" `<button>` inside `<main>`; the installation page alone has 16.
- `website/app/robots.ts` builds `robots.txt` through `MetadataRoute.Robots`, which has no field for a custom directive such as `Content-Signal`.
- `website/public/llms.txt` is a hand-written file whose links target HTML URLs, some with section anchors.
- The website has no test runner. `website/AGENTS.md`, Verification, lists the build, lint and output checks.

The change answers to the root `AGENTS.md` and to `website/AGENTS.md`: its sync rule for translated pages, its rule that head markup lives in `SiteDocument`, and its Verification section. `docs/architecture.md` does not describe the website, so it does not change.

## Goals / Non-Goals

**Goals:**

- One build step produces both the Markdown version of a page and the `<link>` that points to it, so neither can exist without the other.
- The build fails when a page the sitemap lists ends up without a Markdown version.

**Non-Goals:**

- Hand-tuning the Markdown of individual pages. The conversion has one set of rules for every page.
- Changing the visible layout of any page. Moving the landing sections into `<main>` is a markup change only; see Risks for how the layout is compared.

## Decisions

### 1. Convert the built HTML after `next build`

A script, `website/scripts/publish-markdown-versions.mts`, runs as the `postbuild` script of `website/package.json`, so `pnpm build` runs it locally and in CI alike. Node 24, pinned in `mise.toml`, runs the TypeScript file directly. The `.mts` extension makes it an ES module, because `website/package.json` declares no module type. The script walks `out/`, and for each `index.html` with a `<main>` it writes `index.md` next to it.

Rejected alternatives:

- **Hand-written or separately sourced Markdown.** A second copy of every page in seven languages drifts from the HTML, as `llms.txt` already has to be kept in step by hand.
- **Rendering Markdown from the React page components.** The pages are JSX with Tailwind markup and no content model. Extracting content from them means a second renderer for every component the pages use.
- **A Next.js route per page that returns Markdown.** A static export still has to produce the text from somewhere, which brings back one of the two options above.

### 2. The page's `<main>` is the content, and the landing pages are fixed to match

The script converts only the `<main>` element, which keeps the navigation, the sidebars and the footer out of the Markdown without a list of things to cut. To make that true for the landing pages, their hero's `<main>` becomes a `<section>` with the same classes, and one `<main>` without classes wraps the hero and every following section, ending before the footer. The change is the same in the English page and all six copies, as the sync rule requires.

Rejected alternatives:

- **Converting `<body>` minus the header, `nav`, `aside` and footer.** It depends on every page keeping those landmarks, and it leaves the landing pages with a `<main>` that misreports their content to screen readers.
- **Marking content with a custom attribute.** It adds a second convention for what HTML already expresses.

### 3. Conversion rules

- **Library.** `node-html-markdown` converts the HTML. It renders GitHub-flavored tables and fenced code blocks and has no DOM dependency. Its parser, `node-html-parser`, becomes a direct development dependency because the script also reads `<head>` and edits the HTML. The versions are `node-html-markdown` 2.0.0, published on 14 November 2025, and `node-html-parser` 6.1.13, published on 29 March 2024, the parser version the converter itself depends on, so the tree holds one copy of it. Rejected: `turndown`, which needs a DOM implementation and a separate GFM plugin for tables. Rejected: `unified` with `rehype-remark`, which adds a dozen packages for the same output.
- **Removed before conversion:** `<button>`, `<script>`, `<style>`, `<svg>`, `<noscript>` and `<template>` elements. The buttons are copy and play controls whose labels mean nothing in text.
- **Narrow layout.** Elements with the `hidden` class plus a breakpoint display class such as `lg:block` are removed. Such a block appears only on wide screens and repeats content that the narrow layout shows elsewhere: the home page and the three database landing pages render their Security card twice for this reason. The Markdown follows the narrow layout, so each block appears once, in the order a phone reader sees it.
- **Verbatim code and URLs.** The converter's own link translator percent-encodes `_` and `*` in link targets, and its table cells drop `<code>`. The script replaces the link translator with one that encodes only parentheses, and lets table cells use the ordinary code translator, so variable names and URLs can be copied as they are.
- **Links and images.** Root-relative `href` and `src` values become absolute `https://databasus.com/...` URLs, so links work wherever the Markdown is read. Links keep pointing at HTML pages, because those are the canonical URLs.
- **Front matter.** The file starts with a YAML block, the only text in it that the page does not show, holding `title` from `<title>`, `description` from the description meta tag and `url` from the canonical link. GitHub Pages cannot send `Link: rel="canonical"` with the Markdown, so the `url` field names the HTML page instead.
- **Code.** The text of `<pre>` blocks passes through unchanged, so commands stay byte-identical.

### 4. The same script inserts the `<link>` into `<head>`

After writing `index.md`, the script inserts `<link rel="alternate" type="text/markdown" href="...">` before `</head>` of the same `index.html`. The `href` is the page's canonical URL, which always ends in a slash, followed by `index.md`: `https://databasus.com/index.md` for the home page and `https://databasus.com/ru/faq/index.md` for the Russian FAQ. A page gets the link exactly when it gets the file.

Rejected alternatives:

- **`alternates.types` in each page's metadata.** In Next.js a page's `alternates` replace the layout's, so the link would be added to the metadata of about 170 page files, and a new page without it would publish Markdown no one points to. It also cannot tell whether a Markdown version exists.
- **A client component in `SiteDocument` reading the pathname.** It renders on the redirect and not-found pages too, which have no Markdown, so it needs a list of exceptions that drifts.

`website/AGENTS.md` keeps "never duplicate head markup in a layout" and gains one line naming the post-build script as the owner of this link. Because pages load as whole documents (see Context), the inserted link never goes stale in the browser. React 19 tolerates unknown elements in `<head>` during hydration. While applying the change, the agent opens a page of each kind through the chrome-devtools MCP server and confirms that the console shows no hydration error.

### 5. The build checks itself

The script fails the build with a list of the offending paths when:

- a URL in `out/sitemap.xml` has no `index.md`;
- a `<main>` holds no `<h1>` or more than one. Today every one of the 184 holds exactly one, so a different count signals a broken page;
- a page's canonical URL differs from the URL of its location in `out/`, because the Markdown URL and the front-matter `url` are built from it.

This turns the spec's "every content page" into a check that runs on every build, without adding a test runner to the website. The sitemap is the reference because it lists the published content pages. `how-to-recover-without-databasus` is left out of the sitemap on purpose (`website/app/sitemap.ts:15`), yet it has a `<main>` and gets a Markdown version anyway.

### 6. `robots.txt` becomes a static file

`website/app/robots.ts` is deleted and `website/public/robots.txt` holds the same rules plus the content signal:

```
User-Agent: *
Allow: /
Content-Signal: search=yes, ai-input=yes, ai-train=yes

Sitemap: https://databasus.com/sitemap.xml
```

Rejected: a route handler at `app/robots.txt/route.ts` that returns the same text. It is code that builds a constant. Keeping `app/robots.ts` and appending the line after the build is rejected as a hidden second owner of the file.

### 7. `llms.txt` links switch by hand

Each link to a website page in `website/public/llms.txt` changes to the page's canonical URL followed by `index.md`, so `https://databasus.com/installation` becomes `https://databasus.com/installation/index.md`, and `https://databasus.com` and `https://databasus.com/#files-backup` become `https://databasus.com/index.md`. Section anchors are dropped, because Markdown headings have no stable ids. Links to GitHub and Telegram stay as they are. Generating `llms.txt` is out of scope, because its text is curated rather than derived from the pages.

## Risks / Trade-offs

- [GitHub Pages serves `.md` with a different `Content-Type`] → The check after the first deployment reads the header (see Migration Plan). If it is wrong, the files still help agents that request them by name, and the fix is a host change that is out of scope.
- [A future page puts content outside `<main>`] → The heading check catches a `<main>` that lost its title, but not a section left out of it. The `website/AGENTS.md` line about `<main>` states the rule for page authors.
- [The conversion renders a component badly, for example a comparison table built from `<div>` elements] → Task 2.4 reviews the Markdown of one page of each kind. A component that converts badly is fixed in its markup when that is cheap, or accepted as plain text.
- [Wrapping the landing sections in `<main>` shifts their layout] → `<main>` without classes is a block element that adds no spacing. While applying the change, the agent compares screenshots of the landing pages before and after in the browser.
- [`ai-train=yes` lets model training use the site] → It is a deliberate policy choice for an open-source product. Changing it is a one-line edit of `robots.txt`.

## Migration Plan

No data or configuration migrates. The next deployment of the website publishes the Markdown versions and the new `robots.txt`. Rolling back is a revert of the change and a redeploy.

After that deployment, a person confirms the result on the live site:

```
curl -sI https://databasus.com/faq/index.md        # 200, text/markdown
curl -s https://databasus.com/ | grep text/markdown # the alternate link
curl -s https://databasus.com/robots.txt            # the Content-Signal line
```

The build output already proves that the files exist where the spec says and carry the `.md` extension. Only the `Content-Type` and the 404 of a missing file depend on the host, so this check is evidence after deployment rather than a task. The agent-visibility scan should then report 8 of 10, with only content negotiation and the `Link` header failing.
