package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/matthewaburton/matthewaburton/internal/letters"
	"github.com/matthewaburton/matthewaburton/internal/site"
)

// The figure sets every entry on a ring by its number, as a clock face sets its hours,
// and joins two entries with a line where either refers to the other. The ring has as
// many places as the highest current number, which sits at the top: a new entry moves
// the others round to make room, and a withdrawn entry below the highest leaves its
// place empty. The figure has no ground of its own: it sits on the page, as the site's
// diagrams do.
//
// Each title sits outside the ring, beyond its circle: to the right of the ring's
// center, it starts there; to the left, it ends there. Only a title alone at the very
// top or bottom is centered over or under its circle; with neighbors near it, it moves
// a line further out, clear of theirs. The ring grows once its places would sit closer
// than figSpacing apart.
//
// Its frame fits what it draws, centered on the ring, so no label is cut off and no
// width is wasted. It refuses to set a label over another label or over a circle, so a
// ring grown too crowded fails to draw instead of drawing badly. Sizes are in pixels.
const (
	figCX, figCY = 600.0, 292.0 // the ring's center
	figR         = 206.0        // the ring's least radius
	figSpacing   = 64.0         // the least distance along the ring between two places
	figNode      = 21.0         // each entry's circle
	figLabel     = 16.0         // from a circle to its label
	figKeyGap    = 40.0         // from the lowest label to the key's baseline
	figMargin    = 12.0         // around everything drawn
	labelSize    = 17.0
	numSize      = 18.0
	keySize      = 15.0
)

