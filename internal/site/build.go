package site

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Options controls a build.
type Options struct {
	Root    string
	Out     string
	Drafts  bool
	Offline bool
}

// Stats reports what a build did.
type Stats struct {
	Pages, Files int
	Took         time.Duration
}

// site is the state of one build.
type site struct {
	opts    Options
	data    *Data
	live    *Live
	pages   []*Page // content/pages
	posts   []*Page // content/log, newest first
	now     time.Time
	commit  string
	tmpl    *template.Template
	css     string
	js      string
	csp     string
	icons   map[string]template.HTML
	logos   map[string]template.HTML
	markers map[string]marker
	out     string // temporary output directory
	files   int
}

// Build renders the whole site into opts.Out, replacing it atomically.
func Build(opts Options) (Stats, error) {
	start := time.Now()
	s := &site{opts: opts, now: time.Now().UTC()}
	if err := s.load(); err != nil {
		return Stats{}, err
	}

	final := filepath.Join(opts.Root, opts.Out)
	s.out = final + ".next"
	os.RemoveAll(s.out)
	if err := os.MkdirAll(s.out, 0o755); err != nil {
		return Stats{}, err
	}

	steps := []func() error{s.renderAll, s.copyStatic, s.writeExtras, s.writeManifest}
	for _, step := range steps {
		if err := step(); err != nil {
			os.RemoveAll(s.out)
			return Stats{}, err
		}
	}

	// Swap the new build in. The site is never served half-written.
	old := final + ".old"
	os.RemoveAll(old)
	if _, err := os.Stat(final); err == nil {
		if err := os.Rename(final, old); err != nil {
			return Stats{}, err
		}
	}
	if err := os.Rename(s.out, final); err != nil {
		return Stats{}, err
	}
	os.RemoveAll(old)

	return Stats{Pages: len(s.pages) + len(s.posts), Files: s.files, Took: time.Since(start).Round(time.Millisecond)}, nil
}

func (s *site) load() error {
	var err error
	root := s.opts.Root
	if s.data, err = loadData(root); err != nil {
		return err
	}
	if s.pages, s.posts, err = loadContent(root, s.opts.Drafts); err != nil {
		return err
	}
	s.live = loadLive(root, s.data, s.opts.Offline)
	for i := range s.data.Projects {
		p := &s.data.Projects[i]
		p.URL = "https://github.com/" + s.data.Site.GitHubUser + "/" + p.Repo
		if info, ok := s.live.Repos[p.Repo]; ok {
			p.URL = info.URL
			if p.Description == "" {
				p.Description = info.Description
			}
		}
		if p.Name == "" {
			p.Name = p.Repo
		}
	}

	if out, err := exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output(); err == nil {
		s.commit = strings.TrimSpace(string(out))
	}

	css, err := os.ReadFile(filepath.Join(root, "assets", "style.css"))
	if err != nil {
		return err
	}
	s.css = minifyCSS(string(css) + skillCSS(s.data.Skills))
	js, err := os.ReadFile(filepath.Join(root, "assets", "site.js"))
	if err != nil {
		return err
	}
	s.js = strings.TrimSpace(string(js))

	// A strict Content-Security-Policy: nothing runs or styles the page
	// except the exact inline <style> and <script> this build produced.
	s.csp = strings.Join([]string{
		"default-src 'none'",
		"style-src " + hash(s.css),
		"script-src " + hash(s.js),
		"img-src 'self' data:",
		"media-src 'self'",
		"base-uri 'none'",
		"form-action 'none'",
		"upgrade-insecure-requests",
	}, "; ")

	if s.icons, err = loadSVGs(filepath.Join(root, "assets", "icons"), false); err != nil {
		return err
	}
	if s.logos, err = loadSVGs(filepath.Join(root, "assets", "clients"), true); err != nil {
		return err
	}
	s.markers = s.newMarkers()

	s.tmpl, err = template.New("").Funcs(s.funcs()).ParseGlob(filepath.Join(root, "templates", "*.html"))
	return err
}

