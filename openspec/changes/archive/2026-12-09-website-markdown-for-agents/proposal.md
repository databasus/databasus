# Proposal

## Why

AI coding agents, Claude Code above all, read websites as Markdown when a site offers it, and they fall back to converting HTML themselves when it does not. A coding agent that researches Databasus on databasus.com today gets about 180 KB of HTML for the home page, of which about 20 KB is text, with the navigation, the footer and the styling markup mixed in. The agent-visibility scan of databasus.com scored 5 of 10 for the same reason: the site publishes no Markdown, points to none and states no AI usage policy in `robots.txt`.

The website is a static export served by GitHub Pages, which cannot pick a response by the `Accept` header or set response headers. This change does what a static site can do.

## What Changes

- Every content page of the website, in English and in each of the six translations, gets a Markdown version at the page URL plus `index.md`, for example `/faq/index.md` and `/ru/faq/index.md`. The Markdown is produced from the built HTML of the page, so it cannot drift from what browsers see.
- Every content page that has a Markdown version names it in its `<head>` with `<link rel="alternate" type="text/markdown">`.
- To make the Markdown complete, the four landing pages (home, `mysql-backup`, `mongodb-backup`, `sqlite-backup`) in all seven languages wrap their whole page content in `<main>`. Today their `<main>` holds only the hero block, and the feature, FAQ and installation sections sit outside it.
- `robots.txt` gains `Content-Signal: search=yes, ai-input=yes, ai-train=yes` inside its `User-agent: *` group, stating that search indexes, AI answers and AI training may all use the site.
- The page links in `llms.txt` point to the Markdown versions.

### Out of scope

- Content negotiation: answering `Accept: text/markdown` with Markdown at the HTML URL, and `Vary: Accept`. GitHub Pages cannot do it.
- The HTTP `Link` response header pointing to the Markdown, and the `Link: rel="canonical"` header on the Markdown response. GitHub Pages cannot set response headers.
- Putting Cloudflare or another proxy in front of the site, or moving the site to another host.
- `llms-full.txt`.
- Real per-page `lastmod` values in the sitemap. Every URL currently gets the build time.
- Markdown for pages that only redirect (`blog`, `discord`, `cloudflare-r2-storage`, `notifier-slack`, `notifier-teams`, the four `postgresus-vs-*` pages) and for the 404 page.
- Serving different content to AI user agents. Search engines treat that as cloaking.

## Capabilities

### New Capabilities

- `website-agent-access`: how the public website offers its content to AI agents and states its AI usage policy: Markdown versions of the content pages, the links that point to them and the `robots.txt` content signals.

### Modified Capabilities

None.

## Impact

- `website/`: a post-build step run by `pnpm build`, a new HTML-to-Markdown development dependency, `app/robots.ts` and `public/llms.txt`.
- The landing pages: `app/(en)/page.tsx`, `mysql-backup`, `mongodb-backup`, `sqlite-backup` and their six `content/<locale>.tsx` copies each. Their visible content and styling stay the same.
- `website/AGENTS.md`: the Structure section states that every page keeps its whole primary content in its single `<main>`, names the post-build step as the owner of the Markdown link in `<head>`, and the Verification section adds the Markdown checks.
- No change to the backend, the frontend, the API or the deploy workflow beyond what `pnpm build` already runs.

The change answers to the root `AGENTS.md` and to `website/AGENTS.md`, including its sync rule for translated pages.