// edges returns each pair of entries where either refers to the other, the lower
// number first, in order.
func edges(s *site.Site) [][2]int {
	seen := map[[2]int]bool{}
	var out [][2]int
	for _, e := range s.Entries {
		for _, n := range e.Connects {
			if _, ok := s.Entry(n); !ok || n == e.Number {
				continue
			}
			p := [2]int{min(e.Number, n), max(e.Number, n)}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

// pt is a point on the image.
type pt struct{ x, y float64 }

// box is a rectangle on the image, from its left and top to its right and bottom.
type box struct{ x0, y0, x1, y1 float64 }

// empty is the box that holds nothing, which any union replaces.
var empty = box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}

// union returns the box that holds both a and b.
func (a box) union(b box) box {
	return box{min(a.x0, b.x0), min(a.y0, b.y0), max(a.x1, b.x1), max(a.y1, b.y1)}
}

// overlaps reports whether a and b share any area.
func (a box) overlaps(b box) bool {
	return a.x0 < b.x1 && b.x0 < a.x1 && a.y0 < b.y1 && b.y0 < a.y1
}

// near reports whether any of a comes within r of p.
func (a box) near(p pt, r float64) bool {
	dx, dy := max(a.x0-p.x, 0, p.x-a.x1), max(a.y0-p.y, 0, p.y-a.y1)
	return float64(dx*dx)+float64(dy*dy) < float64(r*r)
}

// around returns the box that holds a circle at p of radius r.
func around(p pt, r float64) box {
	return box{p.x - r, p.y - r, p.x + r, p.y + r}
}

// radius returns the ring's radius for places: figR, or more, to keep its places
// figSpacing apart.
func radius(places int) float64 {
	return max(figR, float64(float64(places)*figSpacing)/float64(2*math.Pi))
}

// place returns where entry n sits on the ring, of places for the highest number:
// the highest at the top, and the rest clockwise in order from one place past it.
func place(n, places int) (p pt, angle float64) {
	r := radius(places)
	angle = float64(2*math.Pi*float64(n)/float64(places)) - math.Pi/2
	return pt{figCX + float64(r*math.Cos(angle)), figCY + float64(r*math.Sin(angle))}, angle
}

// The band near the top or bottom of the ring where a title alone may be centered.
const nearVertical = 0.3

// centered reports whether entry n's title is centered over or under its circle, and
// if so whether it must move a line out: it is at the very top or bottom, and another
// title shares its band.
func centered(n, places int, entries []site.Entry) (center, out bool) {
	_, angle := place(n, places)
	if math.Abs(math.Cos(angle)) > 1e-9 {
		return false, false
	}
	top := math.Sin(angle) < 0
	for _, e := range entries {
		_, a := place(e.Number, places)
		if e.Number != n && math.Abs(math.Cos(a)) < nearVertical && (math.Sin(a) < 0) == top {
			return true, true
		}
	}
	return true, false
}

// toward returns the point d along the line from a to b.
func toward(a, b pt, d float64) pt {
	dx, dy := b.x-a.x, b.y-a.y
	l := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	return pt{a.x + float64(dx*d/l), a.y + float64(dy*d/l)}
}

// set writes t's path, and a newline, to b, and returns the box that holds its ink.
func set(b *strings.Builder, t letters.Text) (box, error) {
	p, err := t.Path()
	if err != nil {
		return box{}, err
	}
	x0, y0, x1, y1, err := t.Bounds()
	if err != nil {
		return box{}, err
	}
	b.WriteString(p)
	b.WriteString("\n")
	return box{x0, y0, x1, y1}, nil
}

// label is an entry's title as the figure sets it.
type label struct {
	title string
	box   box
}

// circle is an entry's circle, where the figure draws it.
type circle struct {
	entry site.Entry
	at    pt
}

// crowded reports a label set over another label or over a circle.
func crowded(labels []label, circles []circle) error {
	for i, l := range labels {
		for _, o := range labels[:i] {
			if l.box.overlaps(o.box) {
				return fmt.Errorf("the figure sets %q over %q; the ring is too crowded for its labels", l.title, o.title)
			}
		}
		for _, c := range circles {
			if l.box.near(c.at, figNode) {
				return fmt.Errorf("the figure sets %q over the circle of %s (%d)", l.title, c.entry.Title, c.entry.Number)
			}
		}
	}
	return nil
}

// figureSVG returns the figure in one theme's colors.
func figureSVG(s *site.Site, c map[string]string) (string, error) {
	places := s.Entries[len(s.Entries)-1].Number
	center := pt{figCX, figCY}
	var body strings.Builder
	drawn := empty

	// The lines first, so the circles sit over their ends. Each bows toward the ring's
	// center in proportion to its length: two neighbors are joined almost straight, and
	// a long line curves gently. The lines stay inside the ring, so the circles' boxes
	// hold them.
	for _, e := range edges(s) {
		a, _ := place(e[0], places)
		z, _ := place(e[1], places)
		mid := pt{float64((a.x + z.x) / 2), float64((a.y + z.y) / 2)}
		dx, dy := z.x-a.x, z.y-a.y
		bow := float64(0.4 * math.Sqrt(float64(dx*dx)+float64(dy*dy)) / float64(2*radius(places)))
		ctrl := pt{mid.x + float64((center.x-mid.x)*bow), mid.y + float64((center.y-mid.y)*bow)}
		p0, p2 := toward(a, ctrl, figNode), toward(z, ctrl, figNode)
		fmt.Fprintf(&body, `<path d="M%.2f %.2f Q%.2f %.2f %.2f %.2f" fill="none" stroke="%s" stroke-width="1.5"/>`+"\n",
			p0.x, p0.y, ctrl.x, ctrl.y, p2.x, p2.y, c["ink2"])
	}

	// Each entry: its circle, drawn by kind, its number, and its title outside the ring.
	var labels []label
	var circles []circle
	for _, e := range s.Entries {
		p, angle := place(e.Number, places)
		switch e.Kind {
		case "lab":
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="%g" fill="none" stroke="%s" stroke-width="1.6" stroke-dasharray="4.5 3.5"/>`+"\n",
				p.x, p.y, figNode, c["ink"])
		case "note":
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="%g" fill="none" stroke="%s" stroke-width="1.6"/>`+"\n", p.x, p.y, figNode, c["ink"])
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="%g" fill="none" stroke="%s" stroke-width="1"/>`+"\n", p.x, p.y, figNode-4, c["ink"])
		default:
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="%g" fill="none" stroke="%s" stroke-width="1.6"/>`+"\n", p.x, p.y, figNode, c["ink"])
		}
		drawn = drawn.union(around(p, figNode))

		num := fmt.Sprint(e.Number)
		nw, err := letters.Mono.Width(num, numSize, 0)
		if err != nil {
			return "", err
		}
		if _, err := set(&body, letters.Text{Face: letters.Mono, S: num, Size: numSize,
			X: p.x - float64(nw/2), Y: p.y + float64(numSize*0.36), Fill: c["accent"]}); err != nil {
			return "", err
		}

		lw, err := letters.Mono.Width(e.Title, labelSize, 0)
		if err != nil {
			return "", err
		}
		at := toward(center, p, radius(places)+figNode+figLabel)
		x, y := at.x, at.y+float64(labelSize*0.36)
		switch mid, out := centered(e.Number, places, s.Entries); {
		case mid:
			x -= float64(lw / 2)
			shift := 0.0
			if out {
				shift = float64(labelSize * 1.2)
			}
			if math.Sin(angle) < 0 {
				y = at.y - shift
			} else {
				y = at.y + float64(labelSize*0.72) + shift
			}
		case math.Cos(angle) < 0:
			x -= lw
		}
		fill := c["ink"]
		if e.Kind == "lab" {
			fill = c["ink2"]
		}
		lb, err := set(&body, letters.Text{Face: letters.Mono, S: e.Title, Size: labelSize, X: x, Y: y, Fill: fill})
		if err != nil {
			return "", err
		}
		labels = append(labels, label{e.Title, lb})
		circles = append(circles, circle{e, p})
		drawn = drawn.union(lb)
	}
	if err := crowded(labels, circles); err != nil {
		return "", err
	}

	// The key, centered under the ring.
	keys := []struct{ kind, says string }{{"project", "project"}, {"note", "note"}, {"lab", "lab, in development"}}
	const mark, gapAfter = 26.0, 34.0
	total := 0.0
	widths := make([]float64, len(keys))
	for i, k := range keys {
		w, err := letters.Mono.Width(k.says, keySize, 0)
		if err != nil {
			return "", err
		}
		widths[i] = w
		total += mark + w
	}
	total += float64(gapAfter * float64(len(keys)-1))
	keyY := drawn.y1 + figKeyGap
	x := figCX - float64(total/2)
	for i, k := range keys {
		mp := pt{x + 10, keyY - 6}
		dash := ""
		if k.kind == "lab" {
			dash = ` stroke-dasharray="3 2.5"`
		}
		fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="9" fill="none" stroke="%s" stroke-width="1.3"%s/>`+"\n", mp.x, mp.y, c["ink2"], dash)
		if k.kind == "note" {
			fmt.Fprintf(&body, `<circle cx="%.2f" cy="%.2f" r="6" fill="none" stroke="%s" stroke-width="0.9"/>`+"\n", mp.x, mp.y, c["ink2"])
		}
		drawn = drawn.union(around(mp, 9))
		kb, err := set(&body, letters.Text{Face: letters.Mono, S: k.says, Size: keySize, X: x + mark, Y: keyY, Fill: c["ink2"]})
		if err != nil {
			return "", err
		}
		drawn = drawn.union(kb)
		x += mark + widths[i] + gapAfter
	}

	// The frame: what was drawn and a margin, as wide each side of the ring's center as
	// its wider side needs.
	half := max(figCX-drawn.x0, drawn.x1-figCX) + figMargin
	top, bottom := drawn.y0-figMargin, drawn.y1+figMargin
	w, h := float64(2*half), bottom-top
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="%.2f %.2f %.2f %.2f">`+"\n",
		w, h, figCX-half, top, w, h)
	fmt.Fprintf(&b, "<title>%s</title>\n", escape(figureAlt(s)))
	b.WriteString(body.String())
	b.WriteString("</svg>\n")
	return b.String(), nil
}

// escape escapes text for markup, an SVG's or HTML's.
func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// figureAlt describes the figure in words, for screen readers and the image's title.
func figureAlt(s *site.Site) string {
	var parts []string
	for _, e := range s.Entries {
		var others []string
		for _, p := range edges(s) {
			switch e.Number {
			case p[0]:
				others = append(others, fmt.Sprint(p[1]))
			case p[1]:
				others = append(others, fmt.Sprint(p[0]))
			}
		}
		if len(others) == 0 {
			others = []string{"none"}
		}
		parts = append(parts, fmt.Sprintf("%s (%d) to %s", e.Title, e.Number, strings.Join(others, ", ")))
	}
	return "The entries on mattburton.dev, by number, on a ring, with a line between two entries " +
		"where either refers to the other: " + strings.Join(parts, "; ") + "."
}
