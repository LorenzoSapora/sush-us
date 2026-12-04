package site

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

// Page is any rendered document: a page in content/pages or a post in content/log.
type Page struct {
	// Front matter.
	Title       string    `yaml:"title"`
	Subtitle    string    `yaml:"subtitle"`
	Description string    `yaml:"description"`
	Keywords    string    `yaml:"keywords"`
	Date        time.Time `yaml:"date"`
	Updated     time.Time `yaml:"updated"`
	Draft       bool      `yaml:"draft"`
	HatTip      string    `yaml:"hattip"`
	URL         string    `yaml:"url"`    // override the derived URL
	Status      int       `yaml:"status"` // HTTP status for error pages
	Hidden      bool      `yaml:"hidden"` // keep out of sitemaps and feeds

	Source string // path relative to the repo root, for "Edit this page"
	Body   string // markdown, front matter removed
	IsPost bool
	Prev   *Page
	Next   *Page

	// Filled in while rendering.
	HTML template.HTML
	Text string
}

// Out is the file the page is written to, relative to the output directory.
func (p *Page) Out() string {
	if strings.HasSuffix(p.URL, "/") {
		return path.Join(p.URL, "index.html")[1:]
	}
	return p.URL[1:]
}

// TextOut is the plain-text twin served to curl, or "" when there is none.
func (p *Page) TextOut() string {
	if !strings.HasSuffix(p.URL, "/") {
		return ""
	}
	return path.Join(p.URL, "index.txt")[1:]
}

var postName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-(.+)\.md$`)

func loadContent(root string, drafts bool) (pages, posts []*Page, err error) {
	pageFiles, _ := filepath.Glob(filepath.Join(root, "content", "pages", "*.md"))
	for _, f := range pageFiles {
		p, err := readPage(root, f)
		if err != nil {
			return nil, nil, err
		}
		if p.URL == "" {
			name := strings.TrimSuffix(filepath.Base(f), ".md")
			p.URL = "/" + name + "/"
			if name == "index" {
				p.URL = "/"
			}
		}
		pages = append(pages, p)
	}

	postFiles, _ := filepath.Glob(filepath.Join(root, "content", "log", "*.md"))
	for _, f := range postFiles {
		m := postName.FindStringSubmatch(filepath.Base(f))
		if m == nil {
			return nil, nil, fmt.Errorf("%s: post names must look like YYYY-MM-DD-slug.md", f)
		}
		p, err := readPage(root, f)
		if err != nil {
			return nil, nil, err
		}
		if p.Draft && !drafts {
			continue
		}
		p.IsPost = true
		if p.Date.IsZero() {
			p.Date, _ = time.Parse("2006-01-02", m[1])
		}
		if p.URL == "" {
			p.URL = "/log/" + m[2] + "/"
		}
		posts = append(posts, p)
	}

	// Newest first; Prev is the older post, Next the newer one.
	sort.Slice(posts, func(i, j int) bool { return posts[i].Date.After(posts[j].Date) })
	for i, p := range posts {
		if i > 0 {
			p.Next = posts[i-1]
		}
		if i < len(posts)-1 {
			p.Prev = posts[i+1]
		}
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].URL < pages[j].URL })
	return pages, posts, nil
}

func readPage(root, file string) (*Page, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	rel, _ := filepath.Rel(root, file)
	p := &Page{Source: filepath.ToSlash(rel)}

	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	if strings.HasPrefix(s, "---\n") {
		end := strings.Index(s[4:], "\n---\n")
		if end < 0 {
			return nil, fmt.Errorf("%s: unterminated front matter", rel)
		}
		if err := yaml.Unmarshal([]byte(s[4:4+end]), p); err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		s = s[4+end+5:]
	}
	if p.Title == "" {
		return nil, fmt.Errorf("%s: title is required", rel)
	}
	p.Body = strings.TrimSpace(s) + "\n"
	return p, nil
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Typographer),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(html.WithUnsafe()), // posts carry hand-written HTML
)

func markdown(src string) (string, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
