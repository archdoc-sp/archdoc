package render

import (
	"math"
	"sort"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A C4 diagram laid out as the overview is: archdoc places every box itself, and routes every arrow in
// lanes. Graphviz placed and curved them before, and once a view had many arrows they crossed the whole
// diagram — Box Office's api, fifteen components and forty-one imports, read as a tangle.
//
// The boxes go in layers, callers above what they call, as C4 reads; people above the boundary, the
// systems outside it below; the parts everything uses, whose arrows are not drawn, in a band at the
// foot. Each layer is a row of a grid, its boxes in aligned columns, each as near as it can be to what
// calls it; a row too wide wraps. An arrow leaves the bottom of its box, runs along the channel between
// two rows, down the gap between two columns when it has rows to cross, and into the top of its target
// — each on a track of its own, so no two share a line, and the arrowheads into one box spread along
// its top. An arrow back up — a cycle — leaves the top and enters the bottom.
//
// gridLayout returns false for what it does not draw — a boundary inside the boundary (networks), a
// data-flow's stages — which Graphviz still places.

const (
	gridColGap   = 56.0 // the least gap between columns: a lane
	gridRowGap   = 44.0 // the least gap between rows
	gridTrack    = 9.0  // between two arrows sharing a channel or a lane
	gridMargin   = 24.0
	gridPad      = 24.0 // a boundary's inside, around its boxes
	gridTitle    = 26.0 // a boundary's label, above its boxes
	gridLabelGap = 10.0 // around a relationship's label, in a channel
)

type gridNode struct {
	n         core.Node
	w, h      float64
	row, col  int
	inside    bool
	x, y      float64
	topPorts  []*gridEnd
	downPorts []*gridEnd
}

// gridEnd is one end of an arrow on a box's edge.
type gridEnd struct {
	edge  *gridEdge
	other *gridNode
	x     float64
}

type gridEdge struct {
	e        core.Edge
	from, to *gridNode
	up       bool // back up a row or more: out of the source's top, into the target's bottom
	same     bool // between two boxes of one row — a cycle broken there: along the channel below it
	out, in  *gridEnd
	label    string
	lw, lh   float64
	// the route, by rows and lanes until the grid's sizes are known
	chanA, chanB int // channels used: chanA after the source's row (or before, going up), chanB before the target's
	lane         int // the gap between columns crossed, -1 when the target is in the next row
	trackA       int
	trackB       int
	laneTrack    int
	pts          []core.Point
}

// gridOpts are the grid's choices a kind of view makes.
type gridOpts struct {
	// separate gives each line its own ports at both ends, and its own track out of a box: an
	// entity-relationship diagram's, whose ends each carry their own kind.
	separate bool
	// fill fills the rows in the layers' order, each as wide as a row may be, instead of a row per layer:
	// a long chain then folds into a few rows, what it starts from above it or in its row, never below.
	fill bool
}

func gridPlace(view core.Model, group bool) (core.Layout, bool) {
	return gridPlaceWith(view, group, gridOpts{})
}

func gridPlaceWith(view core.Model, group bool, opts gridOpts) (core.Layout, bool) {
	if len(view.Stages) > 0 || len(view.Nodes) == 0 {
		return core.Layout{}, false
	}
	inside, outside := partition(view.Nodes, group)
	if len(inside) > 0 && boundaries(view, inside) != nil {
		return core.Layout{}, false
	}
	nodes := map[string]*gridNode{}
	var order []*gridNode
	in := map[string]bool{}
	for _, n := range inside {
		in[n.ID] = true
	}
	for _, n := range view.Nodes {
		g := &gridNode{n: n, w: boxWidthOf(n), h: boxHeight(n), inside: in[n.ID]}
		nodes[n.ID] = g
		order = append(order, g)
	}
	_ = outside

	// The arrows drawn: not into a part everything uses, nor out of one that uses most things — those
	// are said on its box (toDOT does the same).
	var edges []*gridEdge
	for _, e := range view.Edges {
		f, t := nodes[e.From], nodes[e.To]
		if f == nil || t == nil || f == t || t.n.UsedBy > 0 || f.n.UsesMany > 0 {
			continue
		}
		ge := &gridEdge{e: e, from: f, to: t}
		if text := edgeText(e); text != "" {
			ge.label = text
			ge.lw, ge.lh = labelBox(text)
		}
		edges = append(edges, ge)
	}

	rows := gridRows(order, edges, len(inside) > 0, opts.fill)
	placeColumns(rows, edges)

	// Ports: the arrows out of a box spread along its bottom, those into it along its top, each in the
	// order of the box at the other end, left to right — so they do not cross where they leave.
	for _, ge := range edges {
		up := ge.from.row > ge.to.row
		ge.up = up
		ge.same = ge.from.row == ge.to.row
		src, dst := ge.from, ge.to
		ge.out = &gridEnd{edge: ge, other: dst}
		ge.in = &gridEnd{edge: ge, other: src}
		if ge.same { // along a row: out of the source's bottom, into the target's bottom
			src.downPorts = append(src.downPorts, ge.out)
			dst.downPorts = append(dst.downPorts, ge.in)
		} else if up { // back up: out of the source's top, into the target's bottom
			src.topPorts = append(src.topPorts, ge.out)
			dst.downPorts = append(dst.downPorts, ge.in)
		} else {
			src.downPorts = append(src.downPorts, ge.out)
			dst.topPorts = append(dst.topPorts, ge.in)
		}
	}
	cols := 0
	for _, r := range rows {
		for _, g := range r {
			cols = max(cols, g.col+1)
		}
	}
	colW := 0.0
	for _, g := range order {
		colW = math.Max(colW, g.w)
	}

	// Channels and lanes first by index: channel i is below row i; lane j is right of column j.
	type span struct {
		a, b  float64 // along the channel or lane
		edge  *gridEdge
		which int // 0: chanA, 1: chanB, 2: lane
	}
	chans := map[int][]span{}
	lanes := map[int][]span{}
	// Column centres, before the gaps are known, in units of columns: enough to order segments.
	cx := func(col int) float64 { return float64(col) }
	for _, ge := range edges {
		f, t := ge.from, ge.to
		ge.lane = -1
		if ge.same {
			ge.chanA, ge.chanB = f.row, f.row
		} else if !ge.up {
			ge.chanA = f.row
			ge.chanB = t.row - 1
			if t.row-f.row > 1 {
				// down the gap beside the target's column, on the side the source is
				ge.lane = t.col - 1
				if f.col > t.col || t.col == 0 {
					ge.lane = t.col
				}
			}
		} else {
			ge.chanA = f.row - 1
			ge.chanB = t.row
			if f.row-t.row > 1 || f.row == t.row {
				ge.lane = t.col
				if f.col < t.col && t.col > 0 {
					ge.lane = t.col - 1
				}
			}
		}
		fromX, toX := cx(f.col), cx(t.col)
		laneX := float64(ge.lane) + 0.5
		if ge.lane < 0 {
			chans[ge.chanA] = append(chans[ge.chanA], span{math.Min(fromX, toX), math.Max(fromX, toX), ge, 0})
			continue
		}
		chans[ge.chanA] = append(chans[ge.chanA], span{math.Min(fromX, laneX), math.Max(fromX, laneX), ge, 0})
		chans[ge.chanB] = append(chans[ge.chanB], span{math.Min(laneX, toX), math.Max(laneX, toX), ge, 1})
		lo, hi := float64(min(ge.chanA, ge.chanB)), float64(max(ge.chanA, ge.chanB))
		lanes[ge.lane] = append(lanes[ge.lane], span{lo, hi, ge, 2})
	}
	// Tracks, shared: a box's arrows leave along one line in the channel below it and branch to each
	// target; the arrows into a box arrive along one line in the channel above it; a box's arrows down
	// one lane share it. Lines that overlap along a channel or lane take different tracks.
	// The arrows into one box that say the same — no words, as a component view's imports, or the same
	// words, as seven services that each "depend on" one registry — share their last stretch, one
	// arrowhead and one label. Each different saying arrives on a line of its own, with its own label.
	type key struct {
		kind  int // 0: out of a box, 1: into a box, 2: down a lane
		where int
		node  *gridNode
		words string // what the arrows into a box say, where they arrive together
	}
	keyName := func(k key) string { return k.node.n.ID + "\x00" + k.words }
	type run struct {
		k    key
		a, b float64
	}
	runs := map[key]*run{}
	var keys []key
	grow := func(k key, a, b float64) {
		r := runs[k]
		if r == nil {
			r = &run{k: k, a: a, b: b}
			runs[k] = r
			keys = append(keys, k)
			return
		}
		r.a, r.b = math.Min(r.a, a), math.Max(r.b, b)
	}
	keyOf := func(sp span) key {
		switch sp.which {
		case 0:
			if opts.separate {
				return key{0, sp.edge.chanA, sp.edge.from, sp.edge.e.From + "\x00" + sp.edge.e.To}
			}
			return key{0, sp.edge.chanA, sp.edge.from, ""}
		case 1:
			return key{1, sp.edge.chanB, sp.edge.to, sp.edge.label}
		}
		return key{2, sp.edge.lane, sp.edge.to, sp.edge.label} // one trunk down a lane for each saying
	}
	for c, ss := range chans {
		for _, sp := range ss {
			_ = c
			grow(keyOf(sp), sp.a, sp.b)
		}
	}
	for _, ss := range lanes {
		for _, sp := range ss {
			grow(keyOf(sp), sp.a, sp.b)
		}
	}
	trackOf := map[key]int{}
	chanTracks := map[int]int{}
	laneTracks := map[int]int{}
	byPlace := map[[2]int][]*run{} // [0, channel] or [1, lane]
	for _, k := range keys {
		place := [2]int{0, k.where}
		if k.kind == 2 {
			place = [2]int{1, k.where}
		}
		byPlace[place] = append(byPlace[place], runs[k])
	}
	for place, rs := range byPlace {
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].a != rs[j].a {
				return rs[i].a < rs[j].a
			}
			if rs[i].b != rs[j].b {
				return rs[i].b < rs[j].b
			}
			if rs[i].k.kind != rs[j].k.kind {
				return rs[i].k.kind < rs[j].k.kind
			}
			return keyName(rs[i].k) < keyName(rs[j].k)
		})
		// In a channel, the lines leaving the boxes above take the upper tracks and the lines arriving at
		// the boxes below the lower ones: a line's drop out of a box and another's drop into the box below
		// then never share a stretch, which would leave a reader unsure which way either runs.
		first := func(rs []*run, from int) int {
			var ends []float64
			for _, r := range rs {
				t := -1
				for k, end := range ends {
					if end < r.a-1e-9 {
						t = k
						break
					}
				}
				if t < 0 {
					t = len(ends)
					ends = append(ends, 0)
				}
				ends[t] = r.b + 0.0001
				trackOf[r.k] = from + t
			}
			return len(ends)
		}
		var outs, ins []*run
		for _, r := range rs {
			if r.k.kind == 1 {
				ins = append(ins, r)
			} else {
				outs = append(outs, r)
			}
		}
		n := first(outs, 0)
		n += first(ins, n)
		if place[0] == 0 {
			chanTracks[place[1]] = n
		} else {
			laneTracks[place[1]] = n
		}
	}
	for _, ss := range chans {
		for _, sp := range ss {
			if sp.which == 0 {
				sp.edge.trackA = trackOf[keyOf(sp)]
			} else {
				sp.edge.trackB = trackOf[keyOf(sp)]
			}
		}
	}
	for _, ss := range lanes {
		for _, sp := range ss {
			sp.edge.laneTrack = trackOf[keyOf(sp)]
		}
	}

	// The labels, beside the last stretch of their arrow, above its arrowhead — the one stretch an arrow
	// has to itself, with those into the same box — stacked when several arrive together. The channel
	// above a box is as tall as the labels arriving there need.
	chanLabel := map[int]float64{}
	stack := map[*gridNode]float64{}
	labelled := map[string]bool{} // a box and a saying whose one label is counted
	for _, ge := range edges {
		if ge.label != "" && !ge.up && !ge.same {
			if labelled[ge.to.n.ID+"\x00"+ge.label] {
				continue
			}
			labelled[ge.to.n.ID+"\x00"+ge.label] = true
			stack[ge.to] += ge.lh + 4
			chanLabel[ge.chanB] = math.Max(chanLabel[ge.chanB], stack[ge.to])
		}
	}

	// Sizes: each gap as wide as its tracks need.
	hasBoundary := len(inside) > 0
	// A lane keeps clear of a box's boundary: its tracks start past the boundary's inside.
	laneIn := 0.0
	if hasBoundary {
		laneIn = gridPad
	}
	gapW := func(l int) float64 {
		return math.Max(gridColGap, 2*laneIn+float64(laneTracks[l]+1)*gridTrack)
	}
	colX := make([]float64, cols)
	x := gridMargin
	if hasBoundary {
		x += gridPad
	}
	for c := 0; c < cols; c++ {
		colX[c] = x
		x += colW + gapW(c)
	}
	width := x - gapW(cols-1) + gridMargin
	if hasBoundary {
		width += gridPad
	}

	rowH := make([]float64, len(rows))
	for i, r := range rows {
		for _, g := range r {
			rowH[i] = math.Max(rowH[i], g.h)
		}
	}
	chanH := func(c int) float64 {
		h := math.Max(gridRowGap, float64(chanTracks[c]+1)*gridTrack)
		if lh := chanLabel[c]; lh > 0 {
			h = math.Max(h, float64(chanTracks[c])*gridTrack+lh+2*gridLabelGap)
		}
		return h
	}
	// Where the boundary starts and ends, in rows: around the rows holding inside boxes.
	firstIn, lastIn := -1, -1
	for i, r := range rows {
		for _, g := range r {
			if g.inside {
				if firstIn < 0 {
					firstIn = i
				}
				lastIn = i
			}
		}
	}
	rowY := make([]float64, len(rows))
	y := gridMargin
	for i := range rows {
		if hasBoundary && i == firstIn {
			y += gridTitle + gridPad
		}
		rowY[i] = y
		y += rowH[i]
		if hasBoundary && i == lastIn {
			y += gridPad
		}
		if i < len(rows)-1 {
			y += chanH(i)
		}
	}
	height := y + gridMargin

	for _, g := range order {
		// a row's boxes centred in their column, aligned at the top
		g.x = colX[g.col] + (colW-g.w)/2
		g.y = rowY[g.row]
	}
	// What leaves a box leaves together, from the middle of its edge. What arrives arrives together
	// too where arrows carry no words; where they do, each has its own port, spread along the edge in
	// the order of where it comes from, so its label stands on its own line.
	// An arrow back up, or along a row, leaves or enters on a port of its own beside the middle, so it
	// never runs on the line of those arriving at the top or leaving from the bottom: whatever leaves a
	// box upward leaves left of the middle, whatever enters from below enters right of it — so the one
	// leaving a box and the one entering the box above it, in the same column, never line up.
	const aside = 14.0
	for _, ge := range edges {
		ge.out.x = ge.from.x + ge.from.w/2
		ge.in.x = ge.to.x + ge.to.w/2
		if ge.up {
			ge.out.x -= aside
			ge.in.x += aside
		}
		if ge.same {
			ge.in.x += aside
		}
	}
	// Where each line keeps its own ports, the lines leaving a box spread along its edge too, in the
	// order of where each goes.
	if opts.separate {
		for _, g := range order {
			for _, ends := range [][]*gridEnd{g.downPorts, g.topPorts} {
				var outs []*gridEnd
				for _, e := range ends {
					if e == e.edge.out {
						outs = append(outs, e)
					}
				}
				sort.SliceStable(outs, func(i, j int) bool {
					a, b := outs[i].other, outs[j].other
					if a.col != b.col {
						return a.col < b.col
					}
					if a.row != b.row {
						return a.row < b.row
					}
					return a.n.ID < b.n.ID
				})
				k := float64(len(outs))
				if k < 2 {
					continue
				}
				use := math.Min(g.w-40, (k-1)*36)
				for i, e := range outs {
					e.x = g.x + g.w/2 - use/2 + use*float64(i)/(k-1)
				}
			}
		}
	}

	// Each saying arriving at a box has a port of its own along the edge, in the order of where its first
	// arrow comes from; its arrows all arrive there.
	for _, g := range order {
		for _, ends := range [][]*gridEnd{g.topPorts, g.downPorts} {
			var ins []*gridEnd
			for _, e := range ends {
				if e == e.edge.in {
					ins = append(ins, e)
				}
			}
			sort.SliceStable(ins, func(i, j int) bool {
				a, b := ins[i].other, ins[j].other
				if a.col != b.col {
					return a.col < b.col
				}
				if a.row != b.row {
					return a.row < b.row
				}
				return a.n.ID < b.n.ID
			})
			var sayings []string
			seen := map[string]bool{}
			for _, e := range ins {
				if !seen[e.edge.label] {
					seen[e.edge.label] = true
					sayings = append(sayings, e.edge.label)
				}
			}
			k := float64(len(sayings))
			if k < 2 {
				continue // one saying: at the middle, where every port starts
			}
			use := math.Min(g.w-40, (k-1)*44)
			at := map[string]float64{}
			for i, w := range sayings {
				at[w] = g.x + g.w/2 - use/2 + use*float64(i)/(k-1)
			}
			for _, e := range ins {
				e.x = at[e.edge.label]
			}
		}
	}

	// The channels' and lanes' coordinates: track 0 nearest the row above, or the lane's left.
	chanTop := func(c int) float64 { // the top of channel c, below row c
		bottom := rowY[c] + rowH[c]
		if hasBoundary && c == lastIn {
			bottom += gridPad
		}
		return bottom
	}
	trackY := func(c, t int) float64 {
		top := chanTop(c)
		h := chanH(c)
		n := float64(chanTracks[c])
		start := top + (h-(n-1)*gridTrack)/2
		if chanLabel[c] > 0 { // the tracks at the top, the labels below them, above the boxes
			start = top + gridTrack
		}
		return start + float64(t)*gridTrack
	}
	laneX := func(l, t int) float64 {
		left := colX[l] + colW
		if laneIn > 0 {
			return left + laneIn + gridTrack + float64(t)*gridTrack
		}
		w := gapW(l)
		n := float64(laneTracks[l])
		return left + (w-(n-1)*gridTrack)/2 + float64(t)*gridTrack
	}

	var placed []core.Rect
	for _, g := range order {
		placed = append(placed, core.Rect{X: g.x, Y: g.y, W: g.w, H: g.h})
	}
	// A box's drop to the channel below it would line up with the drops into the box under it — the same
	// column — and where one of those comes down from a higher track, the two would share a stretch: the
	// box's own drop moves aside, to a port nothing else uses.
	type drop struct {
		c int
		x float64
	}
	arriving := map[drop][]*gridEdge{}
	for _, ge := range edges {
		if !ge.up && !ge.same && ge.lane < 0 {
			k := drop{ge.chanA, math.Round(ge.in.x)}
			arriving[k] = append(arriving[k], ge)
		}
	}
	moved := map[*gridNode]bool{}
	for _, ge := range edges {
		f := ge.from
		if ge.up || moved[f] {
			continue
		}
		for _, o := range arriving[drop{f.row, math.Round(ge.out.x)}] {
			if o.from != f && o.trackA < ge.trackA {
				moved[f] = true
				break
			}
		}
	}
	// Aside to the left, twice as far: right of the middle is where arrows from below arrive, and the
	// box below leaves upward just left of it.
	for _, ge := range edges {
		if moved[ge.from] && !ge.up {
			ge.out.x -= 2 * aside
		}
	}

	var paths []core.Path
	below := map[*gridNode]float64{} // labels already stacked above each box
	saidAt := map[string]bool{}      // a box and a saying whose one label is drawn
	for _, ge := range edges {
		f, t := ge.from, ge.to
		var pts []core.Point
		if ge.same {
			ya := trackY(ge.chanA, ge.trackA)
			pts = append(pts, core.Point{X: ge.out.x, Y: f.y + f.h}, core.Point{X: ge.out.x, Y: ya},
				core.Point{X: ge.in.x, Y: ya}, core.Point{X: ge.in.x, Y: t.y + t.h})
		} else if !ge.up {
			sx, sy := ge.out.x, f.y+f.h
			tx, ty := ge.in.x, t.y
			ya := trackY(ge.chanA, ge.trackA)
			pts = append(pts, core.Point{X: sx, Y: sy}, core.Point{X: sx, Y: ya})
			if ge.lane < 0 {
				pts = append(pts, core.Point{X: tx, Y: ya})
			} else {
				lx := laneX(ge.lane, ge.laneTrack)
				yb := trackY(ge.chanB, ge.trackB)
				pts = append(pts, core.Point{X: lx, Y: ya}, core.Point{X: lx, Y: yb}, core.Point{X: tx, Y: yb})
			}
			pts = append(pts, core.Point{X: tx, Y: ty})
		} else {
			sx, sy := ge.out.x, f.y
			tx, ty := ge.in.x, t.y+t.h
			ya := trackY(ge.chanA, ge.trackA)
			pts = append(pts, core.Point{X: sx, Y: sy}, core.Point{X: sx, Y: ya})
			if ge.lane < 0 {
				pts = append(pts, core.Point{X: tx, Y: ya})
			} else {
				lx := laneX(ge.lane, ge.laneTrack)
				yb := trackY(ge.chanB, ge.trackB)
				pts = append(pts, core.Point{X: lx, Y: ya}, core.Point{X: lx, Y: yb}, core.Point{X: tx, Y: yb})
			}
			pts = append(pts, core.Point{X: tx, Y: ty})
		}
		pts = tidy(pts)
		curve, tip := headed(pts)
		p := core.Path{From: ge.e.From, To: ge.e.To, Curve: curve, Tip: &tip}
		// Arrows that arrive together carry their words once, on the stretch they share.
		said := t.n.ID + "\x00" + ge.label
		shown := ge.label != "" && (ge.up || ge.same || !saidAt[said])
		if shown && !ge.up && !ge.same {
			saidAt[said] = true
		}
		if shown {
			var at core.Point
			if !ge.up && !ge.same && len(pts) >= 2 {
				// on the last stretch, over the line on its own ground: stacked from one line below the
				// channel's last track, so labels arriving at one box never cover each other
				last := pts[len(pts)-2]
				base := trackY(ge.chanB, max(chanTracks[ge.chanB]-1, 0)) + gridLabelGap
				at = core.Point{X: last.X, Y: base + below[t] + ge.lh/2}
				below[t] += ge.lh + 4
			} else {
				at = labelPoint(pts, ge.lw, ge.lh, placed)
			}
			p.LabelAt = &at
			placed = append(placed, core.Rect{X: at.X - ge.lw/2, Y: at.Y - ge.lh/2, W: ge.lw, H: ge.lh})
		}
		paths = append(paths, p)
	}

	l := core.Layout{Width: width, Height: height}
	for _, g := range order {
		l.Boxes = append(l.Boxes, core.Box{ID: g.n.ID, Rect: core.Rect{X: g.x, Y: g.y, W: g.w, H: g.h}})
	}
	if hasBoundary {
		minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, g := range order {
			if g.inside {
				minX, minY = math.Min(minX, g.x), math.Min(minY, g.y)
				maxX, maxY = math.Max(maxX, g.x+g.w), math.Max(maxY, g.y+g.h)
			}
		}
		label := view.Name + " [Software System]"
		if view.Boundary != "" {
			label = view.Boundary
		}
		r := core.Rect{X: minX - gridPad, Y: minY - gridPad - gridTitle, W: maxX - minX + 2*gridPad, H: maxY - minY + 2*gridPad + gridTitle}
		l.Groups = append(l.Groups, core.Boundary{Name: view.Name, System: true, Label: label, Rect: r,
			LabelAt: boundaryLabel(r, label, paths)})
	}
	l.Paths = paths
	return l, true
}

