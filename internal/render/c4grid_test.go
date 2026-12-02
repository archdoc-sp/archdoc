package render

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// tangle is a container's components, many of them joined: the shape that read as a tangle when
// Graphviz curved every arrow — fifteen parts and about forty imports, as Box Office's api has.
func tangle() core.Model {
	at := func(line int) core.Provenance { return core.Provenance{File: "api/src/x.ts", Line: line} }
	m := core.Model{Name: "shop", Nodes: []core.Node{{ID: "svc:api", Name: "api", Kind: core.Application, Evidence: core.Declared, Prov: at(1)}}}
	for i := 0; i < 15; i++ {
		m.Nodes = append(m.Nodes, core.Node{ID: fmt.Sprintf("cmp:api/c%02d", i), Name: fmt.Sprintf("c%02d", i), Kind: core.Component, Parent: "svc:api", Evidence: core.Declared, Prov: at(10 + i)})
	}
	add := func(a, b int) {
		m.Edges = append(m.Edges, core.Edge{From: fmt.Sprintf("cmp:api/c%02d", a), To: fmt.Sprintf("cmp:api/c%02d", b), Label: "uses", Prov: []core.Provenance{at(100 + a*20 + b)}})
	}
	for i := 0; i < 15; i++ {
		for _, d := range []int{1, 3, 7} {
			if j := i + d; j < 15 {
				add(i, j)
			}
		}
	}
	add(9, 4) // a cycle: drawn back up
	return m.Normalise()
}

// anchors are a path's points between its curves: where each stretch and each corner starts and ends.
func anchors(p core.Path) []core.Point {
	var out []core.Point
	for i := 0; i < len(p.Curve); i += 3 {
		out = append(out, p.Curve[i])
	}
	return out
}

// A C4 view is laid out on a grid, the same way every time: no two boxes overlap, every stretch of
// every arrow runs straight across or straight down, and none runs through a box.
func TestTheGridLaysOutInLanes(t *testing.T) {
	m := tangle()
	view := componentView(m, "svc:api").Model
	l, err := Layout(context.Background(), view, true)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := Layout(context.Background(), view, true)
	if !reflect.DeepEqual(l, again) {
		t.Fatal("the same view laid out twice differs (AC-7)")
	}
	if l.Version != LayoutVersion || len(l.Groups) != 1 || !l.Groups[0].System {
		t.Fatalf("version %d, boundaries %+v", l.Version, l.Groups)
	}
	rect := map[string]core.Rect{}
	for i, a := range l.Boxes {
		rect[a.ID] = a.Rect
		for _, b := range l.Boxes[i+1:] {
			if overlaps(a.Rect, b.Rect) {
				t.Errorf("%s and %s overlap", a.ID, b.ID)
			}
		}
	}
	if len(l.Paths) == 0 {
		t.Fatal("no arrows drawn")
	}
	for _, p := range l.Paths {
		// Its arrowhead is on its target: on the top edge, or the bottom for an arrow back up or along a row.
		r := rect[p.To]
		if math.Abs(p.Tip.Y-r.Y) > 0.5 && math.Abs(p.Tip.Y-(r.Y+r.H)) > 0.5 || p.Tip.X < r.X || p.Tip.X > r.X+r.W {
			t.Errorf("%s → %s ends at %v, off %s's top and bottom %v", p.From, p.To, *p.Tip, p.To, r)
		}
		pts := anchors(p)
		for i := 1; i < len(pts); i++ {
			a, b := pts[i-1], pts[i]
			if span(a, b) <= 2*cornerRadius+0.5 {
				continue // a corner
			}
			if math.Abs(a.X-b.X) > 0.5 && math.Abs(a.Y-b.Y) > 0.5 {
				t.Errorf("%s → %s runs at a slant from %v to %v", p.From, p.To, a, b)
			}
			for id, r := range rect {
				if id == p.From || id == p.To {
					continue
				}
				inner := core.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
				line := core.Rect{X: math.Min(a.X, b.X), Y: math.Min(a.Y, b.Y), W: math.Abs(a.X - b.X), H: math.Abs(a.Y - b.Y)}
				if overlaps(line, inner) {
					t.Errorf("%s → %s runs through %s", p.From, p.To, id)
				}
			}
		}
	}
}