// skillCSS gives each skill pill its colour, with white or dark text
// depending on which is readable against it. Generated, rather than written
// in style.css, so adding a skill is one line in data/skills.yaml.
func skillCSS(sk Skills) string {
	var b strings.Builder
	seen := map[string]bool{}
	all := append([]Skill{}, sk.Legacy.Items...)
	for _, g := range sk.Current {
		all = append(all, g.Items...)
	}
	for _, s := range all {
		if s.Color == "" || seen[s.Class()] {
			continue
		}
		seen[s.Class()] = true
		// White, as on the original site, unless it falls below 3:1
		// contrast; then dark text.
		text := "#fff"
		if 1.05/(luminance(s.Color)+0.05) < 3 {
			text = "#222"
		}
		fmt.Fprintf(&b, ".tags .%s{background:%s;color:%s}", s.Class(), s.Color, text)
	}
	return b.String()
}

// luminance is the WCAG relative luminance of a #rrggbb colour.
func luminance(hex string) float64 {
	var c [3]int
	fmt.Sscanf(hex, "#%02x%02x%02x", &c[0], &c[1], &c[2])
	var l [3]float64
	for i, v := range c {
		x := float64(v) / 255
		if x <= 0.03928 {
			l[i] = x / 12.92
		} else {
			l[i] = math.Pow((x+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*l[0] + 0.7152*l[1] + 0.0722*l[2]
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// view is what templates/base.html sees.
type view struct {
	Page      *Page
	Site      *Config
	Banner    template.HTML // html/template strips comments, so the view-source banner is passed in
	CSS       template.CSS
	JS        template.JS
	CSP       template.HTMLAttr // a whole attribute, so its quotes are not entity-escaped
	Canonical string
	Edit      string
	Weight    string
	Built     time.Time
	Commit    string
}

const weightToken = "@@WEIGHT@@"

func (s *site) renderAll() error {
	all := append(append([]*Page{}, s.pages...), s.posts...)
	for _, p := range all {
		body, err := markdown(p.Body)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Source, err)
		}
		if body, err = s.expand(body, p); err != nil {
			return fmt.Errorf("%s: %w", p.Source, err)
		}
		p.HTML = template.HTML(body)
		if p.Text, err = s.text(p); err != nil {
			return fmt.Errorf("%s: %w", p.Source, err)
		}
	}

	for _, p := range all {
		v := view{
			Page:      p,
			Site:      &s.data.Site,
			Banner:    s.banner(),
			CSS:       template.CSS(s.css),
			JS:        template.JS(s.js),
			CSP:       template.HTMLAttr(`content="` + s.csp + `"`),
			Canonical: s.data.Site.URL + p.URL,
			Edit:      s.data.Site.Repo + "/blob/" + s.data.Site.Branch + "/" + p.Source,
			Weight:    weightToken,
			Built:     s.now,
			Commit:    s.commit,
		}
		var buf bytes.Buffer
		if err := s.tmpl.ExecuteTemplate(&buf, "base", v); err != nil {
			return fmt.Errorf("%s: %w", p.Source, err)
		}
		if err := s.write(p.Out(), stampWeight(buf.String())); err != nil {
			return err
		}
		if t := p.TextOut(); t != "" && p.Status == 0 {
			if err := s.write(t, p.Text); err != nil {
				return err
			}
		}
	}
	return nil
}

// stampWeight replaces the placeholder with the page's own final size.
func stampWeight(doc string) string {
	out := doc
	for range 3 { // converges in one or two passes; the number barely changes the size
		w := humanBytes(len(out))
		out = strings.Replace(doc, weightToken, w, 1)
		if humanBytes(len(out)) == w {
			break
		}
	}
	return out
}

func humanBytes(n int) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f KB", float64(n)/1024)
}

func (s *site) write(rel, content string) error {
	dst := filepath.Join(s.out, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	s.files++
	return os.WriteFile(dst, []byte(content), 0o644)
}

func (s *site) copyStatic() error {
	src := filepath.Join(s.opts.Root, "static")
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return s.write(filepath.ToSlash(rel), string(b))
	})
}

// --- Markers -------------------------------------------------------------
//
// Content stays plain markdown. Where a page needs data, it says so with an
// HTML comment such as <!--@skills--> or <!--@since:dev-->, which browsers
// and markdown previews ignore. The build swaps each one for HTML (and, in
// the curl version, for plain text).

type marker func(arg string, p *Page) (h string, text string, err error)

var markerRE = regexp.MustCompile(`<!--@([a-z]+)(?::([^>]*?))?-->`)

func (s *site) expand(src string, p *Page) (string, error) {
	return s.replaceMarkers(src, p, false)
}

func (s *site) replaceMarkers(src string, p *Page, asText bool) (string, error) {
	var firstErr error
	out := markerRE.ReplaceAllStringFunc(src, func(m string) string {
		sub := markerRE.FindStringSubmatch(m)
		fn, ok := s.markers[sub[1]]
		if !ok {
			firstErr = fmt.Errorf("unknown marker %q", m)
			return m
		}
		h, t, err := fn(strings.TrimSpace(sub[2]), p)
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("%s: %w", m, err)
		}
		if asText {
			return t
		}
		return h
	})
	return out, firstErr
}

