package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/matthewaburton/matthewaburton/internal/site"
)

const fixture = "../../internal/site/testdata/site"

func load(t *testing.T) *site.Site {
	t.Helper()
	s, err := site.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func frame() string {
	var b strings.Builder
	b.WriteString("Hand-written.\n")
	for _, name := range []string{"opening", "selected", "now", "connections", "entries"} {
		begin, end := markers(name)
		b.WriteString(begin + "\nold\n" + end + "\n")
	}
	return b.String()
}

func TestRunWritesThenChecksAndRefusesAnotherRelease(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", frame())
	write("SITE", "v2.3.4\n")
	if err := run([]string{"-site", fixture, "-dir", dir, "-check"}); err == nil {
		t.Error("-check passed before anything was drawn")
	}
	if err := run([]string{"-site", fixture, "-dir", dir}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-site", fixture, "-dir", dir, "-check"}); err != nil {
		t.Errorf("-check after drawing: %v", err)
	}
	for _, name := range []string{"connections-light", "connections-dark"} {
		if _, err := os.Stat(filepath.Join(dir, "images", name+".svg")); err != nil {
			t.Error(err)
		}
	}

	write("SITE", "v2.3.5\n")
	if err := run([]string{"-site", fixture, "-dir", dir}); err == nil || !strings.Contains(err.Error(), "make site") {
		t.Errorf("drew from a checkout of another release: %v", err)
	}
}

func TestReadmeSections(t *testing.T) {
	s := load(t)
	out, err := writeReadme([]byte(frame()), s)
	if err != nil {
		t.Fatal(err)
	}
	r := string(out)
	for _, want := range []string{
		"Hand-written.\n",
		"**A title.** A lede.\n",
		// Selected work, in the order the home page gives, under its own heading.
		"## Selected work\n\n" +
			"- **[A note (2)](https://mattburton.dev/notes/a-note/)**  \n  A note.\n" +
			"- **[tool (1)](https://mattburton.dev/projects/tool/)**  \n  A tool. Source: [someone/tool](https://github.com/someone/tool)\n",
		// Current work as the home page shows it: the active lines, and a link to the rest.
		"## Current work\n\n<sub>Brought up to date in November 2026.</sub>\n\n" +
			"- `active` Launching [mattburton.dev](https://mattburton.dev/).\n\n" +
			"[Current work, in full →](https://mattburton.dev/now/)\n",
		"## How the work connects\n\n<a href=\"https://mattburton.dev/notes/\">\n<picture>\n" +
			"  <source media=\"(prefers-color-scheme: dark)\" srcset=\"" + raw + "images/connections-dark.svg\">",
		"Notice that tool (1) connects to two others, more than any other entry.",
		"- [Idea (3)](https://mattburton.dev/notes/#3), *open*: An idea.\n",
	} {
		if !strings.Contains(r, want) {
			t.Errorf("README lacks %q:\n%s", want, r)
		}
	}
	for _, not := range []string{"old", "gone", "A tool 1.0"} {
		if strings.Contains(r, not) {
			t.Errorf("README holds %q:\n%s", not, r)
		}
	}
	again, err := writeReadme(out, s)
	if err != nil || !bytes.Equal(again, out) {
		t.Errorf("a second write changed the README: %v", err)
	}
}

func TestAnEmptySectionLeavesOnlyItsMarkers(t *testing.T) {
	s := load(t)
	s.Home.Selected, s.Now = nil, nil
	out, err := writeReadme([]byte(frame()), s)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"selected", "now"} {
		begin, end := markers(name)
		if !strings.Contains(string(out), begin+"\n"+end+"\n") {
			t.Errorf("the %s section isn't empty:\n%s", name, out)
		}
	}
	if strings.Contains(string(out), "## Selected work") || strings.Contains(string(out), "## Current work") {
		t.Errorf("an empty section kept its heading:\n%s", out)
	}
}

func TestSiteTextIsPlainAndThisSiteIsNamed(t *testing.T) {
	s := load(t)
	s.Home.Lede = "This site's *own* words, from <this site> & [more]."
	s.Entries[0].Title = "Why this site is_numbered"
	s.Entries[0].Summary = "Built with `go` ~fast~."
	out, err := writeReadme([]byte(frame()), s)
	if err != nil {
		t.Fatal(err)
	}
	r := string(out)
	for _, want := range []string{
		"**A title.** [mattburton.dev](https://mattburton.dev/)'s \\*own\\* words, from \\<[mattburton.dev](https://mattburton.dev/)\\> \\& \\[more\\].\n",
		"- [Why this site is\\_numbered (1)](https://mattburton.dev/projects/tool/): Built with \\`go\\` \\~fast\\~.\n",
	} {
		if !strings.Contains(r, want) {
			t.Errorf("README lacks %q:\n%s", want, r)
		}
	}
}

