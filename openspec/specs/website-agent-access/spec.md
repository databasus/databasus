# Website Agent Access Specification

## Purpose

Lets AI agents read the public website as compact Markdown instead of full HTML pages, and states which AI uses of the site's content the project allows.

## Requirements

### Requirement: Content pages have a Markdown version

Every content page of the website, English and translated, SHALL be published with a Markdown file at the page URL followed by `index.md`. The file SHALL have the `.md` extension, which the static host maps to the `text/markdown` media type. Pages that only redirect and the not-found page SHALL have no Markdown file.

#### Scenario: The website publishes the Markdown of an English page

- **WHEN** the website is built for publishing
- **THEN** the published files include `faq/index.md` next to `faq/index.html`

#### Scenario: The website publishes the Markdown of the home page

- **WHEN** the website is built for publishing
- **THEN** the published files include `index.md` next to the home page's `index.html`, so its URL is `https://databasus.com/index.md`

#### Scenario: The website publishes the Markdown of a translated page

- **WHEN** the website is built for publishing
- **THEN** the published files include `ru/faq/index.md`, holding the Russian FAQ page in Russian

#### Scenario: A redirect page has no Markdown version

- **WHEN** the website is built for publishing
- **THEN** the published files include no `blog/index.md` and no Markdown file for the not-found page

### Requirement: Markdown matches the page's primary content

The Markdown version SHALL carry the same primary content as the HTML page: its headings, text, lists, tables, code blocks and links. It SHALL leave out the site navigation, the footer, scripts and styling. It SHALL start with a front-matter block holding the page's title, description and HTML URL. Apart from that block, it SHALL hold no text the HTML page does not show.

#### Scenario: Commands survive the conversion

- **WHEN** an agent reads the Markdown version of the installation page
- **THEN** every installation command appears in a code block, byte-identical to the command on the HTML page

#### Scenario: Landing page sections are included

- **WHEN** an agent reads the Markdown version of the home page
- **THEN** it contains the features, FAQ and installation sections, not only the opening block

#### Scenario: A block the page shows once appears once

- **WHEN** a page renders one block in two places, one for narrow screens and one for wide screens, as the home page's Security feature card does
- **THEN** the Markdown version holds that block once, where the narrow layout places it

#### Scenario: Code and URLs are copied verbatim

- **WHEN** a page shows an environment variable as code in a table cell, or links to a URL that contains `_`
- **THEN** the Markdown version shows the variable as a code span without escape characters
- **AND** the link target is the URL exactly as the page links to it

#### Scenario: Site navigation is left out

- **WHEN** an agent reads the Markdown version of any content page
- **THEN** the header navigation and the footer links are absent

#### Scenario: Links stay usable outside the site

- **WHEN** the Markdown version links to another page of the website
- **THEN** the link is an absolute `https://databasus.com/` URL

#### Scenario: The Markdown names its HTML page

- **WHEN** an agent reads the Markdown version of `https://databasus.com/faq/`
- **THEN** its front matter holds `url: https://databasus.com/faq/`
- **AND** it holds the page's `title` and `description` from the HTML `<head>`

### Requirement: Markdown stays in step with the HTML

Each Markdown version SHALL be produced from the same build as its HTML page, so a published page and its Markdown version always show the same content.

#### Scenario: A page's text changes

- **WHEN** a page's text is edited and the website is rebuilt and deployed
- **THEN** its Markdown version shows the edited text in the same deployment

#### Scenario: A content page is added

- **WHEN** a new content page is added to the website
- **THEN** its Markdown version is published with it, with no extra step for that page

### Requirement: Content pages point to their Markdown version

The `<head>` of every content page that has a Markdown version SHALL contain a `<link rel="alternate" type="text/markdown">` whose `href` is the absolute URL of that Markdown version. Pages without a Markdown version SHALL contain no such link.

#### Scenario: An agent discovers the Markdown from the HTML

- **WHEN** an agent reads the `<head>` of `https://databasus.com/ru/faq/`
- **THEN** it finds `<link rel="alternate" type="text/markdown" href="https://databasus.com/ru/faq/index.md">`

#### Scenario: Pages without Markdown have no Markdown link

- **WHEN** an agent reads the `<head>` of the not-found page or of a redirect page such as `https://databasus.com/blog/`
- **THEN** it finds no link of type `text/markdown`

### Requirement: Content pages mark their whole primary content as the main region

Every content page SHALL place all of its primary content inside its single `<main>` element, and SHALL keep the site navigation and the footer outside it.

#### Scenario: A screen reader jumps to the main content of a landing page

- **WHEN** a reader of the MongoDB backup landing page jumps to the main region
- **THEN** the region contains the opening block and every following section of the page
- **AND** it excludes the header navigation and the footer

### Requirement: robots.txt states the AI usage policy

`robots.txt` SHALL contain `Content-Signal: search=yes, ai-input=yes, ai-train=yes` inside the `User-agent: *` group, next to its `Allow` rule. The group SHALL keep allowing every path to every crawler.

#### Scenario: A crawler reads the content signals

- **WHEN** a crawler fetches `https://databasus.com/robots.txt`
- **THEN** the `User-agent: *` group contains `Allow: /` and `Content-Signal: search=yes, ai-input=yes, ai-train=yes`
- **AND** the file still names the sitemap

### Requirement: llms.txt links to Markdown versions

Each link in `llms.txt` that targets a content page of the website SHALL target that page's Markdown version. Links to sections of a page SHALL target the page's Markdown version without the section anchor.

#### Scenario: An agent follows a documentation link from llms.txt

- **WHEN** an agent follows the Installation link in `https://databasus.com/llms.txt`
- **THEN** it opens `https://databasus.com/installation/index.md`
