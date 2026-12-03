package site

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Live is everything fetched from the network at build time. It is cached in
// .cache/live.json so a failed or offline build still renders the last known
// numbers instead of zeros (the bug that froze the old site at "0 projects").
type Live struct {
	FetchedAt     time.Time            `json:"fetched_at"`
	Total         int                  `json:"total"`  // repositories owned, private included (needs a token)
	Public        int                  `json:"public"` // public repositories owned, forks included
	Contributions int                  `json:"contributions"`
	Weeks         [][]Day              `json:"weeks"`
	Repos         map[string]RepoInfo  `json:"repos"`
	Mirrors       map[string]time.Time `json:"mirrors"` // mirror name → last updated
}

type Day struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
	Level int    `json:"level"` // 0-4
}

type RepoInfo struct {
	URL         string `json:"url"`
	Description string `json:"description"`
	Stars       int    `json:"stars"`
	Language    string `json:"language"`
}

func cachePath(root string) string { return filepath.Join(root, ".cache", "live.json") }

// loadLive returns fresh data when it can, cached data when it can't, and an
// empty Live when there is neither. It never fails the build.
func loadLive(root string, d *Data, offline bool) *Live {
	cached := &Live{}
	if b, err := os.ReadFile(cachePath(root)); err == nil {
		json.Unmarshal(b, cached)
	}
	if offline {
		return cached
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	live := &Live{FetchedAt: time.Now().UTC(), Repos: map[string]RepoInfo{}, Mirrors: map[string]time.Time{}}
	if err := fetchGitHub(ctx, d, live); err != nil {
		log.Printf("github: %v (using cache from %s)", err, cached.FetchedAt.Format(time.DateOnly))
		return cached
	}
	for _, m := range d.Mirrors {
		if t, err := fetchMirror(ctx, m); err == nil {
			live.Mirrors[m.Name] = t
		} else if old, ok := cached.Mirrors[m.Name]; ok {
			log.Printf("mirror %s: %v (using cache)", m.Name, err)
			live.Mirrors[m.Name] = old
		}
	}

	if b, err := json.MarshalIndent(live, "", "\t"); err == nil {
		os.MkdirAll(filepath.Dir(cachePath(root)), 0o755)
		os.WriteFile(cachePath(root), b, 0o644)
	}
	return live
}

func githubToken() string {
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t
	}
	// Local convenience: reuse the gh CLI's login if there is one.
	if out, err := exec.Command("gh", "auth", "token").Output(); err == nil {
		return strings.TrimSpace(string(out))
	}
	return ""
}

