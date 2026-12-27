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

### Requirement: Installation skill before a server is available

The website SHALL publish a standalone, handwritten English Agent Skill at `https://databasus.com/SKILL.MD`, also available on GitHub, and link to it near the top of `llms.txt`. Its name and description SHALL identify installation and recovery. It SHALL link to the installation guide, explain how to start when the original server is gone and direct agents to the installed server's `/SKILL.MD` once available.

#### Scenario: A user asks for installation

- **WHEN** the user has not specified a host
- **THEN** the guide tells the agent to ask first for a VPS or another always-on remote machine
- **AND** it recommends Docker Compose with persistent data, Docker starting at boot and the container restarting after a reboot

#### Scenario: No always-on server is available

- **WHEN** the user has no such server
- **THEN** the guide recommends Desktop on a supported personal computer and says to keep it awake for scheduled backups

#### Scenario: The original server is gone

- **WHEN** root admin needs to recover Databasus before the instance guide is reachable
- **THEN** the guide directs the agent to recover with the Databasus backup and separately saved master key before configuring any new backups

### Requirement: Initial access without exposing credentials

The installation skill SHALL tell the agent to issue a token immediately after account creation, save it in the user's credential manager and report where it was saved. It SHALL recommend revocation only when the token is no longer needed and a password change after sign-in.

#### Scenario: The user signs in for the first time

- **WHEN** the agent has generated a sign-in password
- **THEN** it gives the user their sign-in URL, email and generated password

#### Scenario: The user returns for another task

- **WHEN** the user asks the agent to work on the same instance again
- **THEN** the agent reuses the user's saved token or replaces a lost token for their signed-in account using only the token command

#### Scenario: A new server has no root admin

- **WHEN** an agent follows the Docker instructions with the intended root admin's email
- **THEN** the guide uses a single `docker compose up -d` and directs the agent to create the account as soon as the server is ready
- **AND** the agent immediately issues a token for the newly created first account
- **AND** it gives separate `--create-user --role=admin` and `--create-api-token` commands using `--email` with a short comment above each command
- **AND** the guide directs authenticated requests only to the intended Databasus instance
- **AND** it shows how to reach sign-in, the instance skill, interactive docs, OpenAPI and the API after issuing the token
