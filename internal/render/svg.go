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

	b.WriteString(`<defs><marker id="arrow" viewBox="0 0 10 10" refX="10" refY="5" markerUnits="userSpaceOnUse" markerWidth="9.6" markerHeight="9.6" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="#707070"/></marker></defs>` + "\n")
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
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#707070" stroke-width="%s" marker-end="url(#arrow)"/>`+"\n", d.String(), num(strokeWidth(e)))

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

// tableBox draws a table: its name in a header band, then a line per column — the name, its
// type, and marks for a primary key (PK), a foreign key (FK) and a nullable column (?).
func tableBox(n core.Node, r core.Rect) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<g id="%s">`+"\n", esc(n.ID))
	fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" rx="4" fill="#ffffff" stroke="#5d82a8" stroke-width="1.2"/>`+"\n",
		num(r.X), num(r.Y), num(r.W), num(r.H))
	head := boxPad + nameLine + 2
	fmt.Fprintf(&b, `<path d="M%s,%s h%s v%s h%s z" fill="#dbe7f3"/>`+"\n", num(r.X+0.6), num(r.Y+0.6), num(r.W-1.2), num(head), num(-(r.W - 1.2)))
	fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="12.5" font-weight="bold" fill="#0b2a4a">%s</text>`+"\n",
		num(r.X+boxPad), num(r.Y+boxPad+nameLine-4), esc(n.Name))
	y := r.Y + head + 4
	for i, c := range n.Columns {
		if i == tableRows && len(n.Columns) > tableRows+1 {
			y += textLine
			fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="10" fill="#6d7a77">… %d more</text>`+"\n",
				num(r.X+boxPad), num(y-2), len(n.Columns)-tableRows)
			break
		}
		y += textLine
		mark := ""
		switch {
		case c.Primary && c.References != "":
			mark = "PK FK"
		case c.Primary:
			mark = "PK"
		case c.References != "":
			mark = "FK"
		}
		name := c.Name
		if c.Nullable {
			name += "?"
		}
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="10" fill="#15201e" font-family="Menlo, monospace">%s</text>`+"\n",
			num(r.X+boxPad), num(y-2), esc(name))
		right := strings.TrimSpace(mark + " " + clip(c.Type, 14))
		fmt.Fprintf(&b, `<text x="%s" y="%s" font-size="9.5" fill="#6d7a77" text-anchor="end" font-family="Menlo, monospace">%s</text>`+"\n",
			num(r.X+r.W-boxPad), num(y-2), esc(right))
	}
	b.WriteString("</g>\n")
	return b.String()
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n-1] + "…"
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
