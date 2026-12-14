package letters

import (
	"strings"
	"testing"
)

func TestWidthIsEachGlyphsAdvanceWithTrackingBetween(t *testing.T) {
	one, err := Mono.Width("x", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	five, err := Mono.Width("mmmmm", 100, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := 5*one + 4*2; five != want {
		t.Errorf("five glyphs with tracking are %.2f wide, want %.2f", five, want)
	}
}

func TestPathIsTheSameEveryTimeAndRefusesAMissingGlyph(t *testing.T) {
	text := Text{Face: Mono, S: "Why this site is numbered", Size: 17, X: 10, Y: 80, Fill: "#000"}
	a, err := text.Path()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := text.Path()
	if a != b || !strings.HasPrefix(a, `<path fill="#000" d="M`) {
		t.Errorf("paths differ, or aren't paths: %.60s", a)
	}
	if _, err := (Text{Face: Mono, S: "日本", Size: 10}).Path(); err == nil {
		t.Error("a glyph the face lacks was set")
	}
}

func TestBoundsHoldTheInkAndNoMore(t *testing.T) {
	text := Text{Face: Mono, S: "Hg", Size: 100, X: 50, Y: 200}
	x0, y0, x1, y1, err := text.Bounds()
	if err != nil {
		t.Fatal(err)
	}
	w, err := Mono.Width("Hg", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	// H rises well above the baseline and g falls below it; both sit inside the pen's
	// run, with no more than a side bearing to spare.
	if !(x0 > 50 && x0 < 60 && x1 < 50+w && x1 > 50+w-15) {
		t.Errorf("x from %.2f to %.2f, for a pen run from 50 to %.2f", x0, x1, 50+w)
	}
	if !(y0 < 200-60 && y0 > 200-100 && y1 > 200+10 && y1 < 200+40) {
		t.Errorf("y from %.2f to %.2f, for a baseline at 200", y0, y1)
	}

	x0, y0, x1, y1, err = (Text{Face: Mono, S: " ", Size: 10, X: 3, Y: 4}).Bounds()
	if err != nil || x0 != 3 || y0 != 4 || x1 != 3 || y1 != 4 {
		t.Errorf("a space's bounds = %v %v %v %v, %v; want an empty box at its start", x0, y0, x1, y1, err)
	}
}

func TestMonoSetsWhatTheSitesFacesSet(t *testing.T) {
	// The euro, trade mark, minus and division slash, a modifier apostrophe, and a
	// macron mark: characters the site's subsets hold beyond Latin, which Red Hat Mono
	// has. It has no arrows, though the site's list names them.
	if _, err := (Text{Face: Mono, S: "Foo™ costs €5 − 1∕2 ʻokina ā", Size: 17}).Path(); err != nil {
		t.Error(err)
	}
}