func (s *site) partial(name string, data any) (string, error) {
	var buf bytes.Buffer
	err := s.tmpl.ExecuteTemplate(&buf, name, data)
	return strings.TrimSpace(buf.String()), err
}

func (s *site) newMarkers() map[string]marker {
	years := func(arg string) (int, error) {
		y, ok := s.data.Site.Since[arg]
		if !ok {
			if _, err := fmt.Sscan(arg, &y); err != nil {
				return 0, fmt.Errorf("no since year %q in site.yaml", arg)
			}
		}
		return s.now.Year() - y, nil
	}
	list := func(tmpl string, data any, text func() string) marker {
		return func(_ string, _ *Page) (string, string, error) {
			h, err := s.partial(tmpl, data)
			return h, text(), err
		}
	}

	return map[string]marker{
		"since": func(arg string, _ *Page) (string, string, error) {
			n, err := years(arg)
			return fmt.Sprint(n), fmt.Sprint(n), err
		},
		"repos": func(arg string, _ *Page) (string, string, error) {
			var t string
			switch arg {
			case "":
				t = reposPhrase(s.live)
			case "public":
				t = commas(s.live.Public)
			case "total":
				t = commas(s.live.Total)
			default:
				return "", "", fmt.Errorf("want repos, repos:public or repos:total")
			}
			return html.EscapeString(t), t, nil
		},
		"contributions": func(string, *Page) (string, string, error) {
			t := commas(s.live.Contributions)
			return t, t, nil
		},
		"youtube": func(id string, _ *Page) (string, string, error) {
			u := "https://www.youtube.com/watch?v=" + id
			h, err := s.partial("youtube", u)
			return h, "Video: " + u, err
		},
		"posts": func(arg string, _ *Page) (string, string, error) {
			n := 5
			fmt.Sscan(arg, &n)
			posts := s.posts[:min(n, len(s.posts))]
			h, err := s.partial("postlist", posts)
			return h, textPosts(posts), err
		},
		"archive": func(string, *Page) (string, string, error) {
			h, err := s.partial("archive", groupByYear(s.posts))
			return h, textPosts(s.posts), err
		},
		"skills": list("skills", s.data.Skills, func() string {
			var b strings.Builder
			for _, g := range s.data.Skills.Current {
				fmt.Fprintf(&b, "%s: %s\n", g.Group, skillNames(g.Items))
			}
			fmt.Fprintf(&b, "Legacy: %s\n", skillNames(s.data.Skills.Legacy.Items))
			return b.String()
		}),
		"clients": list("clients", s.data.Clients, func() string {
			var names []string
			for _, c := range s.data.Clients {
				names = append(names, c.Name)
			}
			return strings.Join(names, ", ") + "\n"
		}),
		"projects": list("projects", s.data.Projects, func() string {
			var b strings.Builder
			for _, p := range s.data.Projects {
				fmt.Fprintf(&b, "- %s: %s\n  %s\n", p.Name, p.Description, p.URL)
			}
			return b.String()
		}),
		"mirrors": list("mirrors", s.data.Mirrors, func() string {
			var b strings.Builder
			for _, m := range s.data.Mirrors {
				fmt.Fprintf(&b, "- %s: %s\n", m.Name, m.URL)
			}
			return b.String()
		}),
		"calendar": func(string, *Page) (string, string, error) {
			if len(s.live.Weeks) == 0 {
				return "", "", nil
			}
			h, err := s.partial("calendar", s.calendar())
			t := commas(s.live.Contributions) + " contributions in the last year.\n"
			return h, t, err
		},
		"contact": list("contact", s.data.Site, func() string {
			var b strings.Builder
			for _, c := range s.data.Site.Contact {
				fmt.Fprintf(&b, "- %s: %s\n", c.Label, strings.TrimPrefix(c.Href, "mailto:"))
			}
			return b.String()
		}),
		"sitemap": func(string, *Page) (string, string, error) {
			var pages []*Page
			for _, p := range s.listed() {
				if !p.IsPost {
					pages = append(pages, p)
				}
			}
			h, err := s.partial("sitemap", struct{ Pages, Posts []*Page }{pages, s.posts})
			return h, textPosts(s.posts), err
		},
	}
}

