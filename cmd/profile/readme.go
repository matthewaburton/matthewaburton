package main

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/matthewaburton/matthewaburton/internal/site"
)

// raw is where the profile finds its figure. The address is absolute, since a profile
// README is shown outside its repository.
const raw = "https://raw.githubusercontent.com/matthewaburton/matthewaburton/main/"

// A section of the README that this program writes sits between a begin and an end
// marker, each on a line of its own. A section writes its own heading, so one with
// nothing in it leaves nothing behind.
func markers(name string) (begin, end string) {
	return "<!-- begin " + name + ": written by cmd/profile from mattburton.dev's source -->",
		"<!-- end " + name + " -->"
}

// writeReadme returns readme with every section this program writes written from s.
func writeReadme(readme []byte, s *site.Site) ([]byte, error) {
	sections := []struct {
		name string
		body func(*site.Site) string
	}{
		{"opening", openingSection},
		{"selected", selectedSection},
		{"now", nowSection},
		{"connections", connectionsSection},
		{"entries", entriesSection},
	}
	var err error
	for _, sec := range sections {
		if readme, err = replace(readme, sec.name, sec.body(s)); err != nil {
			return nil, err
		}
	}
	return readme, nil
}

// replace returns readme with what lies between the named section's markers replaced
// by body. It fails unless each marker appears exactly once, on a line of its own,
// begin before end.
func replace(readme []byte, name, body string) ([]byte, error) {
	begin, end := markers(name)
	i, err := line(readme, begin)
	if err != nil {
		return nil, err
	}
	j, err := line(readme, end)
	if err != nil {
		return nil, err
	}
	if j < i {
		return nil, fmt.Errorf("README.md has %q before %q", end, begin)
	}
	var b bytes.Buffer
	b.Write(readme[:i+len(begin)])
	b.WriteString("\n")
	b.WriteString(body)
	b.Write(readme[j:])
	return b.Bytes(), nil
}

// line returns where marker starts in readme, failing unless it appears exactly once
// and on a line of its own.
func line(readme []byte, marker string) (int, error) {
	if n := bytes.Count(readme, []byte(marker)); n != 1 {
		return 0, fmt.Errorf("README.md has %q %d times, not once", marker, n)
	}
	i := bytes.Index(readme, []byte(marker))
	after := readme[i+len(marker):]
	if (i > 0 && readme[i-1] != '\n') || !bytes.HasPrefix(after, []byte("\n")) {
		return 0, fmt.Errorf("README.md has %q, but not on a line of its own", marker)
	}
	return i, nil
}

