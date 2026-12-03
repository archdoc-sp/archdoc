package render

import (
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// SVG draws a view from its stored layout (VIE-10). archdoc draws the picture itself rather than
// taking Graphviz's own SVG, for two reasons: the C4 conventions — a box's name, type, technology
// and responsibility, external systems dashed — are archdoc's to apply, and a future web canvas
// must be able to draw the identical picture from the same stored coordinates.
//
// PRV-05 on the diagram itself: text a model wrote is set in italics, the same rule the evidence
// tables follow. A reader can tell interpretation from reading without leaving the picture.
func SVG(view core.Model, l core.Layout) string {
	return drawing(view, l, Classic)
}

// drawing is SVG in a look: the same layout and rules, in the look's colours.
func drawing(view core.Model, l core.Layout, look Look) string {
	const margin = 16.0
	pal := paletteOf(look)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s %s %s %s" width="%s" height="%s" font-family="Helvetica, Arial, sans-serif">`+"\n",
		num(-margin), num(-margin), num(l.Width+2*margin), num(l.Height+2*margin),
		num(l.Width+2*margin), num(l.Height+2*margin))

	b.WriteString(`<defs><marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerUnits="userSpaceOnUse" markerWidth="9.6" markerHeight="9.6" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="#707070"/></marker>` + erdMarkers + `</defs>` + "\n")
	// The tables: each line's kind at both ends, in crow's-foot notation, in place of an arrowhead.
	ends := map[[2]string]Relation{}
	tables := isTables(view)
	if tables {
		for _, r := range RelationsOf(view) {
			ends[[2]string{r.From, r.To}] = r
		}
	}
	fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" fill="#ffffff"/>`+"\n",
		num(-margin), num(-margin), num(l.Width+2*margin), num(l.Height+2*margin))

	// Boundaries first, outermost first, so everything else sits on top of them.
	for _, g := range l.Groups {
		dash, stroke := "6 4", "#8a8a8a"
		if g.System {
			dash, stroke = "8 4", "#4a4a4a"
		}
		label := g.Label
		if label == "" {
			label = g.Name // a layout stored before labels were recorded
		}
		if g.Stage {
			// A data-flow stage is a column, not a boundary: shaded, with its name over it.
			fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="6" fill="#f4f6f8"/>`+"\n",
				num(g.Rect.X), num(g.Rect.Y), num(g.Rect.W), num(g.Rect.H))
			fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="11" font-weight="bold" fill="#5a6470" text-anchor="middle" dominant-baseline="middle" letter-spacing="0.5">%s</text>`+"\n",
				num(g.Rect.X+g.Rect.W/2), num(g.Rect.Y+12), esc(strings.ToUpper(label)))
			continue
		}
		fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="6" fill="none" stroke="%s" stroke-dasharray="%s"/>`+"\n",
			num(g.Rect.X), num(g.Rect.Y), num(g.Rect.W), num(g.Rect.H), stroke, dash)

		// Where the engine reserved room for the label: centred along the top edge, clear of
		// every nested boundary's own label.
		at := g.LabelAt
		if at == (core.Point{}) {
			at = core.Point{X: g.Rect.X + g.Rect.W/2, Y: g.Rect.Y + 12}
		}
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="11" fill="%s" text-anchor="middle" dominant-baseline="middle">%s</text>`+"\n",
			num(at.X), num(at.Y), stroke, esc(label))
	}

	// Arrows next, so boxes sit over the ends of their curves.
	for _, p := range l.Paths {
		if len(p.Curve) < 4 {
			continue
		}
		var d strings.Builder
		fmt.Fprintf(&d, "M%s,%s", num(p.Curve[0].X), num(p.Curve[0].Y))
		for i := 1; i+2 < len(p.Curve); i += 3 {
			fmt.Fprintf(&d, " C%s,%s %s,%s %s,%s",
				num(p.Curve[i].X), num(p.Curve[i].Y), num(p.Curve[i+1].X), num(p.Curve[i+1].Y),
				num(p.Curve[i+2].X), num(p.Curve[i+2].Y))
		}
		if p.Tip != nil {
			fmt.Fprintf(&d, " L%s,%s", num(p.Tip.X), num(p.Tip.Y))
		}
		e, ok := edgeOf(view, p.From, p.To)
		markers := ` marker-end="url(#arrow)"`
		if tables {
			// The route runs from the table pointed at to the one holding the key.
			markers = ""
			if r := ends[[2]string{p.From, p.To}]; r.ToEnd != "" {
				markers = fmt.Sprintf(` marker-start="url(#erd-%s)" marker-end="url(#erd-%s)"`, r.ToEnd, r.FromEnd)
			}
		}
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#707070" stroke-width="%s"%s/>`+"\n", d.String(), num(strokeWidth(e)), markers)

		if p.LabelAt == nil || !ok {
			continue
		}
		lines := wrap(edgeText(e), labelChars, 3)
		style := ""
		if e.LabelProv.Origin.Interpretation() {
			style = ` font-style="italic"`
		}
		top := p.LabelAt.Y - float64(len(lines)-1)*(labelSize+2)/2
		// The label on its own ground, over the line it names.
		w := 0.0
		for _, line := range lines {
			w = math.Max(w, float64(len([]rune(line)))*labelSize*0.56)
		}
		h := float64(len(lines))*(labelSize+2) + 4
		fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="2" fill="#ffffff" fill-opacity="0.92"/>`+"\n",
			num(p.LabelAt.X-w/2-4), num(p.LabelAt.Y-h/2), num(w+8), num(h))
		for i, line := range lines {
			fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="%g" fill="#505050" text-anchor="middle" dominant-baseline="middle"%s>%s</text>`+"\n",
				num(p.LabelAt.X), num(top+float64(i)*(labelSize+2)), labelSize, style, esc(line))
		}
	}

	for _, bx := range l.Boxes {
		n, ok := view.Node(bx.ID)
		if !ok {
			continue
		}
		b.WriteString(box(n, bx.Rect, pal))
	}

	b.WriteString("</svg>\n")
	return b.String()
}

