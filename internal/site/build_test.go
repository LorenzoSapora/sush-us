package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestBuild builds the real site offline with no cache, as a fresh server or
// CI would, and checks the URLs that existed before the rewrite still exist.
func TestBuild(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"content", "data", "templates", "assets", "static"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join("..", "..", dir))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Build(Options{Root: root, Out: "public", Offline: true}); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "public")

	urls := []string{
		"/", "/about/", "/contact/", "/portfolio/", "/log/", "/git/", "/now/",
		"/sitemap.html", "/sitemap.xml", "/feed.xml", "/humans.txt", "/robots.txt",
		"/security.txt", "/.well-known/security.txt", "/keybase.txt", "/public.asc",
		"/favicon.png", "/favicon.svg", "/llms.txt", "/manifest.txt",
		"/err/404.html", "/err/50x.html",
		"/log/nginx-and-logrotate/", "/log/star-trek-chronological/", "/log/value-for-value/",
	}
	for _, u := range urls {
		f := filepath.Join(out, filepath.FromSlash(u))
		if strings.HasSuffix(u, "/") {
			f = filepath.Join(f, "index.html")
		}
		if _, err := os.Stat(f); err != nil {
			t.Errorf("missing %s", u)
		}
	}

	filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		b, _ := os.ReadFile(path)
		s := string(b)
		if markerRE.MatchString(s) {
			t.Errorf("%s: unexpanded marker %q", path, markerRE.FindString(s))
		}
		if strings.Contains(s, weightToken) {
			t.Errorf("%s: page weight not stamped", path)
		}
		if strings.Contains(s, "knowbl.co/web") || strings.Contains(s, "skype:") {
			t.Errorf("%s: dead link survived", path)
		}
		return nil
	})

	about, _ := os.ReadFile(filepath.Join(out, "about", "index.html"))
	if want := "&copy; 2010–" + time.Now().UTC().Format("2006"); !strings.Contains(string(about), want) {
		t.Errorf("footer year: want %q", want)
	}
}

func TestMinifyCSS(t *testing.T) {
	got := minifyCSS("/* c */\nh1::before {\n\tcontent: \"# \";\n\twidth: min(900px, 100% - 3rem);\n}\n")
	want := `h1::before{content:"# ";width:min(900px,100% - 3rem)}`
	if got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
}

func TestStampWeight(t *testing.T) {
	doc := strings.Repeat("x", 2000) + weightToken
	got := stampWeight(doc)
	if !strings.HasSuffix(got, humanBytes(len(got))) {
		t.Errorf("weight %q does not describe its own page (%d bytes)", got[2000:], len(got))
	}
}

func TestLongDate(t *testing.T) {
	for in, want := range map[string]string{"2013-07-01": "1st of July, 2013", "2013-07-12": "12th of July, 2013", "2013-07-22": "22nd of July, 2013", "2013-07-23": "23rd of July, 2013"} {
		d, _ := time.Parse(time.DateOnly, in)
		if got := longDate(d); got != want {
			t.Errorf("%s: got %s want %s", in, got, want)
		}
	}
}
