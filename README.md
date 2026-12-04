# sush.us

The personal site of Lorenzo Sapora: **[https://sush.us](https://sush.us)**. An Experiment in Development, since 2010.

Hand-written HTML and CSS, one small inline script, a strict Content-Security-Policy,
no trackers, no cookies. Built by a small Go program from plain markdown, and rebuilt
daily so nothing on it quietly goes stale again.

## Quick start

Requires Go 1.23+.

```sh
make serve                         # http://localhost:8080, rebuilds as you edit
                                   # (in a container: make serve ADDR=0.0.0.0:8080)
go run ./cmd/sush build            # writes public/
go run ./cmd/sush build -offline   # no network: use cached GitHub numbers
go run ./cmd/sush build -drafts    # include draft posts
go test ./...                      # builds the whole site and checks every URL
```

Try `curl localhost:8080` too.

## Layout

```
cmd/sush/          the CLI (build, serve)
internal/site/     the generator: content, markers, GitHub data, feeds
content/pages/     pages as markdown (about.md → /about/)
content/log/       posts, YYYY-MM-DD-slug.md → /log/slug/
data/              site settings, skills, clients, projects, mirrors (YAML)
templates/         base.html and the partials markers render
assets/            style.css and site.js (inlined), icons/ and clients/ SVGs
static/            copied as-is: downloads in get/, PGP key, favicons, robots.txt
deploy/            Ploi deploy + daily rebuild scripts, nginx config
docs/              how it all works
```

## Docs

- [Architecture](docs/architecture.md): how a build works, markers, data, CSP
- [Writing content](docs/content.md): posts, pages, front matter, markers
- [Deploying](docs/deploy.md): Ploi, the daily rebuild, nginx, mirrors, GitHub token
- [For the curious](docs/easter-eggs.md): everything hidden in plain sight
- [The Jekyll era](docs/legacy.md): what came before, and why it froze in 2021

## Source and mirrors

GitHub is canonical: [github.com/LorenzoSapora/sush-us](https://github.com/LorenzoSapora/sush-us).
Issues and pull requests go there. Every push to `master` is mirrored to
[GitLab](https://gitlab.com/LorenzoSapora/sush-us) and
[Bitbucket](https://bitbucket.org/lorenzosapora/sush-us).

Every page has an **Edit this page** link to its source file.