func skillNames(items []Skill) string {
	var n []string
	for _, s := range items {
		n = append(n, s.Name)
	}
	return strings.Join(n, ", ")
}

func reposPhrase(l *Live) string {
	switch {
	case l.Total > l.Public: // equal means the token can't see private repos
		return fmt.Sprintf("%s repositories, %s of them public", commas(l.Total), commas(l.Public))
	case l.Public > 0:
		return fmt.Sprintf("%s public repositories", commas(l.Public))
	}
	return "a great many repositories"
}

func commas(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

type yearGroup struct {
	Year  int
	Posts []*Page
}

func groupByYear(posts []*Page) []yearGroup {
	var out []yearGroup
	for _, p := range posts {
		if n := len(out); n == 0 || out[n-1].Year != p.Date.Year() {
			out = append(out, yearGroup{Year: p.Date.Year()})
		}
		out[len(out)-1].Posts = append(out[len(out)-1].Posts, p)
	}
	return out
}

// --- Contribution calendar -----------------------------------------------
//
// Drawn as one inline SVG: geometry lives in attributes, colour in CSS, so
// the strict CSP holds and it follows the theme.

const (
	calCell = 10 // matches rect{width;height} in style.css
	calStep = 13
	calLeft = 28 // room for day labels
	calTop  = 16 // room for month labels
)

type calendarView struct {
	Width, Height int
	Cells         []calCellView
	Months        []monthLabel
	Total         string
}

type calCellView struct {
	X, Y  int
	Level int
	Count int
	Date  string
}

type monthLabel struct {
	Name string
	X    int
}

func (calendarView) DayY(weekday int) int { return calTop + weekday*calStep + calCell - 1 }

func (s *site) calendar() calendarView {
	c := calendarView{
		Width:  calLeft + len(s.live.Weeks)*calStep,
		Height: calTop + 7*calStep,
		Total:  commas(s.live.Contributions),
	}
	last := ""
	for col, week := range s.live.Weeks {
		for _, d := range week {
			t, err := time.Parse(time.DateOnly, d.Date)
			if err != nil {
				continue
			}
			x := calLeft + col*calStep
			c.Cells = append(c.Cells, calCellView{X: x, Y: calTop + int(t.Weekday())*calStep, Level: d.Level, Count: d.Count, Date: d.Date})
			// Label a month at the first column that starts inside it,
			// skipping a partial first week so labels never collide.
			if m := t.Format("Jan"); m != last && t.Weekday() == time.Sunday && t.Day() <= 7 {
				c.Months = append(c.Months, monthLabel{m, x})
				last = m
			}
		}
	}
	return c
}

// --- Assets --------------------------------------------------------------

var (
	cssComments = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssSpace    = regexp.MustCompile(`\s+`)
	cssPunct    = regexp.MustCompile(`\s*([{};,>])\s*`)
	cssColon    = regexp.MustCompile(`:\s+`)
)

// minifyCSS is deliberately small: it handles the CSS this site writes, and
// assets/style.css avoids anything it would mangle (spaces inside strings
// next to punctuation).
func minifyCSS(s string) string {
	s = cssComments.ReplaceAllString(s, "")
	s = cssSpace.ReplaceAllString(s, " ")
	s = cssPunct.ReplaceAllString(s, "$1")
	s = cssColon.ReplaceAllString(s, ":")
	s = strings.ReplaceAll(s, ";}", "}")
	return strings.TrimSpace(s)
}

var (
	svgNoise    = regexp.MustCompile(`(?s)<\?xml.*?\?>|<!DOCTYPE.*?>|<metadata>.*?</metadata>|<style.*?</style>|\s(class|style)="[^"]*"`)
	svgRoot     = regexp.MustCompile(`<svg[^>]*>`)
	svgRootAttr = regexp.MustCompile(`\s(width|height|enable-background|xml:space|version|x|y|preserveAspectRatio)="[^"]*"`)
	svgSpaces   = regexp.MustCompile(`>\s+<`)
)

// loadSVGs reads every .svg in dir. Logos get role="img"; icons are
// decorative and hidden from screen readers (their links carry the label).
func loadSVGs(dir string, labelled bool) (map[string]template.HTML, error) {
	out := map[string]template.HTML{}
	files, err := filepath.Glob(filepath.Join(dir, "*.svg"))
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		svg := svgNoise.ReplaceAllString(string(b), "")
		svg = svgRoot.ReplaceAllStringFunc(svg, func(tag string) string { return svgRootAttr.ReplaceAllString(tag, "") })
		svg = strings.TrimSpace(svgSpaces.ReplaceAllString(svg, "><"))
		attr := ` aria-hidden="true" focusable="false"`
		if labelled {
			attr = ` role="img"`
		}
		svg = strings.Replace(svg, "<svg", "<svg"+attr, 1)
		out[strings.TrimSuffix(filepath.Base(f), ".svg")] = template.HTML(svg)
	}
	return out, nil
}

func (s *site) funcs() template.FuncMap {
	return template.FuncMap{
		"icon": func(name string) template.HTML { return s.icons[name] },
		"logo": func(name, label string) template.HTML {
			svg := string(s.logos[name])
			return template.HTML(strings.Replace(svg, ">", "><title>"+html.EscapeString(label)+"</title>", 1))
		},
		"longdate": longDate,
		"isodate":  func(t time.Time) string { return t.Format(time.RFC3339) },
		"day":      func(t time.Time) string { return t.Format("Jan 02") },
		"since":    func(t time.Time) string { return t.Format(time.DateOnly) },
		"safe":     func(s string) template.HTML { return template.HTML(s) },
		"year":     func() int { return s.now.Year() },
		"active": func(p *Page, href string) bool {
			return p.URL == href || (href != "/" && strings.HasPrefix(p.URL, href))
		},
		"mirrorDate": func(name string) string {
			if t, ok := s.live.Mirrors[name]; ok {
				return t.Format(time.DateOnly)
			}
			return ""
		},
	}
}

func longDate(t time.Time) string {
	d := t.Day()
	suffix := "th"
	if d/10 != 1 {
		switch d % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s of %s, %d", d, suffix, t.Format("January"), t.Year())
}
