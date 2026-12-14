package site

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadReadsTheFixtureSite(t *testing.T) {
	s, err := Load("testdata/site")
	if err != nil {
		t.Fatal(err)
	}
	if s.Version != "2.3.4" || s.Home.Title != "A title." || !reflect.DeepEqual(s.Home.Selected, []int{2, 1}) {
		t.Errorf("version %q, home %+v", s.Version, s.Home)
	}
	if s.Now.Updated != "2026-11" || len(s.Now.Items) != 2 || s.Now.Items[0].State != "active" {
		t.Errorf("now %+v", s.Now)
	}

	// The withdrawn entry is left out, and the rest are in number order, each at the
	// address its kind gives it.
	var got []string
	for _, e := range s.Entries {
		got = append(got, e.URL())
	}
	want := []string{
		Origin + "/projects/tool/",
		Origin + "/notes/a-note/",
		Origin + "/notes/#3",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("addresses %v, want %v", got, want)
	}
	if _, ok := s.Entry(4); ok {
		t.Error("the withdrawn entry is current")
	}

	if s.Light["accent"] != "#a63c14" || s.Dark["ink"] != "#f3ead3" {
		t.Errorf("colors: light %v, dark %v", s.Light, s.Dark)
	}
}

func TestLoadRefusesASelectionThatIsNotAnEntry(t *testing.T) {
	dir := fixtureCopy(t)
	home := filepath.Join(dir, "src", "content", "home.md")
	if err := os.WriteFile(home, []byte("---\ntitle: T\nlede: L\nselected: [4]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Error("Load accepted a selection of a withdrawn entry")
	}
}

// fixtureCopy returns a copy of the fixture site that a test may change.
func fixtureCopy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/site")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadWithoutCurrentWorkHasNone(t *testing.T) {
	dir := fixtureCopy(t)
	if err := os.Remove(filepath.Join(dir, "src", "content", "now.md")); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Now != nil {
		t.Errorf("now = %+v, want none", s.Now)
	}
}

func TestFrontMatterReadsLinesThatEndInAReturn(t *testing.T) {
	dir := fixtureCopy(t)
	home := filepath.Join(dir, "src", "content", "home.md")
	if err := os.WriteFile(home, []byte("---\r\ntitle: T\r\nlede: L --- dashes inside\r\nselected: [1]\r\n---\r\n\r\nBody.\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Home.Title != "T" || s.Home.Lede != "L --- dashes inside" || !reflect.DeepEqual(s.Home.Selected, []int{1}) {
		t.Errorf("home = %+v", s.Home)
	}
}

func TestFrontMatterRefusesAFileWithoutIt(t *testing.T) {
	for name, text := range map[string]string{
		"none":           "title: T\n",
		"not first":      "\n---\ntitle: T\n---\n",
		"never closed":   "---\ntitle: T\n",
		"closed in-line": "---\ntitle: T ---\n",
	} {
		path := filepath.Join(t.TempDir(), "home.md")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		var h Home
		if err := frontMatter(path, &h); err == nil {
			t.Errorf("%s: frontMatter read %+v", name, h)
		}
	}
	for name, text := range map[string]string{
		"empty":             "---\n---\nBody.\n",
		"closed at the end": "---\ntitle: T\n---",
	} {
		path := filepath.Join(t.TempDir(), "home.md")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		var h Home
		if err := frontMatter(path, &h); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
