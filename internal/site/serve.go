package site

import (
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var textAgents = regexp.MustCompile(`^(curl|Wget|HTTPie|xh)/`)

// Serve rebuilds the site whenever a source file changes and serves it the
// way production nginx does: curl gets the text twin, misses get /err/404.html.
func Serve(opts Options, addr string) error {
	var mu sync.Mutex
	var built time.Time
	rebuild := func() {
		mu.Lock()
		defer mu.Unlock()
		if !built.IsZero() && !changedSince(opts.Root, built) {
			return
		}
		built = time.Now()
		stats, err := Build(opts)
		if err != nil {
			log.Printf("build failed: %v", err)
			return
		}
		log.Printf("rebuilt %d pages in %s", stats.Pages, stats.Took)
		opts.Offline = true // only hit the network on the first build
	}
	rebuild()

	out := filepath.Join(opts.Root, opts.Out)
	files := http.FileServer(http.Dir(out))
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rebuild()
		path := filepath.Join(out, filepath.FromSlash(r.URL.Path))
		if strings.HasSuffix(r.URL.Path, "/") && textAgents.MatchString(r.UserAgent()) {
			if _, err := os.Stat(filepath.Join(path, "index.txt")); err == nil {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				http.ServeFile(w, r, filepath.Join(path, "index.txt"))
				return
			}
		}
		if _, err := os.Stat(path); err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			b, _ := os.ReadFile(filepath.Join(out, "err", "404.html"))
			w.Write(b)
			return
		}
		w.Header().Set("X-Clacks-Overhead", "GNU Terry Pratchett")
		files.ServeHTTP(w, r)
	})

	log.Printf("serving http://%s (curl it too)", addr)
	return http.ListenAndServe(addr, h)
}

func changedSince(root string, t time.Time) bool {
	changed := false
	for _, dir := range []string{"content", "data", "templates", "assets", "static"} {
		filepath.WalkDir(filepath.Join(root, dir), func(_ string, d fs.DirEntry, err error) error {
			if err != nil || changed {
				return fs.SkipAll
			}
			if info, err := d.Info(); err == nil && info.ModTime().After(t) {
				changed = true
				return fs.SkipAll
			}
			return nil
		})
	}
	return changed
}
