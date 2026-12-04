package site

import (
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// The jellyfish has been the site's mascot since the 2017 error pages.
const jellyfish = ` |__
/  |\
|  o|
\__|/
/  |\`

// banner is the comment at the top of every page, for whoever views source.
func (s *site) banner() template.HTML {
	art := strings.Split(jellyfish, "\n")
	lines := []string{
		"sush.us · " + s.data.Site.Title,
		"",
		"Hand-written HTML and CSS. One tiny script, no frameworks,",
		"no trackers, no cookies. Built " + s.now.Format(time.DateOnly) + ".",
		"Source: " + s.data.Site.Repo,
	}
	var b strings.Builder
	b.WriteString("<!--\n")
	for i := range max(len(art), len(lines)) {
		a, l := "", ""
		if i < len(art) {
			a = art[i]
		}
		if i < len(lines) {
			l = lines[i]
		}
		fmt.Fprintf(&b, "\t%-6s   %s\n", a, l)
	}
	b.WriteString("\n\tHello, fellow view-sourcer. Now try: curl " + strings.TrimPrefix(s.data.Site.URL, "https://") + "\n-->")
	return template.HTML(trailingSpace.ReplaceAllString(b.String(), "\n"))
}

// --- Plain-text twins (what `curl sush.us` gets) -----------------------------

const (
	ansiTitle = "\x1b[1;35m"
	ansiDim   = "\x1b[2m"
	ansiReset = "\x1b[0m"
)

var (
	tags          = regexp.MustCompile(`(?s)<[^>]+>`)
	blankLines    = regexp.MustCompile(`\n{3,}`)
	mdHeading     = regexp.MustCompile(`(?m)^(#{1,6} .*)$`)
	trailingSpace = regexp.MustCompile(`[ \t]+\n`)
)

func (s *site) text(p *Page) (string, error) {
	body, err := s.replaceMarkers(p.Body, p, true)
	if err != nil {
		return "", err
	}
	body = html.UnescapeString(tags.ReplaceAllString(body, ""))
	body = mdHeading.ReplaceAllString(body, ansiTitle+"$1"+ansiReset)
	body = blankLines.ReplaceAllString(body, "\n\n")

	var b strings.Builder
	if p.URL == "/" {
		fmt.Fprintf(&b, "%s%s%s\n\n", ansiTitle, jellyfish, ansiReset)
	}
	fmt.Fprintf(&b, "%s# %s%s\n", ansiTitle, p.Title, ansiReset)
	if p.Subtitle != "" {
		fmt.Fprintf(&b, "%s// %s%s\n", ansiDim, p.Subtitle, ansiReset)
	}
	b.WriteString("\n" + strings.TrimSpace(body) + "\n\n")
	if p.IsPost {
		fmt.Fprintf(&b, "%sPosted on the %s%s\n\n", ansiDim, longDate(p.Date), ansiReset)
	}
	b.WriteString(ansiDim + "──\n")
	for _, n := range s.data.Site.Nav {
		fmt.Fprintf(&b, "%-10s curl %s%s\n", n.Label, s.data.Site.URL, n.Href)
	}
	fmt.Fprintf(&b, "\nYou're reading the curl edition. There's a browser one too.%s\n", ansiReset)
	return b.String(), nil
}

func textPosts(posts []*Page) string {
	var b strings.Builder
	for _, p := range posts {
		fmt.Fprintf(&b, "%s  %s\n            %s\n", p.Date.Format(time.DateOnly), p.Title, p.URL)
	}
	return b.String()
}

// --- Feeds, sitemaps and well-known files ------------------------------------

var rootRelative = regexp.MustCompile(`(href|src|poster)="/`)

func (s *site) writeExtras() error {
	c := s.data.Site
	x := func(v string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(v))
		return b.String()
	}

	// Atom feed. <updated> follows the newest post, not the build, so the
	// daily rebuild doesn't make feed readers think something changed.
	var feed strings.Builder
	updated := s.now
	if len(s.posts) > 0 {
		updated = s.posts[0].Date
	}
	fmt.Fprintf(&feed, `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
	<title>%s</title>
	<subtitle>%s</subtitle>
	<link href="%s/feed.xml" rel="self" type="application/atom+xml"/>
	<link href="%s/" rel="alternate" type="text/html"/>
	<id>%s/</id>
	<updated>%s</updated>
	<author><name>%s</name><uri>%s/</uri></author>
`, x(c.Title), x(c.Tagline), c.URL, c.URL, c.URL, updated.Format(time.RFC3339), x(c.Author), c.URL)
	for _, p := range s.posts[:min(10, len(s.posts))] {
		content := rootRelative.ReplaceAllString(string(p.HTML), `$1="`+c.URL+`/`)
		up := p.Date
		if !p.Updated.IsZero() {
			up = p.Updated
		}
		fmt.Fprintf(&feed, `	<entry>
		<title>%s</title>
		<link href="%s%s"/>
		<id>%s%s</id>
		<published>%s</published>
		<updated>%s</updated>
		<summary>%s</summary>
		<content type="html">%s</content>
	</entry>
`, x(p.Title), c.URL, p.URL, c.URL, p.URL, p.Date.Format(time.RFC3339), up.Format(time.RFC3339), x(p.Description), x(content))
	}
	feed.WriteString("</feed>\n")

	// XML sitemap: only lastmod dates we actually know.
	var sm strings.Builder
	sm.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range s.listed() {
		fmt.Fprintf(&sm, "\t<url><loc>%s%s</loc>", c.URL, p.URL)
		if t := lastmod(p); !t.IsZero() {
			fmt.Fprintf(&sm, "<lastmod>%s</lastmod>", t.Format(time.DateOnly))
		}
		sm.WriteString("</url>\n")
	}
	sm.WriteString("</urlset>\n")

	// RFC 9116. The daily rebuild keeps Expires in the future.
	security := fmt.Sprintf(`# Found a vulnerability? Thank you. Please get in touch.
Contact: mailto:%s
Contact: %s/contact/
Encryption: %s%s
Expires: %s
Preferred-Languages: en
Canonical: %s/.well-known/security.txt
`, c.Email, c.URL, c.URL, c.GPG.Key, s.now.AddDate(0, 6, 0).Format(time.RFC3339), c.URL)

	humans := fmt.Sprintf(`/* TEAM */

	Developer: %s
	Site: %s/
	Location: %s
	X: @SudoSushi

/* THANKS */

	The jellyfish, for not stinging (much).

/* SITE */

	Last update: %s
	Standards: HTML, CSS, a little JavaScript. No frameworks, no trackers.
	Built with: Go, goldmark, and a text editor.
	Source: %s
`, c.Author, c.URL, c.Location, s.now.Format(time.DateOnly), c.Repo)

	var llms strings.Builder
	fmt.Fprintf(&llms, "# %s\n\n> %s\n\n%s\n\nEvery page is also available as plain text: request it with curl, or append index.txt to any URL ending in /.\n\n## Pages\n\n",
		c.Title, c.Description, "Personal site of "+c.Author+", a Laravel developer based in "+c.Location+".")
	for _, p := range s.pages {
		if p.Status == 0 && !p.Hidden {
			fmt.Fprintf(&llms, "- [%s](%s%s): %s\n", p.Title, c.URL, p.URL, p.Description)
		}
	}
	llms.WriteString("\n## Log\n\n")
	for _, p := range s.posts {
		fmt.Fprintf(&llms, "- [%s](%s%s)\n", p.Title, c.URL, p.URL)
	}

	files := map[string]string{
		"feed.xml":                 feed.String(),
		"sitemap.xml":              sm.String(),
		"security.txt":             security,
		".well-known/security.txt": security,
		"humans.txt":               humans,
		"llms.txt":                 llms.String(),
	}
	for name, content := range files {
		if err := s.write(name, content); err != nil {
			return err
		}
	}
	return nil
}

