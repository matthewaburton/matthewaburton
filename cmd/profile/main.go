// Command profile draws Matt Burton's GitHub profile from mattburton.dev's source: the
// home page's opening; Selected work, every entry, and the figure of how the entries
// connect; and Current work. It writes them into README.md between its markers, and
// the figure into images/, light and dark. Everything else in the README is written
// by hand and kept as it is.
//
// -site names a checkout of the site at the release that SITE names; make site makes
// one. With -check it writes nothing, and fails if any file differs from what it
// would write. The same release draws the same bytes every time.
//
//	go run ./cmd/profile -site build/site
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewaburton/matthewaburton/internal/site"
)

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "profile:", err)
		os.Exit(1)
	}
}

// file is one file the program writes, and what draws it.
type file struct {
	name string
	draw func() ([]byte, error)
}

func run(args []string) error {
	fl := flag.NewFlagSet("profile", flag.ContinueOnError)
	siteDir := fl.String("site", "build/site", "a checkout of mattburton.dev's source at the release SITE names")
	dir := fl.String("dir", ".", "the directory that holds README.md and images/")
	check := fl.Bool("check", false, "write nothing; fail if a file is missing or stale")
	if err := fl.Parse(args); err != nil {
		return err
	}

	s, err := site.Load(*siteDir)
	if err != nil {
		return err
	}
	if err := matchesSITE(*dir, s); err != nil {
		return err
	}
	readme, err := os.ReadFile(filepath.Join(*dir, "README.md"))
	if err != nil {
		return err
	}

	theme := func(f func(*site.Site, map[string]string) (string, error), c map[string]string) func() ([]byte, error) {
		return func() ([]byte, error) {
			svg, err := f(s, c)
			return []byte(svg), err
		}
	}
	files := []file{
		{"images/connections-light.svg", theme(figureSVG, s.Light)},
		{"images/connections-dark.svg", theme(figureSVG, s.Dark)},
		{"README.md", func() ([]byte, error) { return writeReadme(readme, s) }},
	}

	var stale []string
	for _, f := range files {
		data, err := f.draw()
		if err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
		path := filepath.Join(*dir, f.name)
		if !*check {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return err
			}
			continue
		}
		old, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if !bytes.Equal(old, data) {
			stale = append(stale, f.name)
		}
	}
	if len(stale) > 0 {
		return errors.New("missing or stale, so run make profile: " + strings.Join(stale, ", "))
	}
	return nil
}

// matchesSITE fails unless the site's VERSION is the release that the SITE file in dir
// names, so that the profile is never drawn from a checkout of some other release, or
// of work not yet released.
func matchesSITE(dir string, s *site.Site) error {
	data, err := os.ReadFile(filepath.Join(dir, "SITE"))
	if err != nil {
		return err
	}
	want := strings.TrimPrefix(strings.TrimSpace(string(data)), "v")
	if s.Version != want {
		return fmt.Errorf("SITE names v%s, but the checkout is %s; run make site", want, s.Version)
	}
	return nil
}
