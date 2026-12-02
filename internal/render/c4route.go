package render

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/goccy/go-graphviz"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A C4 diagram's arrows, routed as the overview's are: at right angles, around boxes that do not move,
// each label on the longest stretch of its route where it covers no box and no other label. Graphviz's
// own curves cross the whole diagram once a view has many arrows — Box Office's api, fifteen components
// and forty-one imports, read as a tangle; at right angles they run in lanes between the boxes.

// cornerRadius is how round a route's corners are drawn.
const cornerRadius = 6.0

// orthogonal re-routes every path of a laid-out view at right angles, keeping every box and boundary
// where it is. On any failure the layout is returned as it was: curved, still correct.
func orthogonal(ctx context.Context, view core.Model, l core.Layout) core.Layout {
	if len(l.Paths) == 0 {
		return l
	}
	routed, err := orthoRoutes(ctx, view, l)
	if err != nil {
		return l
	}
	l.Paths = routed
	return l
}

func orthoRoutes(ctx context.Context, view core.Model, l core.Layout) ([]core.Path, error) {
	graphvizMu.Lock() // one layout at a time: see graphvizMu
	defer graphvizMu.Unlock()
	g, err := graphviz.New(ctx)
	if err != nil {
		return nil, err
	}
	defer g.Close()
	g.SetLayout(graphviz.NEATO)

	id := map[string]string{}
	var b strings.Builder
	b.WriteString("digraph c4 {\n  graph [splines=ortho, overlap=true, inputscale=72, outputorder=edgesfirst, esep=4];\n")
	b.WriteString("  node [shape=box, fixedsize=true, label=\"\"];\n")
	for i, box := range l.Boxes {
		id[box.ID] = "n" + strconv.Itoa(i)
		r := box.Rect
		// Graphviz's y grows upward: each box is given with y turned over, and read back the same way.
		fmt.Fprintf(&b, "  n%d [pos=\"%.1f,%.1f!\", width=%.3f, height=%.3f];\n", i, r.X+r.W/2, -(r.Y + r.H/2), r.W/72, r.H/72)
	}
	// Each boundary's label, as a box no route may cross.
	for i, gr := range l.Groups {
		r := groupTitle(gr)
		fmt.Fprintf(&b, "  t%d [pos=\"%.1f,%.1f!\", width=%.3f, height=%.3f, style=invis];\n", i, r.X+r.W/2, -(r.Y + r.H/2), r.W/72, r.H/72)
	}
	var paths []core.Path
	for _, p := range l.Paths {
		if id[p.From] == "" || id[p.To] == "" {
			continue
		}
		paths = append(paths, p)
		fmt.Fprintf(&b, "  %s -> %s;\n", id[p.From], id[p.To])
	}
	b.WriteString("}\n")

	graph, err := graphviz.ParseBytes([]byte(b.String()))
	if err != nil {
		return nil, err
	}
	defer graph.Close()
	var out bytes.Buffer
	if err := g.Render(ctx, graph, graphviz.Format("json0"), &out); err != nil {
		return nil, err
	}
	var v struct {
		Objects []struct {
			Pos string `json:"pos"`
		} `json:"objects"`
		Edges []struct {
			Pos string `json:"pos"`
		} `json:"edges"`
	}
	if err := json.Unmarshal(out.Bytes(), &v); err != nil {
		return nil, err
	}
	if len(v.Edges) != len(paths) || len(v.Objects) == 0 {
		return nil, fmt.Errorf("routing returned %d routes for %d arrows", len(v.Edges), len(paths))
	}
	// Graphviz translates the drawing: the first box, given and returned, says by how much.
	p0, err := numbers(v.Objects[0].Pos, 2)
	if err != nil {
		return nil, err
	}
	r0 := l.Boxes[0].Rect
	dx, dy := p0[0]-(r0.X+r0.W/2), p0[1]+(r0.Y+r0.H/2)
	back := func(x, y float64) core.Point { return core.Point{X: x - dx, Y: dy - y} }

	edges := map[string]core.Edge{}
	for _, e := range view.Edges {
		edges[e.From+"\x00"+e.To] = e
	}
	var placed []core.Rect // what a label may not cover: the boxes, the boundaries' labels, the labels placed
	for _, box := range l.Boxes {
		placed = append(placed, box.Rect)
	}
	for _, gr := range l.Groups {
		placed = append(placed, groupTitle(gr))
	}
	out2 := make([]core.Path, 0, len(paths))
	for i, e := range v.Edges {
		pts := edgePoints(e.Pos, back)
		if len(pts) < 2 {
			return nil, fmt.Errorf("an arrow with no route")
		}
		p := paths[i]
		curve, tip := headed(pts)
		p.Curve = curve
		p.Tip = &tip
		p.LabelAt = nil
		if text := edgeText(edges[p.From+"\x00"+p.To]); text != "" {
			w, h := labelBox(text)
			at := labelPoint(pts, w, h, placed)
			p.LabelAt = &at
			placed = append(placed, core.Rect{X: at.X - w/2, Y: at.Y - h/2, W: w, H: h})
		}
		out2 = append(out2, p)
	}
	return out2, nil
}