// tidy drops repeated points and the corners that are not corners.
func tidy(pts []core.Point) []core.Point {
	var out []core.Point
	for _, p := range pts {
		if n := len(out); n > 0 && math.Abs(out[n-1].X-p.X) < 0.5 && math.Abs(out[n-1].Y-p.Y) < 0.5 {
			continue
		}
		if n := len(out); n > 1 && (aligned(out[n-2].X, out[n-1].X, p.X) || aligned(out[n-2].Y, out[n-1].Y, p.Y)) {
			out[n-1] = p
			continue
		}
		out = append(out, p)
	}
	return out
}

// gridRows puts the boxes in layers — callers above what they call — and wraps a layer too wide into
// rows. People are the first layer when there is a boundary, the systems outside it the last, and the
// parts everything uses a band above those.
func gridRows(order []*gridNode, edges []*gridEdge, boundary, fill bool) [][]*gridNode {
	// Layers by the longest path from a box nothing calls. A cycle is broken where it keeps the most
	// arrows pointing down (Eades, Lin and Smyth's ordering); the arrows against that order are drawn
	// back up, and do not set the layers.
	rank := downward(order, edges)
	callers := map[*gridNode][]*gridNode{}
	for _, e := range edges {
		if rank[e.from] < rank[e.to] {
			callers[e.to] = append(callers[e.to], e.from)
		}
	}
	layer := map[*gridNode]int{}
	var depth func(g *gridNode, seen map[*gridNode]bool) int
	depth = func(g *gridNode, seen map[*gridNode]bool) int {
		if l, ok := layer[g]; ok {
			return l
		}
		if seen[g] {
			return -1 // a cycle: this arrow is drawn back up
		}
		seen[g] = true
		l := 0
		for _, c := range callers[g] {
			if boundary && c.inside != g.inside {
				continue // inside a boundary, layers count from what is inside it
			}
			l = max(l, depth(c, seen)+1)
		}
		delete(seen, g)
		layer[g] = l
		return l
	}
	for _, g := range order {
		depth(g, map[*gridNode]bool{})
	}
	isPerson := func(g *gridNode) bool { return g.n.Kind == core.Actor }
	joined := map[*gridNode]bool{}
	for _, e := range edges {
		joined[e.from], joined[e.to] = true, true
	}
	// The band at the foot: the parts whose arrows are said on their box, and those with no arrow drawn —
	// inside a boundary, where they would otherwise take a place in the flow.
	band := func(g *gridNode) bool {
		return g.n.UsedBy > 0 || g.n.UsesMany > 0 || (boundary && g.inside && !joined[g] && len(edges) > 0)
	}
	// Inside boxes start below the people; the outside systems go below everything inside.
	maxIn := 0
	for _, g := range order {
		if boundary {
			if isPerson(g) {
				layer[g] = 0
				continue
			}
			if g.inside {
				layer[g]++ // below the people, all together
			}
		}
		if !band(g) {
			maxIn = max(maxIn, layer[g])
		}
	}
	var hasBand bool
	for _, g := range order {
		if band(g) {
			layer[g] = maxIn + 1
			hasBand = true
		}
	}
	last := maxIn
	if hasBand {
		last++
	}
	if boundary {
		for _, g := range order {
			if !g.inside && !isPerson(g) {
				layer[g] = last + 1
			}
		}
	}
	nLayers := 0
	for _, g := range order {
		nLayers = max(nLayers, layer[g]+1)
	}
	layers := make([][]*gridNode, nLayers)
	for _, g := range order {
		layers[layer[g]] = append(layers[layer[g]], g)
	}

	// The widest a row may be: so that the diagram comes out a little wider than tall, like a page —
	// from the boxes' own size, since short boxes make short rows.
	n := len(order)
	cellW, cellH := 0.0, 0.0
	for _, g := range order {
		cellW = math.Max(cellW, g.w)
		cellH += g.h
	}
	cellW += gridColGap
	cellH = cellH/float64(n) + gridRowGap
	widest := max(3, int(math.Ceil(math.Sqrt(float64(n)*idealAspect*cellH/cellW))))
	if fill {
		var all []*gridNode
		for _, ly := range layers {
			all = append(all, ly...)
		}
		layers = [][]*gridNode{all}
	}
	var rows [][]*gridNode
	for _, ly := range layers {
		if len(ly) == 0 {
			continue
		}
		for len(ly) > widest {
			rows = append(rows, ly[:widest])
			ly = ly[widest:]
		}
		rows = append(rows, ly)
	}
	for i, r := range rows {
		for _, g := range r {
			g.row = i
		}
	}
	return rows
}