func fetchGitHub(ctx context.Context, d *Data, live *Live) error {
	token := githubToken()
	if token == "" {
		return fetchGitHubAnonymous(ctx, d, live)
	}

	var q strings.Builder
	fmt.Fprintf(&q, `query { user(login: %q) {
		total: repositories(ownerAffiliations: OWNER) { totalCount }
		public: repositories(ownerAffiliations: OWNER, privacy: PUBLIC) { totalCount }
		contributionsCollection { contributionCalendar { totalContributions
			weeks { contributionDays { date contributionCount contributionLevel } } } }
	}`, d.Site.GitHubUser)
	for i, p := range d.Projects {
		fmt.Fprintf(&q, "\n\tr%d: repository(owner: %q, name: %q) { url description stargazerCount primaryLanguage { name } }",
			i, d.Site.GitHubUser, p.Repo)
	}
	q.WriteString("\n}")

	var res struct {
		Data struct {
			User struct {
				Total                   struct{ TotalCount int }
				Public                  struct{ TotalCount int }
				ContributionsCollection struct {
					ContributionCalendar struct {
						TotalContributions int
						Weeks              []struct {
							ContributionDays []struct {
								Date              string
								ContributionCount int
								ContributionLevel string
							}
						}
					}
				}
			}
		}
		Errors []struct{ Message string }
	}
	raw := map[string]json.RawMessage{}
	body, _ := json.Marshal(map[string]string{"query": q.String()})
	if err := postJSON(ctx, "https://api.github.com/graphql", token, body, &res, &raw); err != nil {
		return err
	}
	if res.Data.User.Public.TotalCount == 0 && len(res.Errors) > 0 {
		return fmt.Errorf("graphql: %s", res.Errors[0].Message)
	}

	u := res.Data.User
	live.Total = u.Total.TotalCount
	live.Public = u.Public.TotalCount
	cal := u.ContributionsCollection.ContributionCalendar
	live.Contributions = cal.TotalContributions
	levels := map[string]int{"NONE": 0, "FIRST_QUARTILE": 1, "SECOND_QUARTILE": 2, "THIRD_QUARTILE": 3, "FOURTH_QUARTILE": 4}
	for _, w := range cal.Weeks {
		var week []Day
		for _, day := range w.ContributionDays {
			week = append(week, Day{day.Date, day.ContributionCount, levels[day.ContributionLevel]})
		}
		live.Weeks = append(live.Weeks, week)
	}

	// Curated repositories come back under aliases r0, r1, ...
	var data map[string]json.RawMessage
	json.Unmarshal(raw["data"], &data)
	for i, p := range d.Projects {
		var r struct {
			URL             string
			Description     string
			StargazerCount  int
			PrimaryLanguage *struct{ Name string }
		}
		if json.Unmarshal(data[fmt.Sprintf("r%d", i)], &r) != nil || r.URL == "" {
			log.Printf("github: project %q not found", p.Repo)
			continue
		}
		info := RepoInfo{URL: r.URL, Description: r.Description, Stars: r.StargazerCount}
		if r.PrimaryLanguage != nil {
			info.Language = r.PrimaryLanguage.Name
		}
		live.Repos[p.Repo] = info
	}
	return nil
}

// Without a token GitHub only tells us the public count.
func fetchGitHubAnonymous(ctx context.Context, d *Data, live *Live) error {
	var u struct {
		PublicRepos int `json:"public_repos"`
	}
	if err := getJSON(ctx, "https://api.github.com/users/"+d.Site.GitHubUser, &u); err != nil {
		return err
	}
	live.Public = u.PublicRepos
	log.Printf("github: no token (set GITHUB_TOKEN); only the public repo count is available")
	return nil
}

func fetchMirror(ctx context.Context, m Mirror) (time.Time, error) {
	var t time.Time
	switch m.API {
	case "github":
		var r struct {
			PushedAt time.Time `json:"pushed_at"`
		}
		err := getJSON(ctx, "https://api.github.com/repos/"+m.ID, &r)
		t = r.PushedAt
		return t, err
	case "gitlab":
		var r struct {
			LastActivityAt time.Time `json:"last_activity_at"`
		}
		err := getJSON(ctx, "https://gitlab.com/api/v4/projects/"+url.PathEscape(m.ID), &r)
		return r.LastActivityAt, err
	case "bitbucket":
		var r struct {
			UpdatedOn time.Time `json:"updated_on"`
		}
		err := getJSON(ctx, "https://api.bitbucket.org/2.0/repositories/"+m.ID, &r)
		return r.UpdatedOn, err
	}
	return t, fmt.Errorf("unknown api %q", m.API)
}

var client = &http.Client{Timeout: 15 * time.Second}

func getJSON(ctx context.Context, u string, into any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("User-Agent", "sush-us-build")
	if strings.HasPrefix(u, "https://api.github.com/") {
		if t := githubToken(); t != "" {
			req.Header.Set("Authorization", "Bearer "+t)
		}
	}
	return do(req, into)
}

func postJSON(ctx context.Context, u, token string, body []byte, into any, raw *map[string]json.RawMessage) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	req.Header.Set("User-Agent", "sush-us-build")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", u, resp.Status)
	}
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	if err := json.Unmarshal(buf.Bytes(), into); err != nil {
		return err
	}
	return json.Unmarshal(buf.Bytes(), raw)
}

func do(req *http.Request, into any) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", req.URL, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(into)
}
