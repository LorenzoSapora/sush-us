package site

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is data/site.yaml.
type Config struct {
	Title       string         `yaml:"title"`
	Tagline     string         `yaml:"tagline"`
	Description string         `yaml:"description"`
	URL         string         `yaml:"url"`
	Author      string         `yaml:"author"`
	Email       string         `yaml:"email"`
	Location    string         `yaml:"location"`
	Repo        string         `yaml:"repo"`   // canonical repo, e.g. https://github.com/LorenzoSapora/sush-us
	Branch      string         `yaml:"branch"` // branch the "Edit this page" link points at
	GitHubUser  string         `yaml:"github_user"`
	Since       map[string]int `yaml:"since"` // named start years, used by <!--@since:name-->
	GPG         struct {
		Key         string `yaml:"key"`
		Fingerprint string `yaml:"fingerprint"`
	} `yaml:"gpg"`
	Nav     []Link `yaml:"nav"`
	Social  []Link `yaml:"social"`
	Contact []Link `yaml:"contact"`
}

// Link is a labelled URL with an optional icon from assets/icons.
type Link struct {
	Label string `yaml:"label"`
	Href  string `yaml:"href"`
	Text  string `yaml:"text"` // visible text when it differs from Label
	Icon  string `yaml:"icon"`
	Note  string `yaml:"note"`
}

// Skills is data/skills.yaml.
type Skills struct {
	Current []SkillGroup `yaml:"current"`
	Legacy  struct {
		Why   string  `yaml:"why"`
		Items []Skill `yaml:"items"`
	} `yaml:"legacy"`
}

type SkillGroup struct {
	Group string  `yaml:"group"`
	Items []Skill `yaml:"items"`
}

// Skill is written in YAML as `- Laravel: "#ff2d20"`, or just `- Laravel`
// for a plain pill.
type Skill struct {
	Name  string
	Color string
}

func (s *Skill) UnmarshalYAML(n *yaml.Node) error {
	switch {
	case n.Kind == yaml.ScalarNode:
		s.Name = n.Value
	case n.Kind == yaml.MappingNode && len(n.Content) == 2:
		s.Name, s.Color = n.Content[0].Value, n.Content[1].Value
	default:
		return fmt.Errorf("line %d: a skill is `Name` or `Name: \"#colour\"`", n.Line)
	}
	return nil
}

// Class is the CSS class that carries the skill's colour.
func (s Skill) Class() string { return "t-" + slug(s.Name) }

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Client is one entry of data/clients.yaml; Logo names assets/clients/<logo>.svg.
type Client struct {
	Name string `yaml:"name"`
	Logo string `yaml:"logo"`
	URL  string `yaml:"url"`
}

// Project is one entry of data/projects.yaml, enriched from GitHub at build time.
type Project struct {
	Repo        string   `yaml:"repo"` // name under github_user
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Tags        []string `yaml:"tags"`
	URL         string   `yaml:"-"`
}

// Mirror is one entry of data/mirrors.yaml.
type Mirror struct {
	Name      string `yaml:"name"`
	URL       string `yaml:"url"`     // this repository on the host
	Profile   string `yaml:"profile"` // the profile on the host
	Canonical bool   `yaml:"canonical"`
	API       string `yaml:"api"` // github | gitlab | bitbucket: where "last updated" comes from
	ID        string `yaml:"id"`  // owner/name on that host
	Icon      string `yaml:"icon"`
}

// Data is everything under data/.
type Data struct {
	Site     Config
	Skills   Skills
	Clients  []Client
	Projects []Project
	Mirrors  []Mirror
}

func loadData(root string) (*Data, error) {
	d := &Data{}
	files := []struct {
		name string
		into any
	}{
		{"site.yaml", &d.Site},
		{"skills.yaml", &d.Skills},
		{"clients.yaml", &d.Clients},
		{"projects.yaml", &d.Projects},
		{"mirrors.yaml", &d.Mirrors},
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, "data", f.name))
		if err != nil {
			return nil, err
		}
		if err := yaml.Unmarshal(b, f.into); err != nil {
			return nil, fmt.Errorf("data/%s: %w", f.name, err)
		}
	}
	if d.Site.URL == "" || d.Site.Title == "" {
		return nil, fmt.Errorf("data/site.yaml: url and title are required")
	}
	return d, nil
}
