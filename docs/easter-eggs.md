# For the curious

Small things for people who look closer. Keep them honest: each one tells the
truth about how the site is made.

| Where | What |
|---|---|
| **View source** | An ASCII jellyfish banner with the build date and repo, then hand-indented HTML. |
| **Console** | The jellyfish returns (it lived on the 2017 error pages). Each error page has its own line: "Jellyfish lost this link. Darn." |
| **`curl sush.us`** | Every page has a plain-text twin with ANSI colour, served by nginx to curl, wget, HTTPie and xh. |
| **Footer** | The page's own size (computed after rendering), "0 trackers · 0 cookies", the build date and commit. |
| **Response headers** | `X-Clacks-Overhead: GNU Terry Pratchett` and `X-Jellyfish: ><(((o>`. |
| **`/glados/`** | robots.txt asks robots to stay out of /glados/ (and /brig/, /deck/, /escape-hatch/). Humans who visit anyway get a 418 teapot and a note about the cake. |
| **Error pages** | Real 401/403/404/418/5xx pages again, replacing nginx's defaults. |
| **Favicon** | An SVG that changes colour with the OS theme, without any script. |
| **Print** | Navigation drops away, links show their URLs, and the last line thanks you for using paper. |
| **About → "why?"** | The legacy skills explanation is an HTML `popover`, anchored with CSS anchor positioning. No JavaScript. |
| **Well-knowns** | `/.well-known/security.txt` (RFC 9116), `/humans.txt`, `/llms.txt`, `/manifest.txt`, `/now/`. |
| **CSP** | A strict, hash-based Content-Security-Policy. The about page says so; view source proves it. |

## Considered and dropped

- **XSLT-styled feed.xml**: Chrome is removing XSLT support, so a styled feed
  would break for most visitors.
- **Konami code**: not wanted.
- **YouTube embeds**: replaced by plain links. Embeds would need a third-party
  frame and cookies, which conflicts with "0 trackers".