// listed is every page that belongs in sitemaps and indexes.
func (s *site) listed() []*Page {
	var out []*Page
	for _, p := range append(append([]*Page{}, s.pages...), s.posts...) {
		if p.Status == 0 && !p.Hidden && !p.Draft {
			out = append(out, p)
		}
	}
	return out
}

func lastmod(p *Page) time.Time {
	if !p.Updated.IsZero() {
		return p.Updated
	}
	return p.Date
}

// --- Build manifest -----------------------------------------------------------

// writeManifest lists the SHA-256 of every published file. If SUSH_SIGN_KEY
// names a GPG key on this machine, it is also signed (manifest.txt.asc), so
// anyone can verify the site they were served is the site that was built.
func (s *site) writeManifest() error {
	var lines []string
	err := filepath.WalkDir(s.out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(s.out, path)
		lines = append(lines, fmt.Sprintf("%x  %s", sha256.Sum256(b), filepath.ToSlash(rel)))
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(lines)
	head := fmt.Sprintf("# %s build manifest\n# built %s from commit %s\n# verify: sha256sum -c (after downloading the files)\n\n",
		s.data.Site.URL, s.now.Format(time.RFC3339), s.commit)
	if err := s.write("manifest.txt", head+strings.Join(lines, "\n")+"\n"); err != nil {
		return err
	}

	key := os.Getenv("SUSH_SIGN_KEY")
	if key == "" {
		return nil
	}
	cmd := exec.Command("gpg", "--batch", "--yes", "--local-user", key, "--armor", "--detach-sign",
		"--output", filepath.Join(s.out, "manifest.txt.asc"), filepath.Join(s.out, "manifest.txt"))
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("manifest not signed: %v: %s", err, out)
		return nil
	}
	s.files++
	return nil
}
