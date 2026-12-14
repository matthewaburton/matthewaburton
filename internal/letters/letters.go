// Package letters sets text as SVG outlines in Red Hat Mono, the face mattburton.dev
// letters its figures in. Text drawn as outlines looks the same wherever an image is
// shown, whatever fonts the viewer has; GitHub shows an image with no fonts but its
// own.
//
// The face is cut from the site's pinned upstream file by scripts/fonts.sh, and is
// under the SIL Open Font License 1.1, in fonts/OFL-RedHatMono.txt.
//
// Arithmetic here rounds every product before it meets a sum, so that the outlines are
// the same bytes on every CPU, as Pinax's draw package explains.
package letters

import (
	"embed"
	"errors"
	"fmt"
	"math"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts/*.ttf
var files embed.FS

// Face is one face, ready to set text. It is not safe for concurrent use.
type Face struct {
	name string
	font *sfnt.Font
	buf  sfnt.Buffer
}

// Mono is Red Hat Mono, at the regular weight.
var Mono = mustLoad("RedHatMono-Regular.ttf")

func mustLoad(name string) *Face {
	data, err := files.ReadFile("fonts/" + name)
	if err != nil {
		panic(err)
	}
	f, err := sfnt.Parse(data)
	if err != nil {
		panic(fmt.Sprintf("letters: %s: %v", name, err))
	}
	return &Face{name: name, font: f}
}

// glyphs returns the glyph of each rune of s, failing on one the face lacks.
func (f *Face) glyphs(s string) ([]sfnt.GlyphIndex, error) {
	var gs []sfnt.GlyphIndex
	for _, r := range s {
		g, err := f.font.GlyphIndex(&f.buf, r)
		if err != nil {
			return nil, err
		}
		if g == 0 {
			return nil, fmt.Errorf("letters: %s has no %q", f.name, r)
		}
		gs = append(gs, g)
	}
	return gs, nil
}

// ppem returns size as pixels per em in 26.6 fixed point.
func ppem(size float64) fixed.Int26_6 {
	return fixed.Int26_6(math.Round(float64(size * 64)))
}

// advances returns how far each glyph of s moves the pen at size, its kerning with the
// glyph before it included, and tracking added after each.
func (f *Face) advances(gs []sfnt.GlyphIndex, size, tracking float64) ([]float64, error) {
	em := ppem(size)
	out := make([]float64, len(gs))
	for i, g := range gs {
		adv, err := f.font.GlyphAdvance(&f.buf, g, em, font.HintingNone)
		if err != nil {
			return nil, err
		}
		out[i] = float64(float64(adv)/64) + tracking
		if i > 0 {
			k, err := f.font.Kern(&f.buf, gs[i-1], g, em, font.HintingNone)
			if err != nil && !errors.Is(err, sfnt.ErrNotFound) {
				return nil, err
			}
			out[i-1] += float64(float64(k) / 64)
		}
	}
	return out, nil
}

// Width returns how far s set at size moves the pen, kerned, with tracking after each
// glyph but the last.
func (f *Face) Width(s string, size, tracking float64) (float64, error) {
	gs, err := f.glyphs(s)
	if err != nil {
		return 0, err
	}
	advs, err := f.advances(gs, size, tracking)
	if err != nil {
		return 0, err
	}
	var w float64
	for _, a := range advs {
		w += a
	}
	if len(advs) > 0 {
		w -= tracking
	}
	return w, nil
}

// Text is a piece of lettering: what it says, its face and size, the tracking added
// after each glyph, where its baseline starts, and its color.
type Text struct {
	Face     *Face
	S        string
	Size     float64
	Tracking float64
	X, Y     float64
	Fill     string
}

// points is how many of a segment's points each kind of segment uses.
var points = map[sfnt.SegmentOp]int{
	sfnt.SegmentOpMoveTo: 1, sfnt.SegmentOpLineTo: 1, sfnt.SegmentOpQuadTo: 2, sfnt.SegmentOpCubeTo: 3,
}

// Bounds returns the box that holds t's ink, from its left and top to its right and
// bottom, as the hull of every glyph's outline points. A curve stays inside the hull of
// its control points, so the box holds the curve. Text with no ink has an empty box at
// its start.
func (t Text) Bounds() (x0, y0, x1, y1 float64, err error) {
	gs, err := t.Face.glyphs(t.S)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	advs, err := t.Face.advances(gs, t.Size, t.Tracking)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	em := ppem(t.Size)
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	x := t.X
	for i, g := range gs {
		segs, err := t.Face.font.LoadGlyph(&t.Face.buf, g, em, nil)
		if err != nil {
			return 0, 0, 0, 0, err
		}
		for _, seg := range segs {
			for _, a := range seg.Args[:points[seg.Op]] {
				px, py := x+float64(float64(a.X)/64), t.Y+float64(float64(a.Y)/64)
				x0, y0, x1, y1 = min(x0, px), min(y0, py), max(x1, px), max(y1, py)
			}
		}
		x += advs[i]
	}
	if x0 > x1 {
		return t.X, t.Y, t.X, t.Y, nil
	}
	return x0, y0, x1, y1, nil
}

// Path returns t as one SVG path element.
func (t Text) Path() (string, error) {
	gs, err := t.Face.glyphs(t.S)
	if err != nil {
		return "", err
	}
	advs, err := t.Face.advances(gs, t.Size, t.Tracking)
	if err != nil {
		return "", err
	}
	em := ppem(t.Size)
	var b strings.Builder
	x := t.X
	for i, g := range gs {
		segs, err := t.Face.font.LoadGlyph(&t.Face.buf, g, em, nil)
		if err != nil {
			return "", err
		}
		for j, seg := range segs {
			var op byte
			var args []fixed.Point26_6
			switch seg.Op {
			case sfnt.SegmentOpMoveTo:
				if j > 0 {
					b.WriteByte('Z')
				}
				op, args = 'M', seg.Args[:1]
			case sfnt.SegmentOpLineTo:
				op, args = 'L', seg.Args[:1]
			case sfnt.SegmentOpQuadTo:
				op, args = 'Q', seg.Args[:2]
			case sfnt.SegmentOpCubeTo:
				op, args = 'C', seg.Args[:3]
			}
			b.WriteByte(op)
			for k, a := range args {
				if k > 0 {
					b.WriteByte(' ')
				}
				// The segments' y already runs down, as SVG's does.
				fmt.Fprintf(&b, "%.2f %.2f", x+float64(float64(a.X)/64), t.Y+float64(float64(a.Y)/64))
			}
		}
		if len(segs) > 0 {
			b.WriteByte('Z')
		}
		x += advs[i]
	}
	if b.Len() == 0 {
		return "", nil
	}
	return fmt.Sprintf(`<path fill="%s" d="%s"/>`, t.Fill, b.String()), nil
}