// placeColumns gives each row's boxes their columns: each as near as it can be to the average column of
// what it is joined to in the rows above, in that order; then, upward, to what it calls below. A few
// sweeps settle it. Ties go by ID, so the same view is laid out the same way (AC-7).
func placeColumns(rows [][]*gridNode, edges []*gridEdge) {
	widest := 0
	for _, r := range rows {
		widest = max(widest, len(r))
	}
	up, down := map[*gridNode][]*gridNode{}, map[*gridNode][]*gridNode{}
	for _, e := range edges {
		if e.from.row < e.to.row {
			up[e.to] = append(up[e.to], e.from)
			down[e.from] = append(down[e.from], e.to)
		} else if e.from.row > e.to.row {
			up[e.from] = append(up[e.from], e.to)
			down[e.to] = append(down[e.to], e.from)
		}
	}
	// A start: each row centred, in model order — the order the model was sorted in.
	for _, r := range rows {
		off := (widest - len(r)) / 2
		for i, g := range r {
			g.col = off + i
		}
	}
	want := func(g *gridNode, by []*gridNode) (float64, bool) {
		if len(by) == 0 {
			return 0, false
		}
		s := 0.0
		for _, o := range by {
			s += float64(o.col)
		}
		return s / float64(len(by)), true
	}
	settle := func(r []*gridNode, neighbours map[*gridNode][]*gridNode) {
		pos := map[*gridNode]float64{}
		for _, g := range r {
			if w, ok := want(g, neighbours[g]); ok {
				pos[g] = w
			} else {
				pos[g] = float64(g.col)
			}
		}
		sort.SliceStable(r, func(i, j int) bool {
			if pos[r[i]] != pos[r[j]] {
				return pos[r[i]] < pos[r[j]]
			}
			return r[i].n.ID < r[j].n.ID
		})
		// Each to the column nearest where it wants to be, in order, none before the last one's next;
		// then, from the right, none past the grid.
		next := 0
		for _, g := range r {
			c := int(math.Round(pos[g]))
			if c < next {
				c = next
			}
			g.col = c
			next = c + 1
		}
		limit := widest - 1
		for i := len(r) - 1; i >= 0; i-- {
			if r[i].col > limit {
				r[i].col = limit
			}
			limit = r[i].col - 1
		}
	}
	for sweep := 0; sweep < 4; sweep++ {
		for i := 1; i < len(rows); i++ {
			settle(rows[i], up)
		}
		for i := len(rows) - 2; i >= 0; i-- {
			settle(rows[i], down)
		}
	}
	for i := 1; i < len(rows); i++ {
		settle(rows[i], up)
	}
}