// Where arrows carry no words, those into one box arrive at one arrowhead; where they carry words,
// each arrives on its own, with its label on its own line.
func TestArrowsShareAnEndOnlyWithoutWords(t *testing.T) {
	m := tangle()
	l, _ := Layout(context.Background(), componentView(m, "svc:api").Model, true)
	// one arrowhead on each edge of a box arrows reach: its top, and its bottom for an arrow back up
	tips := map[string]map[core.Point]bool{}
	for _, p := range l.Paths {
		side := fmt.Sprintf("%s@%.0f", p.To, p.Tip.Y)
		if tips[side] == nil {
			tips[side] = map[core.Point]bool{}
		}
		tips[side][*p.Tip] = true
	}
	for side, ts := range tips {
		if len(ts) != 1 {
			t.Errorf("%d arrowheads into %s, want one", len(ts), side)
		}
	}

	at := func(line int) core.Provenance { return core.Provenance{File: "compose.yml", Line: line} }
	c := core.Model{Name: "shop"}
	c.Nodes = append(c.Nodes, core.Node{ID: "svc:api", Name: "api", Kind: core.Application, Evidence: core.Declared, Prov: at(1)})
	for i, n := range []string{"web", "mobile", "cli"} {
		c.Nodes = append(c.Nodes, core.Node{ID: "svc:" + n, Name: n, Kind: core.Application, Evidence: core.Declared, Prov: at(10 + i)})
		c.Edges = append(c.Edges, core.Edge{From: "svc:" + n, To: "svc:api", Label: "calls the API of", Prov: []core.Provenance{at(20 + i)}})
	}
	cl, _ := Layout(context.Background(), c.Normalise().Container(), true)
	seen := map[core.Point]bool{}
	for _, p := range cl.Paths {
		if p.LabelAt == nil {
			t.Fatalf("%s → %s has no label", p.From, p.To)
		}
		if seen[*p.Tip] {
			t.Errorf("two labelled arrows share the arrowhead at %v", *p.Tip)
		}
		seen[*p.Tip] = true
		if math.Abs(p.LabelAt.X-p.Tip.X) > 0.5 {
			t.Errorf("%s → %s: its label is not on its own last stretch", p.From, p.To)
		}
	}
}

// stretches are a path's straight runs, its last one into the tip included.
func stretches(p core.Path) [][2]core.Point {
	pts := anchors(p)
	pts = append(pts, *p.Tip)
	var out [][2]core.Point
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		if span(a, b) < 0.5 {
			continue
		}
		if math.Abs(a.X-b.X) < 0.5 || math.Abs(a.Y-b.Y) < 0.5 {
			out = append(out, [2]core.Point{a, b})
		}
	}
	return out
}

// shared is how long two straight runs lie on one line.
func shared(s, t [2]core.Point) float64 {
	if math.Abs(s[0].X-s[1].X) < 0.5 && math.Abs(t[0].X-t[1].X) < 0.5 && math.Abs(s[0].X-t[0].X) < 0.5 {
		lo := math.Max(math.Min(s[0].Y, s[1].Y), math.Min(t[0].Y, t[1].Y))
		hi := math.Min(math.Max(s[0].Y, s[1].Y), math.Max(t[0].Y, t[1].Y))
		return hi - lo
	}
	if math.Abs(s[0].Y-s[1].Y) < 0.5 && math.Abs(t[0].Y-t[1].Y) < 0.5 && math.Abs(s[0].Y-t[0].Y) < 0.5 {
		lo := math.Max(math.Min(s[0].X, s[1].X), math.Min(t[0].X, t[1].X))
		hi := math.Min(math.Max(s[0].X, s[1].X), math.Max(t[0].X, t[1].X))
		return hi - lo
	}
	return 0
}

// An arrowhead points along its arrow: the line stops an arrowhead's length short of the tip, and the
// last stretch runs straight into it. And two arrows share a line only where a reader can tell which way
// it runs — out of one box together, or into one box together; never one leaving where another arrives.
func TestArrowsPointAndNeverRunOnAnotherSLine(t *testing.T) {
	for _, view := range []core.Model{componentView(tangle(), "svc:api").Model, wideCalls()} {
		l, err := Layout(context.Background(), view, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range l.Paths {
			last := p.Curve[len(p.Curve)-1]
			d := span(last, *p.Tip)
			if d < arrowLength-0.5 || (math.Abs(last.X-p.Tip.X) > 0.5 && math.Abs(last.Y-p.Tip.Y) > 0.5) {
				t.Errorf("%s → %s: its arrowhead has no straight stretch to point along (%v to %v)", p.From, p.To, last, *p.Tip)
			}
		}
		for i, p := range l.Paths {
			for _, q := range l.Paths[i+1:] {
				if p.From == q.From || p.To == q.To {
					continue
				}
				for _, s := range stretches(p) {
					for _, u := range stretches(q) {
						if shared(s, u) > 1 {
							t.Errorf("%s → %s and %s → %s run on one line from %v to %v", p.From, p.To, q.From, q.To, s[0], s[1])
						}
					}
				}
			}
		}
	}
}

// wideCalls is a container view whose boxes share columns with what calls them, a back arrow among
// them: where a box's drop and another's arrival would line up.
func wideCalls() core.Model {
	at := func(line int) core.Provenance { return core.Provenance{File: "compose.yml", Line: line} }
	m := core.Model{Name: "shop"}
	names := []string{"web", "api", "worker", "db", "cache", "mail"}
	for i, n := range names {
		m.Nodes = append(m.Nodes, core.Node{ID: "svc:" + n, Name: n, Kind: core.Application, Evidence: core.Declared, Prov: at(1 + i)})
	}
	for i, e := range [][2]string{{"web", "api"}, {"api", "db"}, {"api", "cache"}, {"worker", "db"}, {"worker", "mail"}, {"web", "cache"}, {"cache", "api"}, {"api", "mail"}} {
		m.Edges = append(m.Edges, core.Edge{From: "svc:" + e[0], To: "svc:" + e[1], Prov: []core.Provenance{at(20 + i)}})
	}
	return m.Normalise().Container()
}