// plain escapes the characters Markdown, or GitHub's math, would read as markup, since
// the site sets its titles, summaries, and lines as plain text.
var plain = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`,
	"<", `\<`, ">", `\>`, "&", `\&`, "~", `\~`, "$", `\$`,
)

// emojiCode is a word between colons, escaped, which GitHub would show as an emoji. A
// backslash doesn't stop it; a colon in an element of its own does.
var emojiCode = regexp.MustCompile(`:((?:[a-z0-9+-]|\\_)+):`)

// md returns s, plain text from the site, as Markdown that reads the same.
func md(s string) string {
	return emojiCode.ReplaceAllString(plain.Replace(s), "<span>:</span>$1:")
}

// blockMark is what, at the start of a line, Markdown would read as a list item, a
// heading, or a quotation.
var blockMark = regexp.MustCompile(`^([-+#]|\d+[.)])`)

// lead returns s, Markdown from md, safe to begin a line with.
func lead(s string) string {
	return blockMark.ReplaceAllStringFunc(s, func(m string) string {
		return m[:len(m)-1] + `\` + m[len(m)-1:]
	})
}

// thisSite is the site's name for itself, which on GitHub would name GitHub.
var thisSite = regexp.MustCompile(`(?i)\bthis site\b`)

// prose returns a sentence from the site as Markdown, with "this site" made the
// site's own name and a link to it. Titles are names, and keep their words.
func prose(s string) string {
	return thisSite.ReplaceAllLiteralString(md(s), "[mattburton.dev]("+site.Origin+"/)")
}

// picture is an image in both themes, the dark one for a reader whose GitHub is dark.
func picture(name, alt string) string {
	return fmt.Sprintf("<picture>\n  <source media=\"(prefers-color-scheme: dark)\" srcset=\"%simages/%s-dark.svg\">\n"+
		"  <img src=\"%simages/%s-light.svg\" width=\"100%%\" alt=\"%s\">\n</picture>\n", raw, name, raw, name, escape(alt))
}

// openingSection is the home page's opening: its title, and its lede.
func openingSection(s *site.Site) string {
	return fmt.Sprintf("**%s** %s\n", md(s.Home.Title), prose(s.Home.Lede))
}

// ref is an entry as the site cross-refers to one, its title and its number, linked
// to its address.
func ref(e site.Entry) string {
	return fmt.Sprintf("[%s (%d)](%s)", md(e.Title), e.Number, e.URL())
}

// selectedSection is Selected work, the entries the home page leads with, in its
// order.
func selectedSection(s *site.Site) string {
	if len(s.Home.Selected) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Selected work\n\n")
	for _, n := range s.Home.Selected {
		e, _ := s.Entry(n)
		fmt.Fprintf(&b, "- **%s**  \n  %s", ref(e), lead(prose(e.Summary)))
		if e.Repository != "" {
			fmt.Fprintf(&b, " Source: [%s](%s)", md(strings.TrimPrefix(e.Repository, "https://github.com/")), e.Repository)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// nowSection is Current work as the home page shows it: the month it was brought up to
// date, the active lines, and a link to the rest.
func nowSection(s *site.Site) string {
	if s.Now == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Current work\n\n")
	if t, err := time.Parse("2006-01", s.Now.Updated); err == nil {
		fmt.Fprintf(&b, "<sub>Brought up to date in %s.</sub>\n\n", t.Format("January 2006"))
	}
	active := false
	for _, item := range s.Now.Items {
		if item.State == "active" {
			fmt.Fprintf(&b, "- `%s` %s\n", item.State, prose(item.Text))
			active = true
		}
	}
	if active {
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "[Current work, in full →](%s/now/)\n", site.Origin)
	return b.String()
}

// connectionsSection is the figure of how the entries connect, and its caption.
func connectionsSection(s *site.Site) string {
	// The figure links to the Writing index, where every entry is. A picture inside a
	// link of its own keeps GitHub from wrapping its image in a link to the image, which
	// would take the image out of the picture and lose the dark one.
	return "## How the work connects\n\n<a href=\"" + site.Origin + "/notes/\">\n" +
		picture("connections", figureAlt(s)) + "</a>\n\n*" + caption(s) + "*\n"
}

// caption says what to notice in the figure: the entry that connects to the most
// others.
func caption(s *site.Site) string {
	degree := map[int]int{}
	for _, p := range edges(s) {
		degree[p[0]]++
		degree[p[1]]++
	}
	most := 0
	for _, d := range degree {
		most = max(most, d)
	}
	var top []site.Entry
	for _, e := range s.Entries {
		if most > 0 && degree[e.Number] == most {
			top = append(top, e)
		}
	}
	sort.Slice(top, func(i, j int) bool { return top[i].Number < top[j].Number })
	key := "Every entry, by number, with a line to each entry it refers to or that refers to it."
	switch {
	case len(top) == 0:
		return key
	case len(top) == len(s.Entries):
		return fmt.Sprintf("%s Notice that every entry connects to %s.", key, others(most))
	case len(top) == 1:
		return fmt.Sprintf("%s Notice that %s (%d) connects to %s, more than any other entry.",
			key, md(top[0].Title), top[0].Number, others(most))
	default:
		names := make([]string, len(top))
		for i, e := range top {
			names[i] = fmt.Sprintf("%s (%d)", md(e.Title), e.Number)
		}
		return fmt.Sprintf("%s Notice that %s connect to %s each, more than any other entry.",
			key, series(names), others(most))
	}
}

// count writes n as a word up to twelve, and as figures past it.
func count(n int) string {
	words := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return fmt.Sprint(n)
}

// others says how many other entries an entry connects to.
func others(n int) string {
	if n == 1 {
		return "one other"
	}
	return count(n) + " others"
}

// series joins items as a list in prose, with a serial comma.
func series(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	}
	return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
}

// entriesSection is every entry, in number order, folded away.
func entriesSection(s *site.Site) string {
	var b strings.Builder
	b.WriteString("<details>\n<summary>Every entry, in the order it was written</summary>\n\n")
	for _, e := range s.Entries {
		fmt.Fprintf(&b, "- %s", ref(e))
		if e.Confidence != "" {
			fmt.Fprintf(&b, ", *%s*", md(e.Confidence))
		}
		fmt.Fprintf(&b, ": %s\n", prose(e.Summary))
	}
	b.WriteString("\n</details>\n")
	return b.String()
}