// downward orders the boxes so that as many arrows as possible point from earlier to later: sinks go
// last, sources first, and otherwise the box with the most arrows out over in goes next (Eades, Lin and
// Smyth). Ties by ID: the same view, the same order (AC-7).
func downward(order []*gridNode, edges []*gridEdge) map[*gridNode]int {
	left := map[*gridNode]bool{}
	for _, g := range order {
		left[g] = true
	}
	outs, ins := map[*gridNode]int{}, map[*gridNode]int{}
	count := func() {
		clear(outs)
		clear(ins)
		for _, e := range edges {
			if left[e.from] && left[e.to] {
				outs[e.from]++
				ins[e.to]++
			}
		}
	}
	var first, last []*gridNode
	byID := func(gs []*gridNode) []*gridNode {
		sort.SliceStable(gs, func(i, j int) bool { return gs[i].n.ID < gs[j].n.ID })
		return gs
	}
	for len(left) > 0 {
		count()
		var sinks, sources []*gridNode
		for _, g := range order {
			if !left[g] {
				continue
			}
			if outs[g] == 0 {
				sinks = append(sinks, g)
			} else if ins[g] == 0 {
				sources = append(sources, g)
			}
		}
		if len(sinks) > 0 {
			for _, g := range byID(sinks) {
				last = append([]*gridNode{g}, last...)
				delete(left, g)
			}
			continue
		}
		if len(sources) > 0 {
			for _, g := range byID(sources) {
				first = append(first, g)
				delete(left, g)
			}
			continue
		}
		var best *gridNode
		for _, g := range order {
			if left[g] && (best == nil || outs[g]-ins[g] > outs[best]-ins[best] || (outs[g]-ins[g] == outs[best]-ins[best] && g.n.ID < best.n.ID)) {
				best = g
			}
		}
		first = append(first, best)
		delete(left, best)
	}
	rank := map[*gridNode]int{}
	for i, g := range append(first, last...) {
		rank[g] = i
	}
	return rank
}

