package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// How the overview is drawn: archdoc's look — kind is hue, a tinted fill and a cap — with each box's
// logos beside its name, its technology under it and the host and port it is reached on last, in
// monospace; zones dashed, the closed one tinted; arrows at right angles, a chip on each saying the
// protocol and the port.

const (
	ovSans = "Public Sans, Helvetica, Arial, sans-serif"
	ovMono = "JetBrains Mono, Menlo, Consolas, monospace"
	ovInk  = "#15201E"
	ovMute = "#46514F"
	ovFade = "#7E8886"
	ovLine = "#6B7775"
)

var ovStyles = map[string]struct{ fill, stroke, ink string }{
	"container": {"#EDF2F6", "#3F5B72", "#2C4658"},
	"proxy":     {"#EDF2F6", "#3F5B72", "#2C4658"},
	"store":     {"#D7ECE8", "#1E6B66", "#0E4643"},
	"external":  {"#EFEEF7", "#5D5580", "#4A4468"},
	"person":    {"#F1F4EE", "#4A6B3F", "#33502A"},
}

// The app's kind icons (web/app/src/ui/kinds.ts), on a 16-unit grid, and three for zones.
var ovGlyphs = map[string]string{
	"person":    "M8 7a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z M3 14c0-3 2.2-5 5-5s5 2 5 5",
	"container": "M2 3h12v10H2z M2 6h12",
	"proxy":     "M2 3h12v10H2z M2 6h12 M5 9.5h6 M9 8l2 1.5-2 1.5",
	"store":     "M3 4c0-1.1 2.2-2 5-2s5 .9 5 2v8c0 1.1-2.2 2-5 2s-5-.9-5-2z M3 4c0 1.1 2.2 2 5 2s5-.9 5-2",
	"external":  "M8 2a6 6 0 1 0 0 12A6 6 0 0 0 8 2z M2 8h12 M8 2c2 2 2 10 0 12 M8 2c-2 2-2 10 0 12",
	"lock":      "M4 7.5h8v6H4z M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2",
	"machine":   "M3 3.5h10v7H3z M1.5 12.5h13",
	"browser":   "M2 3h12v10H2z M2 6h12 M4 4.5h1 M6 4.5h1",
	"phone":     "M5 1.5h6v13H5z M7.5 12.5h1",
}

// OverviewSVG draws a laid-out overview as a file a person keeps: its title and plain name, its key,
// then the drawing (rule 23).
func OverviewSVG(m core.Model, d OverviewDrawing) string {
	const head = 64.0
	width := math.Max(d.Width, 760)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s">`+"\n",
		num(width), num(d.Height+head), num(width), num(d.Height+head))
	b.WriteString(`<defs><marker id="ov-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse"><path d="M0,1 L9,5 L0,9 z" fill="` + ovLine + `"/></marker></defs>` + "\n")
	fmt.Fprintf(&b, `<rect width="%s" height="%s" fill="#FFFFFF"/>`+"\n", num(width), num(d.Height+head))
	ovText(&b, 32, 28, "Overview of "+m.Name, 15, 600, ovInk, ovSans, "start")
	ovText(&b, width-32, 28, "Where it runs, and how its parts talk", 11, 400, ovMute, ovSans, "end")
	ovKey(&b, d, 32, 50)

	fmt.Fprintf(&b, `<g transform="translate(0 %s)">`+"\n", num(head))
	for _, z := range d.Zones {
		ovZone(&b, z)
	}
	for _, a := range d.Arrows {
		ovArrowLine(&b, a)
	}
	for _, box := range d.Boxes {
		ovBox(&b, box)
	}
	for _, a := range d.Arrows {
		if a.Chip != "" && len(a.Points) > 1 {
			ovChip(&b, a.ChipAt.X, a.ChipAt.Y, a.Chip)
		}
	}
	if d.More > 0 {
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-family="%s" font-size="11.5" font-style="italic" fill="%s">%s</text>`+"\n",
			num(d.MoreAt.X), num(d.MoreAt.Y+12), ovSans, ovMute, esc(MoreOutside(d.More)))
	}
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

func ovText(b *strings.Builder, x, y float64, s string, size float64, weight int, fill, family, anchor string) {
	fmt.Fprintf(b, `<text x="%s" y="%s" font-family="%s" font-size="%s" font-weight="%d" fill="%s" text-anchor="%s">%s</text>`+"\n",
		num(x), num(y), family, num(size), weight, fill, anchor, esc(s))
}

func ovGlyph(b *strings.Builder, name string, x, y, size float64, color string) {
	k := size / 16
	fmt.Fprintf(b, `<path d="%s" transform="translate(%s %s) scale(%s)" fill="none" stroke="%s" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"/>`+"\n",
		ovGlyphs[name], num(x), num(y), num(k), color, num(1.4/k))
}