// tableBox draws a table: its name in a header band, then a row per column — a badge for its key (PK
// filled, FK outlined, UQ for unique), its name (bold for the primary key, a ? where it may be empty),
// and its type, with the table a foreign key points at.
func tableBox(n core.Node, r core.Rect) string {
	const teal, tealInk, ink, muted = "#1e6b66", "#0e4643", "#15201e", "#6d7a77"
	var b strings.Builder
	fmt.Fprintf(&b, `<g id="%s">`+"\n", esc(n.ID))
	fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="3" fill="#ffffff" stroke="%s" stroke-width="1.2"/>`+"\n",
		num(r.X), num(r.Y), num(r.W), num(r.H), teal)
	head := boxPad + nameLine + 2
	fmt.Fprintf(&b, `<path d="M%s,%s h%s v%s h%s z" fill="#d7ece8"/>`+"\n", num(r.X+0.6), num(r.Y+0.6), num(r.W-1.2), num(head), num(-(r.W - 1.2)))
	fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="3" fill="%s"/>`+"\n", num(r.X), num(r.Y), num(r.W), teal)
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12.5" font-weight="bold" fill="%s">%s</text>`+"\n",
		num(r.X+boxPad), num(r.Y+boxPad+nameLine-4), tealInk, esc(n.Name))
	y := r.Y + head + 4
	for i, c := range n.Columns {
		if i == tableRows && len(n.Columns) > tableRows+1 {
			fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="10" fill="%s">… %d more</text>`+"\n",
				num(r.X+boxPad), num(y+tableLine-4), muted, len(n.Columns)-tableRows)
			break
		}
		mid := y + tableLine/2
		x := r.X + boxPad
		badge := func(text string, filled bool, colour string) {
			w := 17.0
			if filled {
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="11" rx="2" fill="%s"/>`, num(x), num(mid-5.5), num(w), colour)
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="7" font-weight="bold" fill="#ffffff" text-anchor="middle" dominant-baseline="middle">%s</text>`+"\n", num(x+w/2), num(mid+0.5), text)
			} else {
				fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="11" rx="2" fill="#ffffff" stroke="%s" stroke-width="0.9"/>`, num(x+0.45), num(mid-5.05), num(w-0.9), colour)
				fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="7" font-weight="bold" fill="%s" text-anchor="middle" dominant-baseline="middle">%s</text>`+"\n", num(x+w/2), num(mid+0.5), colour, text)
			}
			x += w + 3
		}
		if c.Primary {
			badge("PK", true, teal)
		}
		if c.References != "" {
			badge("FK", false, teal)
		}
		if c.Unique && !c.Primary {
			badge("UQ", false, muted)
		}
		nameX := math.Max(x, r.X+boxPad+40)
		weight, colour := "", ink
		if c.Primary {
			weight = ` font-weight="bold"`
		}
		if c.References != "" && !c.Primary {
			colour = tealInk
		}
		name := c.Name
		if c.Nullable {
			name += "?"
		}
		right := clip(c.Type, 14)
		if c.References != "" {
			to := c.References[strings.LastIndexAny(c.References, ":/")+1:]
			right = strings.TrimSpace(right + " → " + to)
		}
		// The name and the type share the row, a gap between them: the type gives way first, then the name.
		room := int((r.X + r.W - boxPad - nameX - 10) / 6.0)
		if n, t := len([]rune(name)), len([]rune(right)); n+t > room {
			right = clip(right, max(8, room-n))
			name = clip(name, room-len([]rune(right)))
		}
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="10" fill="%s"%s font-family="Menlo, monospace" dominant-baseline="middle">%s</text>`+"\n",
			num(nameX), num(mid), colour, weight, esc(name))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="9.5" fill="%s" text-anchor="end" font-family="Menlo, monospace" dominant-baseline="middle">%s</text>`+"\n",
			num(r.X+r.W-boxPad), num(mid), muted, esc(right))
		y += tableLine
	}
	b.WriteString("</g>\n")
	return b.String()
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n && n > 0 {
		return string(r[:n-1]) + "…"
	}
	return s
}

// box draws one element in C4 style, in a look's colours.
func box(n core.Node, r core.Rect, pal palette) string {
	if n.Kind == core.Table {
		return tableBox(n, r)
	}
	st := pal.of(n)
	fill, stroke, text, dash := st.fill, st.stroke, st.text, ""
	if st.dashed {
		dash = ` stroke-dasharray="5 3"`
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<g id="%s">`+"\n", esc(n.ID))
	fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s" stroke="%s" stroke-width="1.2"%s/>`+"\n",
		num(r.X), num(r.Y), num(r.W), num(r.H), num(pal.radius), fill, stroke, dash)
	if pal.cap {
		// archdoc's look: kind is hue, and a cap in the stroke colour along the top edge.
		fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="3" fill="%s"/>`+"\n", num(r.X), num(r.Y), num(r.W), stroke)
	}

	name, kind, desc := boxLines(n)
	cx := r.X + r.W/2
	y := r.Y + boxPad + nameLine - 3

	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="13" font-weight="bold" fill="%s" text-anchor="middle"%s>%s</text>`+"\n",
		num(cx), num(y), text, italic(n.NameProv), esc(name))
	y += textLine
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="10" fill="%s" text-anchor="middle" opacity="0.85"%s>%s</text>`+"\n",
		num(cx), num(y), text, italic(n.TechProv), esc(kind))

	if len(desc) > 0 {
		y += 4
		for _, line := range desc {
			y += textLine
			fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="10" fill="%s" text-anchor="middle"%s>%s</text>`+"\n",
				num(cx), num(y-2), text, italic(n.DescProv), esc(line))
		}
	}

	b.WriteString("</g>\n")
	return b.String()
}

