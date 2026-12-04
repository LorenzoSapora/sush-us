# Writing content

## A new post

Create `content/log/YYYY-MM-DD-slug.md`. It will be published at `/log/slug/`.

```markdown
---
title: "Micro-optimising the Go logo"
subtitle: "Every byte counts"
description: "One sentence for search results, feeds and link previews."
date: 2026-12-03T14:00:00Z
draft: true          # remove to publish
updated: 2026-12-10  # optional; used in feeds and sitemap.xml
hattip: 'Thanks to <a href="https://example.com">someone</a>'  # optional
---

Markdown here. Raw HTML is allowed.
```

Preview with `go run ./cmd/sush serve -drafts`. Push to `master` to publish.

Files for a post go in `static/get/` (served at `/get/…`); link them with
root-relative URLs (`/get/file.png`). The feed rewrites them to absolute URLs.

## Pages

`content/pages/name.md` is published at `/name/`; `index.md` is `/`. Set `url:` to
override (the sitemap is `url: /sitemap.html`, error pages are `/err/404.html`
with `status: 404`). Pages take the same front matter as posts, minus `date`.
`hidden: true` keeps a page out of sitemaps and llms.txt.

## Data

| File | What it drives |
|---|---|
| `data/site.yaml` | Title, author, nav, social icons, contact list, PGP key, start years for `<!--@since-->` |
| `data/skills.yaml` | About → Skills. `current` groups, plus `legacy` with its "why?" text |
| `data/clients.yaml` | Portfolio logo wall. Add `assets/clients/<logo>.svg`; logos keep their colours, and black parts turn light in dark mode |
| `data/projects.yaml` | Portfolio cards. Only `repo:` is required; a blank description is filled in from GitHub |
| `data/mirrors.yaml` | /git/ mirror cards, and where each "last updated" date comes from |

## Markers

Pages pull data in with HTML comments such as `<!--@skills-->`. See the table in
[architecture.md](architecture.md#markers).

## Drafts carried over from 2018

These were unpublished on the old site and are still drafts:
acme-tiny-ssl-script, create-swap-page-file-for-linux, log-based-forms,
security-txt, the-edit-this-page-button, the-trump-twitter-problem,
doing-svgs-wrong, micro-optimising-go-logo.