func ovMark(b *strings.Builder, slug string, x, y, size float64) {
	mk := marks[slug]
	fmt.Fprintf(b, `<path d="%s" transform="translate(%s %s) scale(%s)" fill="%s"><title>%s</title></path>`+"\n",
		mk.path, num(x), num(y), num(size/24), mk.hex, esc(mk.title))
}

func ovZone(b *strings.Builder, z OverviewZone) {
	fill, stroke := "#F7F9F8", "#B9C2BF"
	if z.Kind == "closed" {
		fill, stroke = "#EEF2F1", "#9AA6A3"
	}
	r := z.Rect
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="%s" rx="8" fill="%s" stroke="%s" stroke-width="1.2" stroke-dasharray="6 4"/>`+"\n",
		num(r.X), num(r.Y), num(r.W), num(r.H), fill, stroke)
	x := r.X + 14
	switch z.Kind {
	case "compose":
		ovMark(b, "docker", x, r.Y+10, 19)
		x += 26
	case "closed":
		ovGlyph(b, "lock", x, r.Y+12, 16, ovMute)
		x += 22
	case "machine", "browser", "phone":
		ovGlyph(b, z.Kind, x, r.Y+12, 16, ovMute)
		x += 22
	}
	ovText(b, x, r.Y+25, z.Label, 13, 600, ovMute, ovSans, "start")
	if z.Note != "" {
		if z.Kind == "closed" {
			ovText(b, x+float64(len(z.Label))*7.4+14, r.Y+25, z.Note, 11, 400, ovFade, ovMono, "start")
		} else {
			ovText(b, r.X+r.W-14, r.Y+25, z.Note, 11, 400, ovFade, ovMono, "end")
		}
	}
}

func ovBox(b *strings.Builder, box OverviewBox) {
	st := ovStyles[box.Style]
	r := box.Rect
	if box.Style == "person" {
		fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s" stroke="%s" stroke-width="1.2"/>`+"\n",
			num(r.X), num(r.Y), num(r.W), num(r.H), num(r.H/2), st.fill, st.stroke)
		ovGlyph(b, "person", r.X+18, r.Y+(r.H-18)/2, 18, st.stroke)
		ovText(b, r.X+46, r.Y+r.H/2+5, clip(box.Name, 18), 14, 600, st.ink, ovSans, "start")
		return
	}
	dash := ""
	if box.Style == "external" {
		dash = ` stroke-dasharray="5 3"`
	}
	fmt.Fprintf(b, `<g id="%s">`+"\n", esc(box.ID))
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="%s" rx="4" fill="%s" stroke="%s" stroke-width="1.2"%s/>`+"\n",
		num(r.X), num(r.Y), num(r.W), num(r.H), st.fill, st.stroke, dash)
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="3" fill="%s"/>`+"\n", num(r.X), num(r.Y), num(r.W), st.stroke)
	x := r.X + 14
	if len(box.Marks) == 0 {
		glyph := box.Style
		ovGlyph(b, glyph, x, r.Y+13, 17, st.stroke)
		x += 24
	}
	for _, slug := range box.Marks {
		ovMark(b, slug, x, r.Y+12, ovMarkSize)
		x += ovMarkSize + 6
	}
	right := r.X + r.W - 12
	if box.Tag != "" {
		// A person's tag, top right, in the box's own colour.
		tw := float64(len(box.Tag))*6.2 + 14
		fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="18" rx="9" fill="#FFFFFF" stroke="%s" stroke-width="1"/>`+"\n",
			num(r.X+r.W-tw-10), num(r.Y+13), num(tw), st.stroke)
		ovText(b, r.X+r.W-tw/2-10, r.Y+26, box.Tag, 10.5, 500, st.ink, ovSans, "middle")
		right = r.X + r.W - tw - 16
	}
	room := int((right - x) / 7.8)
	ovText(b, x+1, r.Y+28, clip(box.Name, max(room, 6)), 14, 600, st.ink, ovSans, "start")
	if box.Tech != "" {
		ovText(b, r.X+14, r.Y+49, clip(box.Tech, int((r.W-26)/6.3)), 12, 400, ovMute, ovSans, "start")
	}
	if box.Host != "" {
		ovText(b, r.X+14, r.Y+66, clip(box.Host, int((r.W-26)/6.6)), 11, 400, "#5A6664", ovMono, "start")
	}
	b.WriteString("</g>\n")
}

// ovArrowLine draws a route with its corners rounded.
func ovArrowLine(b *strings.Builder, a OverviewArrow) {
	if len(a.Points) < 2 {
		return
	}
	var d strings.Builder
	fmt.Fprintf(&d, "M%s,%s", num(a.Points[0].X), num(a.Points[0].Y))
	for i := 1; i < len(a.Points); i++ {
		p := a.Points[i]
		if i < len(a.Points)-1 {
			prev, next := a.Points[i-1], a.Points[i+1]
			rad := math.Min(6, math.Min(dist(prev, p), dist(p, next))/2)
			in := toward(p, prev, rad)
			out := toward(p, next, rad)
			fmt.Fprintf(&d, " L%s,%s Q%s,%s %s,%s", num(in.X), num(in.Y), num(p.X), num(p.Y), num(out.X), num(out.Y))
			continue
		}
		fmt.Fprintf(&d, " L%s,%s", num(p.X), num(p.Y))
	}
	fmt.Fprintf(b, `<path d="%s" fill="none" stroke="%s" stroke-width="1.4" marker-end="url(#ov-arrow)"/>`+"\n", d.String(), ovLine)
}

func dist(a, b core.Point) float64 { return math.Abs(a.X-b.X) + math.Abs(a.Y-b.Y) }

func toward(from, to core.Point, by float64) core.Point {
	l := dist(from, to)
	if l == 0 {
		return from
	}
	return core.Point{X: from.X + (to.X-from.X)/l*by, Y: from.Y + (to.Y-from.Y)/l*by}
}

func ovChip(b *strings.Builder, x, y float64, s string) {
	w := float64(len(s))*6.7 + 16
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="20" rx="10" fill="#FFFFFF" stroke="#C8CFCD" stroke-width="1"/>`+"\n",
		num(x-w/2), num(y-10), num(w))
	ovText(b, x, y+4, s, 11, 500, ovInk, ovMono, "middle")
}