// svgTypeLabel is typeLabel without the Mermaid escaping, for text the SVG escapes itself.
func svgTypeLabel(n core.Node) string {
	kind := "Container"
	switch n.Kind {
	case core.Actor:
		kind = "Person"
	case core.External:
		kind = "External System"
	case core.System:
		kind = "Software System"
	case core.Component:
		kind = "Component"
	case core.Module:
		kind = "Folder"
	}
	if n.Technology == "" {
		return "[" + kind + "]"
	}
	return "[" + kind + ": " + n.Technology + "]"
}

// strokeWidth thickens an arrow that stands for many imports: 1.2 for one, growing with the
// logarithm of the count, never past 4.
func strokeWidth(e core.Edge) float64 {
	if e.Weight <= 1 {
		return 1.2
	}
	return math.Min(4, 1.2+math.Log2(float64(e.Weight))*0.4)
}

func italic(p core.Provenance) string {
	if p.Origin.Interpretation() {
		return ` font-style="italic"`
	}
	return ""
}

func edgeOf(m core.Model, from, to string) (core.Edge, bool) {
	for _, e := range m.Edges {
		if e.From == from && e.To == to {
			return e, true
		}
	}
	return core.Edge{}, false
}

func esc(s string) string { return html.EscapeString(s) }

// num formats a coordinate with two decimals: enough precision for a picture, and a fixed format
// so identical layouts produce identical bytes.
func num(f float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", f), "0"), ".")
}