func TestMarkdownReadsTheSitesTextAsPlainText(t *testing.T) {
	for in, want := range map[string]string{
		"Costs $5 and $6.":           `Costs \$5 and \$6.`,
		"Shipped :tada: and :+1:.":   "Shipped <span>:</span>tada: and <span>:</span>+1:.",
		"A :heavy_check_mark: here.": `A <span>:</span>heavy\_check\_mark: here.`,
		"Ratio 1:2, at 10:30.":       "Ratio 1:2, at 10:30.",
	} {
		if got := md(in); got != want {
			t.Errorf("md(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"- not a list":    `\- not a list`,
		"+ nor this":      `\+ nor this`,
		"# nor a heading": `\# nor a heading`,
		"12. nor a count": `12\. nor a count`,
		"3) nor this":     `3\) nor this`,
		"A plain line.":   "A plain line.",
		"10 items, - ok":  "10 items, - ok",
	} {
		if got := lead(in); got != want {
			t.Errorf("lead(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReplaceRefusesMissingRepeatedOrMisplacedMarkers(t *testing.T) {
	b, e := markers("x")
	for name, in := range map[string]string{
		"no markers":     "Just prose.\n",
		"end first":      e + "\n" + b + "\n",
		"repeated begin": b + "\n" + b + "\n" + e + "\n",
		"repeated end":   b + "\n" + e + "\n" + e + "\n",
		"begin mid-line": "Text " + b + "\n" + e + "\n",
		"end mid-line":   b + "\n" + e + " text\n",
		"end at the end": b + "\n" + e,
	} {
		if _, err := replace([]byte(in), "x", "body\n"); err == nil {
			t.Errorf("%s: replace accepted it", name)
		}
	}
}

func TestCaptionSaysWhatToNotice(t *testing.T) {
	for _, c := range []struct {
		entries []site.Entry
		want    string
	}{
		{
			[]site.Entry{{Number: 1, Title: "a", Connects: []int{2}}, {Number: 2, Title: "b"},
				{Number: 3, Title: "c", Connects: []int{4}}, {Number: 4, Title: "d"}, {Number: 5, Title: "e"}},
			"Notice that a (1), b (2), c (3), and d (4) connect to one other each, more than any other entry.",
		},
		{
			// When every entry ties, none connects to more than another.
			[]site.Entry{{Number: 1, Title: "a", Connects: []int{2}}, {Number: 2, Title: "b"}},
			"Notice that every entry connects to one other.",
		},
		{
			[]site.Entry{{Number: 1, Title: "a"}, {Number: 2, Title: "b"}},
			"refers to it.",
		},
	} {
		if got := caption(&site.Site{Entries: c.entries}); !strings.HasSuffix(got, c.want) {
			t.Errorf("caption: %s\nwant it to end %q", got, c.want)
		}
	}
}

func TestCountAndSeries(t *testing.T) {
	if count(6) != "six" || count(13) != "13" {
		t.Errorf("count: %s, %s", count(6), count(13))
	}
	if series([]string{"a", "b"}) != "a and b" || series([]string{"a", "b", "c"}) != "a, b, and c" {
		t.Errorf("series")
	}
}

// coordinate is a number in the figure's markup: a path's points, a circle's center.
var coordinate = regexp.MustCompile(`-?\d+\.\d+`)

func TestTheFigureFitsItsFrame(t *testing.T) {
	s := load(t)
	svg, err := figureSVG(s, s.Light)
	if err != nil {
		t.Fatal(err)
	}
	var x0, y0, w, h float64
	_, frameAttr, _ := strings.Cut(svg, `viewBox="`)
	if _, err := fmt.Sscanf(frameAttr, `%f %f %f %f"`, &x0, &y0, &w, &h); err != nil {
		t.Fatal(err)
	}
	if math.Abs(x0+w/2-figCX) > 0.01 {
		t.Errorf("the frame's center is %.2f, not the ring's %.2f", x0+w/2, figCX)
	}
	// Every path's points, every circle's edge, inside the frame.
	for _, el := range regexp.MustCompile(`<(path|circle) [^>]*>`).FindAllString(svg, -1) {
		if strings.HasPrefix(el, "<circle") {
			var cx, cy, r float64
			_, attrs, _ := strings.Cut(el, "cx=")
			if _, err := fmt.Sscanf(attrs, `"%f" cy="%f" r="%f"`, &cx, &cy, &r); err != nil {
				t.Fatal(err)
			}
			if cx-r < x0 || cy-r < y0 || cx+r > x0+w || cy+r > y0+h {
				t.Errorf("circle outside the frame: %s", el)
			}
			continue
		}
		_, d, _ := strings.Cut(el, ` d="`)
		nums := coordinate.FindAllString(d, -1)
		for i := 0; i+1 < len(nums); i += 2 {
			x, errX := strconv.ParseFloat(nums[i], 64)
			y, errY := strconv.ParseFloat(nums[i+1], 64)
			if errX != nil || errY != nil {
				t.Fatalf("%s: %v %v", el, errX, errY)
			}
			if x < x0 || y < y0 || x > x0+w || y > y0+h {
				t.Errorf("point %.2f, %.2f outside the frame %.2f %.2f %.2f %.2f", x, y, x0, y0, w, h)
				break
			}
		}
	}
}

func TestTheFigureRefusesACrowdedRing(t *testing.T) {
	s := load(t)
	s.Entries = nil
	for n := 1; n <= 40; n++ {
		s.Entries = append(s.Entries, site.Entry{Number: n, Kind: "note", Title: fmt.Sprintf("A long title for entry number %d", n)})
	}
	if _, err := figureSVG(s, s.Light); err == nil || !strings.Contains(err.Error(), "over") {
		t.Errorf("figureSVG = %v, want a refusal to set one label over another", err)
	}
}

// grown returns a site of the entries mattburton.dev has now, the twelve of its first
// release, and more after them up to n, their titles and kinds taken in turn from the
// first twelve.
func grown(n int) *site.Site {
	first := []site.Entry{
		{Kind: "project", Title: "xmind-mcp", Connects: []int{2, 3, 4, 5, 6, 8}},
		{Kind: "project", Title: "sheets-mcp", Connects: []int{1, 3, 4, 5, 8}},
		{Kind: "project", Title: "agent-skills", Connects: []int{1, 2, 4, 5, 6, 11}},
		{Kind: "project", Title: "golem", Connects: []int{1, 2, 3, 8}},
		{Kind: "project", Title: "trello-mcp", Connects: []int{1, 2, 3, 8}},
		{Kind: "project", Title: "typograms", Connects: []int{1, 3}},
		{Kind: "project", Title: "The Predictioneer's Game skill"},
		{Kind: "project", Title: "mab-go/logging", Connects: []int{1, 2, 4, 5}},
		{Kind: "lab", Title: "Kerando", Connects: []int{10}},
		{Kind: "lab", Title: "Mundology", Connects: []int{9}},
		{Kind: "project", Title: "Critical Rhino", Connects: []int{3, 12}},
		{Kind: "note", Title: "Why this site is numbered", Connects: []int{11}},
	}
	s := &site.Site{}
	for k := 1; k <= n; k++ {
		e := first[(k-1)%len(first)]
		e.Number = k
		if k > len(first) {
			e.Connects = []int{k - 1}
		}
		s.Entries = append(s.Entries, e)
	}
	return s
}

func TestTheFigureDrawsTheSiteAsItGrows(t *testing.T) {
	for n := 12; n <= 28; n++ {
		if _, err := figureSVG(grown(n), map[string]string{}); err != nil {
			t.Errorf("%d entries: %v", n, err)
		}
	}
}

func TestBoxesOverlapAndComeNear(t *testing.T) {
	a := box{0, 0, 10, 10}
	for _, c := range []struct {
		b    box
		want bool
	}{
		{box{5, 5, 15, 15}, true},
		{box{10, 0, 20, 10}, false}, // touching edges share no area
		{box{-5, 2, 1, 3}, true},
		{box{11, 11, 12, 12}, false},
	} {
		if got := a.overlaps(c.b); got != c.want {
			t.Errorf("%v overlaps %v = %v", a, c.b, got)
		}
	}
	for _, c := range []struct {
		p    pt
		want bool
	}{
		{pt{5, 5}, true},    // inside
		{pt{14, 5}, true},   // 4 from the right edge
		{pt{14, 14}, false}, // 4 from each edge at the corner, more than 5 away
		{pt{13, 13}, true},  // about 4.2 from the corner
	} {
		if got := a.near(c.p, 5); got != c.want {
			t.Errorf("near(%v, 5) = %v", c.p, got)
		}
	}
}

func TestCrowdedFindsALabelOverALabelOrACircle(t *testing.T) {
	a := label{"a", box{0, 0, 100, 20}}
	b := label{"b", box{0, 30, 100, 50}}
	ring := []circle{{site.Entry{Number: 1, Title: "one"}, pt{200, 10}}}
	if err := crowded([]label{a, b}, ring); err != nil {
		t.Errorf("apart: %v", err)
	}
	over := label{"over", box{50, 10, 150, 40}}
	if err := crowded([]label{a, b, over}, ring); err == nil || !strings.Contains(err.Error(), `"over" over "a"`) {
		t.Errorf("over a label: %v", err)
	}
	reach := label{"reach", box{110, 0, 185, 20}}
	if err := crowded([]label{a, reach}, ring); err == nil || !strings.Contains(err.Error(), "circle of one (1)") {
		t.Errorf("over a circle: %v", err)
	}
}
