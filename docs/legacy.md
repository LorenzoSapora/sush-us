# The Jekyll era (2017 – 2021)

A record of how sush.us worked before the 2026 rewrite: what it was, how it
was built and deployed, and why it quietly stopped updating. Everything here
is recoverable from git history; the last Jekyll commit is `af9ad25`.

## Timeline

| Date       | Event |
|------------|-------|
| 2010       | Blog starts (first post: *Value for Value*, 2010-07-01). Earlier hosting predates this repo. |
| 2017-01-21 | This repository starts (`05df716`). Static HTML in `public/`, custom error pages with console art. |
| 2017-02-13 | Inline console scripts moved to `public/err/*.js` (`b8b37b8`). |
| 2018-05-17 | Move to Jekyll; hand-written `public/` files cut, **console art removed with them** (`125a4a1`). |
| 2018-07-05 | Portfolio/git data moved out of the repo to a server-side generator (`923e439`). |
| 2018-11-29 | Last content change (`c8859bc`, security.txt signature). |
| 2020-10-21 | Dependabot bumps Jekyll 3.7.3 → 3.7.4 on GitHub, merged 2021-09-16. Never deployed. |
| 2021-01-10 | Last successful build on the server (`Last-Modified` header of the live site). |
| 2026-12-03 | Rewrite begins (this document). |

## How it was built

- **Generator:** Jekyll 3.7 (Ruby 2.3), kramdown, plugins `jekyll-feed` and
  `jekyll-html5-youtube` (Lorenzo's own plugin, converts YouTube embeds to `<object>`).
- **Output:** `public/` (`destination: public` in `_config.yml`).
- **Layouts:** `_layouts/default.html` → `page.html` / `log.html`; `category.html` unused.
- **CSS:** `_includes/css/core.css` inlined into every `<head>`; the rest
  (`languages.css`, `custom.css`, `media.css`) concatenated into `/css/styles.css`.
  `print.css` was empty. Dark mode was attempted with `@media (prefers-dark-interface)`,
  a non-standard query no browser ever shipped.
- **Posts:** `_posts/*.markdown|md`, permalink `/log/:title/`. Front matter used
  `main-title`, `sub-title`, `description`, `keywords`, `published`, plus unused
  `bitcoin` (per-post vanity donation addresses) and `hattip` fields.
- **Data:** `_data/about/skills.json`, `_data/git/remotes.json`,
  `_data/git/contributions.csv` (frozen at 2018), `_data/posts/{startrek,bdpe}.csv`
  rendered by Liquid loops inside two posts.

## How it was deployed

`.gitlab-ci.yml` on the self-hosted GitLab at **git.knowbl.co**:

1. On `dev`: `JEKYLL_ENV=dev jekyll build`, then SSH to `dev.sush.us`, `git pull`, rebuild.
2. On `master`: the same for production.

GitHub, GitLab.com and Bitbucket were push mirrors; knowbl was canonical.

## Why it stopped updating

There was never any JavaScript on the site. Every "live" value was computed **at build time**:

| Value on the site | Liquid source | Frozen at |
|-------------------|---------------|-----------|
| Footer `© 2010-2021` | `{{ site.time \| date: '%Y' }}` | last build |
| About: "developer for over 16 years" | `site.time - 2005` | last build |
| Portfolio: "Cumbria for around 11 years" | `site.time - 2010` | last build |
| Portfolio/Git: "0 projects" | `site.data.git.all` | file never existed in git |

When git.knowbl.co went offline, the CI pipeline went with it. Nothing ever
ran `jekyll build` again, so every build-time value froze on 2021-01-10.

The project counts were worse: `_data/git/all.json` and `public-featured.json`
were generated on the server by
[gitlab-contribution-graph-generator](https://github.com/LorenzoSapora/gitlab-contribution-graph-generator)
against knowbl's GitLab API, and gitignored. Without knowbl, Liquid counted an
empty list: **0**.

## Other defects found during the audit

- `/git/` and `/sitemap.html` showed the subtitle **"true"**, because YAML parses `sub-title: Yes` as a boolean.
- The log archive used slug-derived `post.title` ("Magento 1 X Default Packages") instead of `main-title`.
- The log archive's meta description was "TBC".
- About linked to `/sitemap/`, which never existed; the page lives at `/sitemap.html`.
- `security.txt` pointed at `/public.key` (404); the key is `/public.asc`.
  It also predated RFC 9116: no `Expires`, and it wasn't served at `/.well-known/`.
- The keybase proof (`keybase.txt`) expired in 2023 (`expire_in` 5 years from 2018).
- Skype (contact page) was shut down by Microsoft in May 2025.
- The "Edit this page" footer link pointed to git.knowbl.co.
- `<html>` carried IE conditional comments and `IEMobile`/`HandheldFriendly` meta tags.
- Error pages fell back to nginx defaults (`<center><h1>404 Not Found</h1></center>`).
- Eight posts were unpublished drafts (`published: false`).

## The console art (2017)

The error pages logged an ASCII jellyfish (the site's old mascot) to the console:

```
 |__
/  |\ *nervous laughter*
|  o|
\__|/             Sorry.
/  |\

Error 404 - Jellyfish lost this link. Darn.
```

401/403 said *"Illegal operation. Gotcha."* and *"Careful, some Jellyfish sting.."*
It was removed in `125a4a1` along with the rest of the hand-written `public/`
files during the Jekyll migration. The 2026 rewrite brings it back.

## URL inventory at time of rewrite

Every URL below must keep working after the rewrite.

```
/                       /about/            /contact/        /portfolio/
/log/                   /git/              /sitemap.html    /sitemap.xml
/feed.xml               /humans.txt        /robots.txt      /security.txt
/security.txt.sig       /keybase.txt       /public.asc      /favicon.png
/get/*                  (post attachments)
/log/<slug>/            (20 published posts, slugs unchanged)
```