// boundaryLabel is where a boundary's name goes: in the first corner no arrow crosses — top left, top
// right, then the bottom's — as C4's tools put it in a corner, out of the way of what enters.
func boundaryLabel(r core.Rect, label string, paths []core.Path) core.Point {
	w := float64(len([]rune(label)))*6.2 + 8
	h := 16.0
	corners := []core.Point{
		{X: r.X + 12 + w/2, Y: r.Y + gridTitle/2 + 4},
		{X: r.X + r.W - 12 - w/2, Y: r.Y + gridTitle/2 + 4},
		{X: r.X + 12 + w/2, Y: r.Y + r.H - 12},
		{X: r.X + r.W - 12 - w/2, Y: r.Y + r.H - 12},
	}
	for _, c := range corners {
		box := core.Rect{X: c.X - w/2, Y: c.Y - h/2, W: w, H: h}
		if !crossed(box, paths) {
			return c
		}
	}
	return corners[0]
}

// crossed reports whether any path's line runs through a rectangle.
func crossed(r core.Rect, paths []core.Path) bool {
	for _, p := range paths {
		for i := 0; i+1 < len(p.Curve); i++ {
			a, b := p.Curve[i], p.Curve[i+1]
			if math.Max(a.X, b.X) >= r.X && math.Min(a.X, b.X) <= r.X+r.W && math.Max(a.Y, b.Y) >= r.Y && math.Min(a.Y, b.Y) <= r.Y+r.H {
				return true
			}
		}
	}
	return false
}
