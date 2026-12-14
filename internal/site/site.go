// Package site reads what the profile is drawn from out of a checkout of
// mattburton.dev's source: the home page's opening, current work, the numbered
// entries, and the colors of the design.
//
// It reads only what the site has already checked. The site's build refuses a broken
// entry, cross-reference or token, so this package checks no more than it needs to
// draw safely.
package site

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Origin is the site's address. Every link the profile makes to the site starts here.
const Origin = "https://mattburton.dev"

// Site is what the profile draws from.
type Site struct {
	// Version is the site's release, from its VERSION file.
	Version string
	Home    Home
	// Now is current work, or nil until the site has a now.md.
	Now *Now
	// Entries are every entry not withdrawn, in number order.
	Entries []Entry
	// Light and Dark are the design's colors in each theme, by token name.
	Light, Dark map[string]string
}

// Home is the home page's opening.
type Home struct {
	Title    string `yaml:"title"`
	Lede     string `yaml:"lede"`
	Selected []int  `yaml:"selected"`
}

// Now is current work: the month it was last brought up to date, and each line.
type Now struct {
	Updated string `yaml:"updated"`
	Items   []struct {
		State string `yaml:"state"`
		Text  string `yaml:"text"`
	} `yaml:"items"`
}

// Entry is one numbered entry.
type Entry struct {
	// Slug is the entry's file name without .md, which names its address.
	Slug       string `yaml:"-"`
	Kind       string `yaml:"kind"`
	Number     int    `yaml:"number"`
	Title      string `yaml:"title"`
	Summary    string `yaml:"summary"`
	Repository string `yaml:"repository"`
	Connects   []int  `yaml:"connects"`
	Confidence string `yaml:"confidence"`
	Withdrawn  string `yaml:"withdrawn"`
}

// URL returns the entry's address on the site: a project's or a note's own page, or a
// lab entry's row in the Writing index, since a lab entry has no page.
func (e Entry) URL() string {
	switch e.Kind {
	case "project":
		return Origin + "/projects/" + e.Slug + "/"
	case "note":
		return Origin + "/notes/" + e.Slug + "/"
	default:
		return fmt.Sprintf("%s/notes/#%d", Origin, e.Number)
	}
}

// Entry returns the entry numbered n, if it is current.
func (s *Site) Entry(n int) (Entry, bool) {
	for _, e := range s.Entries {
		if e.Number == n {
			return e, true
		}
	}
	return Entry{}, false
}

// Load reads the site from a checkout of its source at dir.
func Load(dir string) (*Site, error) {
	var s Site
	version, err := os.ReadFile(filepath.Join(dir, "VERSION"))
	if err != nil {
		return nil, err
	}
	s.Version = strings.TrimSpace(string(version))

	content := filepath.Join(dir, "src", "content")
	if err := frontMatter(filepath.Join(content, "home.md"), &s.Home); err != nil {
		return nil, err
	}
	// Until the site has current work, it shows none, and neither does the profile.
	var now Now
	switch err := frontMatter(filepath.Join(content, "now.md"), &now); {
	case err == nil:
		s.Now = &now
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}

	paths, err := filepath.Glob(filepath.Join(content, "entries", "*.md"))
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		var e Entry
		if err := frontMatter(p, &e); err != nil {
			return nil, err
		}
		if e.Withdrawn != "" {
			continue
		}
		e.Slug = strings.TrimSuffix(filepath.Base(p), ".md")
		s.Entries = append(s.Entries, e)
	}
	sort.Slice(s.Entries, func(i, j int) bool { return s.Entries[i].Number < s.Entries[j].Number })
	if len(s.Entries) == 0 {
		return nil, fmt.Errorf("%s: no entries", content)
	}
	for _, n := range s.Home.Selected {
		if _, ok := s.Entry(n); !ok {
			return nil, fmt.Errorf("home.md selects %d, which is not a current entry", n)
		}
	}

	s.Light, s.Dark, err = colors(filepath.Join(dir, "docs", "design.md"))
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// frontMatter decodes the file at path's front matter into v: the YAML between its
// first line, three dashes, and the next line of three dashes. Lines may end in a
// carriage return and a newline.
func frontMatter(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(data, []byte("---\n"))
	if !ok {
		return fmt.Errorf("%s: no front matter", path)
	}
	var yamlText []byte
	switch i := bytes.Index(rest, []byte("\n---\n")); {
	case bytes.HasPrefix(rest, []byte("---\n")) || bytes.Equal(rest, []byte("---")):
		// The front matter is empty.
	case i >= 0:
		yamlText = rest[:i+1]
	case bytes.HasSuffix(rest, []byte("\n---")):
		yamlText = rest[:len(rest)-3]
	default:
		return fmt.Errorf("%s: front matter with no closing line of three dashes", path)
	}
	if err := yaml.Unmarshal(yamlText, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// colorRow is a row of a color table in the design notes: a token, its light value and
// its dark value.
var colorRow = regexp.MustCompile("^\\| `([a-z0-9-]+)` +\\| `(#[0-9A-Fa-f]{6})` +\\| `(#[0-9A-Fa-f]{6})` +\\|")

// colors reads the design's colors, in each theme, from the tables in the design
// notes, which the site's make tokens:check holds to its tokens.
func colors(path string) (light, dark map[string]string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }() // read only; a scan error is the one to report
	light, dark = map[string]string{}, map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := colorRow.FindStringSubmatch(sc.Text()); m != nil {
			light[m[1]], dark[m[1]] = strings.ToLower(m[2]), strings.ToLower(m[3])
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	for _, token := range []string{"paper", "rule", "margin", "ink", "ink2", "accent"} {
		if light[token] == "" {
			return nil, nil, fmt.Errorf("%s: no color for %s", path, token)
		}
	}
	return light, dark, nil
}
