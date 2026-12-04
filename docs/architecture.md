# Architecture

`cmd/sush` is a thin CLI around `internal/site`. A build is one function,
`site.Build`, and runs in well under a second.

## A build, step by step

1. **Load data**: `data/*.yaml` (`config.go`).
2. **Load content**: `content/pages/*.md` and `content/log/*.md`: YAML front
   matter plus a markdown body (`content.go`). Drafts are skipped unless `-drafts`.
3. **Load live data** (`github.go`): one GitHub GraphQL query for repo counts,
   the contribution calendar, and the curated projects' URLs and descriptions,
   plus each mirror's "last updated" from the GitLab/Bitbucket APIs. The result
   is cached in `.cache/live.json`. If the network or a token is missing, the
   cache is used instead, so **a failed fetch can never turn a number into 0**.
   That was exactly how the old site broke.
4. **Prepare assets**: `assets/style.css` is minified; `assets/site.js` is used
   as-is (readable in view-source on purpose). SHA-256 hashes of both go into the
   Content-Security-Policy. SVGs in `assets/icons` and `assets/clients` are
   cleaned up and inlined where used.
5. **Render**: markdown → HTML (goldmark: GFM tables, smart quotes, heading IDs,
   raw HTML allowed), then **markers** are replaced (below), then
   `templates/base.html` wraps the page. Each page's footer states its own final
   size, computed after rendering (`stampWeight`).
6. **Text twins**: every page whose URL ends in `/` also gets an `index.txt`,
   rendered from the markdown with ANSI colour. That's what `curl sush.us` returns.
7. **Extras** (`extras.go`): Atom feed, `sitemap.xml`, RFC 9116 `security.txt`
   (Expires six months ahead, refreshed by the daily rebuild), `humans.txt`,
   `llms.txt`, and `manifest.txt` (SHA-256 of every file, optionally GPG-signed).
8. **Swap**: everything is written to `public.next/`, then renamed over
   `public/`. nginx never serves a half-written site.

## Markers

Content stays plain markdown. Where a page needs data, it says so with an HTML
comment, which markdown previews and GitHub ignore:

| Marker | Renders |
|---|---|
| `<!--@since:dev-->` | years since `since.dev` in site.yaml (or a literal year: `<!--@since:2005-->`) |
| `<!--@repos-->` | "199 repositories, 142 of them public" |
| `<!--@repos:public-->` / `<!--@repos:total-->` | just the number |
| `<!--@contributions-->` | contributions in the last year |
| `<!--@posts:5-->` | the five newest posts |
| `<!--@archive-->` | every post, grouped by year |
| `<!--@skills-->` | data/skills.yaml, with the legacy "why?" popover |
| `<!--@clients-->` | data/clients.yaml logo wall |
| `<!--@projects-->` | data/projects.yaml cards, enriched from GitHub |
| `<!--@mirrors-->` | data/mirrors.yaml cards with last-updated dates |
| `<!--@calendar-->` | the contribution calendar (inline SVG) |
| `<!--@contact-->` | contact list from site.yaml, plus the PGP fingerprint |
| `<!--@sitemap-->` | every page and post |
| `<!--@youtube:ID-->` | a link to a YouTube video (deliberately not an embed) |

Markers live in `newMarkers()` in `build.go`; the HTML for each is a
`{{define}}` in `templates/partials.html`. An unknown marker fails the build.

## Light and dark

All colours are custom properties defined with `light-dark()`, so the page
follows the OS through `color-scheme`. `site.js` adds a button (hidden without
JS) that sets `data-theme` on `<html>`, which flips `color-scheme`, and stores
the choice in `localStorage`. Picking whatever the OS already says removes the
override, so the page goes back to following the OS.

## Content-Security-Policy

```
default-src 'none'; style-src 'sha256-…'; script-src 'sha256-…';
img-src 'self' data:; media-src 'self'; base-uri 'none'; form-action 'none'
```

Only the exact inline `<style>` and `<script>` from this build may run, and
nothing loads from another origin. Consequences:

- No `style=""` attributes anywhere. The SVG loader strips them.
- YouTube videos are links, not iframes.
- Changing `style.css` or `site.js` changes the hashes automatically.

## Dependencies

`github.com/yuin/goldmark` (markdown) and `gopkg.in/yaml.v3`. Nothing else.