// ovKey is the key: exactly the box styles the drawing uses, the arrow, and the chip.
func ovKey(b *strings.Builder, d OverviewDrawing, x, y float64) {
	used := map[string]bool{}
	for _, box := range d.Boxes {
		used[box.Style] = true
	}
	labels := []struct{ style, label string }{
		{"person", "person"}, {"container", "app or service"}, {"store", "data"}, {"proxy", "proxy"}, {"external", "outside"},
	}
	for _, l := range labels {
		if !used[l.style] {
			continue
		}
		st := ovStyles[l.style]
		dash := ""
		if l.style == "external" {
			dash = ` stroke-dasharray="3 2"`
		}
		fmt.Fprintf(b, `<rect x="%s" y="%s" width="20" height="13" rx="2" fill="%s" stroke="%s"%s/>`+"\n", num(x), num(y-7), st.fill, st.stroke, dash)
		ovText(b, x+26, y+4, l.label, 11, 400, ovMute, ovSans, "start")
		x += 26 + float64(len(l.label))*6.2 + 18
	}
	if len(d.Arrows) > 0 {
		chip := ""
		for _, a := range d.Arrows {
			if a.Chip != "" {
				chip = a.Chip // the key shows a chip the drawing has
				break
			}
		}
		fmt.Fprintf(b, `<path d="M%s,%s h24" stroke="%s" stroke-width="1.4" marker-end="url(#ov-arrow)"/>`+"\n", num(x), num(y), ovLine)
		if chip == "" {
			ovText(b, x+32, y+4, "calls or uses", 11, 400, ovMute, ovSans, "start")
			return
		}
		ovText(b, x+32, y+4, "calls or uses, over a protocol and port:", 11, 400, ovMute, ovSans, "start")
		words := "calls or uses, over a protocol and port:"
		ovChip(b, x+32+float64(len(words))*5.5+12+(float64(len(chip))*6.7+16)/2, y, chip)
	}
}

// Mark is a logo as the app draws it: its title, its colour and its path on a 24-unit square.
type Mark struct {
	Title string `json:"title"`
	Hex   string `json:"hex"`
	Path  string `json:"path"`
}

// MarksOf are the logos a drawing's boxes carry, by slug: what the app needs to draw it, and no more.
func MarksOf(d OverviewDrawing) map[string]Mark {
	out := map[string]Mark{}
	add := func(slug string) {
		if m, ok := marks[slug]; ok {
			out[slug] = Mark{m.title, m.hex, m.path}
		}
	}
	for _, b := range d.Boxes {
		for _, slug := range b.Marks {
			add(slug)
		}
	}
	for _, z := range d.Zones {
		if z.Kind == "compose" {
			add("docker")
		}
	}
	return out
}

// MoreOutside says how many outside services the overview leaves out, and where every one is.
func MoreOutside(n int) string {
	if n == 1 {
		return "and 1 more outside service — Architecture draws every one"
	}
	return fmt.Sprintf("and %d more outside services — Architecture draws every one", n)
}