// groupTitle is where a boundary's label is drawn: its top-left, one line high.
func groupTitle(g core.Boundary) core.Rect {
	w := float64(len([]rune(g.Label)))*6.2 + 16
	return core.Rect{X: g.Rect.X, Y: g.Rect.Y, W: math.Min(w, g.Rect.W), H: 20}
}

// labelBox is the size a relationship's label is drawn at: its lines wrapped as the drawing wraps them.
func labelBox(text string) (float64, float64) {
	lines := wrap(text, labelChars, 3)
	w := 0.0
	for _, l := range lines {
		w = math.Max(w, float64(len([]rune(l)))*labelSize*0.56)
	}
	return w + 10, float64(len(lines))*(labelSize+3) + 6
}

// labelPoint is where a label of a size goes on a route: the middle of its longest stretch, or failing
// that the first place along any stretch, longest first, where it covers nothing placed.
func labelPoint(pts []core.Point, w, h float64, placed []core.Rect) core.Point {
	type stretch struct {
		a, b core.Point
		l    float64
	}
	var ss []stretch
	for i := 1; i < len(pts); i++ {
		ss = append(ss, stretch{pts[i-1], pts[i], math.Abs(pts[i].X-pts[i-1].X) + math.Abs(pts[i].Y-pts[i-1].Y)})
	}
	// Longest first, then in route order: the same route gives the same place (AC-7).
	for i := 1; i < len(ss); i++ {
		for j := i; j > 0 && ss[j].l > ss[j-1].l; j-- {
			ss[j], ss[j-1] = ss[j-1], ss[j]
		}
	}
	at := func(s stretch, t float64) core.Point {
		return core.Point{X: s.a.X + (s.b.X-s.a.X)*t, Y: s.a.Y + (s.b.Y-s.a.Y)*t}
	}
	for _, s := range ss {
		for _, t := range []float64{0.5, 0.35, 0.65, 0.2, 0.8} {
			p := at(s, t)
			r := core.Rect{X: p.X - w/2, Y: p.Y - h/2, W: w, H: h}
			free := true
			for _, q := range placed {
				if overlaps(r, q) {
					free = false
					break
				}
			}
			if free {
				return p
			}
		}
	}
	return at(ss[0], 0.5)
}

// arrowLength is how far before its tip a route's line stops: the arrowhead's length, drawn from there.
const arrowLength = 7.0

// headed is a right-angled route as a layout keeps it: its line, stopping an arrowhead's length short of
// the target, and the tip. The last stretch, from where the line stops to the tip, is what points the
// arrowhead — a line ending at the tip itself leaves it no direction, and it is drawn on its side, half
// under the box.
func headed(pts []core.Point) ([]core.Point, core.Point) {
	tip := pts[len(pts)-1]
	line := append([]core.Point(nil), pts...)
	if n := len(line); n >= 2 {
		prev := line[n-2]
		if l := span(prev, tip); l > arrowLength+1 {
			line[n-1] = towards(tip, prev, arrowLength)
		}
	}
	return rounded(line, cornerRadius), tip
}

// rounded is a right-angled line as the cubic Bézier chain a layout's paths are kept in: each stretch
// straight, each corner a quarter-turn of the radius — or less, where a stretch is short.
func rounded(pts []core.Point, radius float64) []core.Point {
	out := []core.Point{pts[0]}
	line := func(a, b core.Point) {
		out = append(out, lerp(a, b, 1.0/3), lerp(a, b, 2.0/3), b)
	}
	cur := pts[0]
	for i := 1; i < len(pts)-1; i++ {
		prev, corner, next := pts[i-1], pts[i], pts[i+1]
		r := math.Min(radius, math.Min(span(prev, corner), span(corner, next))/2)
		in := towards(corner, prev, r)
		outp := towards(corner, next, r)
		line(cur, in)
		out = append(out, corner, corner, outp)
		cur = outp
	}
	line(cur, pts[len(pts)-1])
	return out
}

func lerp(a, b core.Point, t float64) core.Point {
	return core.Point{X: a.X + (b.X-a.X)*t, Y: a.Y + (b.Y-a.Y)*t}
}

func span(a, b core.Point) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }

// towards is the point d along from a towards b.
func towards(a, b core.Point, d float64) core.Point {
	l := span(a, b)
	if l == 0 {
		return a
	}
	return core.Point{X: a.X + (b.X-a.X)/l*d, Y: a.Y + (b.Y-a.Y)/l*d}
}
