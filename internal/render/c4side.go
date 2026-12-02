package render

import (
	"math"
	"sort"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The outside systems beside the boundary rather than below it, when that keeps a diagram nearer a
// page's shape. Stacked under a narrow system — one column of containers — they make a long strip;
// at the side, as C4's tools often put them, the picture comes out square, and "outside" is said by
// where they stand. Each stands level with what calls it; an arrow runs straight across where its
// caller is level with it, and otherwise along a lane of its own beside the boundary, into the
// system's left edge. The labels stand in a column before the outside systems.
//
// Only where it reads cleanly: every caller of an outside system is the rightmost box of its row, so
// its arrow leaves from its right side over nothing, and no outside system calls in. Otherwise they
// stay below.

const (
	sideGap   = 40.0 // between the system's edge and the first lane
	sideStack = 28.0 // between two outside systems in their column
)

// gridLayout is a C4 view on the grid, with its outside systems below or beside the system, whichever
// comes out nearer a page's shape.
func gridLayout(view core.Model, group bool) (core.Layout, bool) {
	below, ok := gridPlace(view, group)
	if !ok {
		return below, false
	}
	side, ok := sidePlace(view, group)
	if !ok || distance(aspect(side)) >= distance(aspect(below)) {
		return below, true
	}
	return side, true
}

func outsideSystem(n core.Node) bool {
	return n.Kind == core.External || (n.Evidence == core.Referenced && n.Kind != core.Actor)
}

func sidePlace(view core.Model, group bool) (core.Layout, bool) {
	isOut := map[string]bool{}
	var outs []core.Node
	for _, n := range view.Nodes {
		if outsideSystem(n) {
			isOut[n.ID] = true
			outs = append(outs, n)
		}
	}
	if len(outs) == 0 {
		return core.Layout{}, false
	}
	// The rest, on the grid as ever.
	inner := view
	inner.Nodes, inner.Edges = nil, nil
	for _, n := range view.Nodes {
		if !isOut[n.ID] {
			inner.Nodes = append(inner.Nodes, n)
		}
	}
	var side []core.Edge
	for _, e := range view.Edges {
		switch {
		case isOut[e.From]:
			return core.Layout{}, false // an outside system calling in: below, where the grid routes it
		case isOut[e.To]:
			side = append(side, e)
		default:
			inner.Edges = append(inner.Edges, e)
		}
	}
	if len(side) == 0 || len(inner.Nodes) == 0 {
		return core.Layout{}, false
	}
	l, ok := gridPlace(inner, group)
	if !ok {
		return core.Layout{}, false
	}
	rect := map[string]core.Rect{}
	for _, b := range l.Boxes {
		rect[b.ID] = b.Rect
	}
	// Every caller the rightmost box of its row.
	for _, e := range side {
		c, ok := rect[e.From]
		if !ok {
			return core.Layout{}, false
		}
		for _, b := range l.Boxes {
			if b.Rect.X > c.X+c.W && b.Rect.Y < c.Y+c.H && c.Y < b.Rect.Y+b.Rect.H {
				return core.Layout{}, false
			}
		}
	}
	// Where the system ends on the right: its boundary, or its rightmost box.
	right := 0.0
	for _, b := range l.Boxes {
		right = math.Max(right, b.Rect.X+b.Rect.W)
	}
	for _, g := range l.Groups {
		right = math.Max(right, g.Rect.X+g.Rect.W)
	}

	// Each outside system level with what calls it, in that order, none over another.
	type place struct {
		n     core.Node
		want  float64
		r     core.Rect
		edges []core.Edge
	}
	byID := map[string]*place{}
	var places []*place
	for _, n := range outs {
		p := &place{n: n}
		byID[n.ID] = p
		places = append(places, p)
	}
	for _, e := range side {
		byID[e.To].edges = append(byID[e.To].edges, e)
	}
	colW := 0.0
	for _, p := range places {
		colW = math.Max(colW, boxWidthOf(p.n))
		if len(p.edges) == 0 {
			return core.Layout{}, false // reached by nothing inside: below, with the people who reach it
		}
		s := 0.0
		for _, e := range p.edges {
			c := rect[e.From]
			s += c.Y + c.H/2
		}
		p.want = s / float64(len(p.edges))
	}
	sort.SliceStable(places, func(i, j int) bool {
		if places[i].want != places[j].want {
			return places[i].want < places[j].want
		}
		return places[i].n.ID < places[j].n.ID
	})

	// Labels: the widest decides the room before the column.
	labelW, labelH := 0.0, 0.0
	for _, e := range side {
		if t := edgeText(e); t != "" {
			w, h := labelBox(t)
			labelW, labelH = math.Max(labelW, w), math.Max(labelH, h)
		}
	}
	portGap := math.Max(22, labelH+8)

	// Ports on each outside system's left edge, spread in the order of their callers, top to bottom.
	type side2 struct {
		e        core.Edge
		from     core.Rect
		py, sy   float64 // the port on the outside system, the exit on the caller
		direct   bool
		track    int
		lw, lh   float64
		text     string
	}
	var arrows []*side2
	y := gridMargin
	for _, p := range places {
		h := boxHeight(p.n)
		k := float64(len(p.edges))
		h = math.Max(h, (k-1)*portGap+24) // room for its ports
		top := math.Max(p.want-h/2, y)
		p.r = core.Rect{W: boxWidthOf(p.n), H: h, Y: top}
		y = top + h + sideStack
		sort.SliceStable(p.edges, func(i, j int) bool {
			a, b := rect[p.edges[i].From], rect[p.edges[j].From]
			if a.Y != b.Y {
				return a.Y < b.Y
			}
			return p.edges[i].From < p.edges[j].From
		})
		for i, e := range p.edges {
			py := p.r.Y + p.r.H/2
			if k > 1 {
				py = p.r.Y + p.r.H/2 - (k-1)*portGap/2 + float64(i)*portGap
			}
			a := &side2{e: e, from: rect[e.From], py: py}
			if t := edgeText(e); t != "" {
				a.text = t
				a.lw, a.lh = labelBox(t)
			}
			arrows = append(arrows, a)
		}
	}
	// Exits on each caller's right side: straight across where the port is level with the caller; the
	// rest spread over its right edge, each at its own height.
	byCaller := map[string][]*side2{}
	for _, a := range arrows {
		byCaller[a.e.From] = append(byCaller[a.e.From], a)
	}
	callers := make([]string, 0, len(byCaller))
	for c := range byCaller {
		callers = append(callers, c)
	}
	sort.Strings(callers)
	for _, c := range callers {
		as := byCaller[c]
		r := rect[c]
		var used []float64
		free := func(y float64) bool {
			for _, u := range used {
				if math.Abs(u-y) < portGap-1 {
					return false
				}
			}
			return true
		}
		for _, a := range as {
			if a.py >= r.Y+10 && a.py <= r.Y+r.H-10 && free(a.py) {
				a.sy, a.direct = a.py, true
				used = append(used, a.py)
			}
		}
		var rest []*side2
		for _, a := range as {
			if !a.direct {
				rest = append(rest, a)
			}
		}
		for i, a := range rest {
			yy := r.Y + r.H*float64(i+1)/float64(len(rest)+1)
			for !free(yy) && yy < r.Y+r.H-6 {
				yy += 6
			}
			a.sy = yy
			used = append(used, yy)
		}
	}
	// Lanes beside the system for the arrows that change height: each its own track.
	var lanes []*side2
	for _, a := range arrows {
		if !a.direct {
			lanes = append(lanes, a)
		}
	}
	sort.SliceStable(lanes, func(i, j int) bool {
		ai, aj := math.Min(lanes[i].sy, lanes[i].py), math.Min(lanes[j].sy, lanes[j].py)
		if ai != aj {
			return ai < aj
		}
		return lanes[i].e.From+lanes[i].e.To < lanes[j].e.From+lanes[j].e.To
	})
	var ends []float64
	for _, a := range lanes {
		lo, hi := math.Min(a.sy, a.py), math.Max(a.sy, a.py)
		t := -1
		for k, end := range ends {
			if end < lo-1e-9 {
				t = k
				break
			}
		}
		if t < 0 {
			t = len(ends)
			ends = append(ends, 0)
		}
		ends[t] = hi + 0.0001
		a.track = t
	}
	laneX := func(t int) float64 { return right + sideGap + float64(t)*gridTrack }
	lanesEnd := right + sideGap + float64(max(len(ends)-1, 0))*gridTrack
	colX := lanesEnd + 16 + labelW + 16
	if labelW == 0 {
		colX = lanesEnd + 40
	}

	// The drawing: the grid's, the outside systems in their column, the arrows to them.
	out := l
	height := l.Height
	for _, p := range places {
		p.r.X = colX + (colW-p.r.W)/2
		out.Boxes = append(out.Boxes, core.Box{ID: p.n.ID, Rect: p.r})
		height = math.Max(height, p.r.Y+p.r.H+gridMargin)
	}
	out.Width = colX + colW + gridMargin
	out.Height = height
	labelX := (lanesEnd + colX) / 2
	if labelW > 0 {
		labelX = lanesEnd + 16 + labelW/2
	}
	for _, a := range arrows {
		to := byID[a.e.To].r
		var pts []core.Point
		if a.direct {
			pts = []core.Point{{X: a.from.X + a.from.W, Y: a.py}, {X: to.X, Y: a.py}}
		} else {
			x := laneX(a.track)
			pts = []core.Point{{X: a.from.X + a.from.W, Y: a.sy}, {X: x, Y: a.sy}, {X: x, Y: a.py}, {X: to.X, Y: a.py}}
		}
		curve, tip := headed(pts)
		p := core.Path{From: a.e.From, To: a.e.To, Curve: curve, Tip: &tip}
		if a.text != "" {
			at := core.Point{X: labelX, Y: a.py}
			p.LabelAt = &at
		}
		out.Paths = append(out.Paths, p)
	}
	// The boundary's name may now sit where an arrow leaves: placed again, with every arrow known.
	for i, g := range out.Groups {
		if g.System {
			out.Groups[i].LabelAt = boundaryLabel(g.Rect, g.Label, out.Paths)
		}
	}
	return out, true
}
