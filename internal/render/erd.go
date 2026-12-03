package render

import (
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The tables, as an entity-relationship diagram: each foreign key a line between two tables, its kind
// drawn at both ends in crow's-foot notation — read from the keys themselves, never guessed. The table a
// key points at stands above the tables that point at it, so a reader starts from what everything hangs
// off; each line carries its column's name.
//
// The table pointed at: exactly one (‖), or zero or one (o|) when the key may be null. The table pointing:
// zero or many (o<), or zero or one (o|) when the key is unique — or is its table's one primary key — so
// each row there has at most one partner: one-to-one. A relationship an ORM declares without a column
// has no key to read, and so no kind: a plain line.

// The ends of a relationship.
const (
	EndOne      = "one"       // exactly one
	EndZeroOne  = "zero-one"  // zero or one
	EndZeroMany = "zero-many" // zero or many
)

// Relation is one line between two tables: From holds the key, To is what it points at.
type Relation struct {
	From    string   `json:"from"`
	To      string   `json:"to"`
	Columns []string `json:"columns,omitempty"`
	// The end at From (the table holding the key) and at To. Empty where no column says.
	FromEnd string `json:"from_end,omitempty"`
	ToEnd   string `json:"to_end,omitempty"`
}

// RelationsOf is every relationship of a data view, in its edges' order.
func RelationsOf(view core.Model) []Relation {
	nodes := map[string]core.Node{}
	for _, n := range view.Nodes {
		nodes[n.ID] = n
	}
	var out []Relation
	for _, e := range view.Edges {
		from, ok1 := nodes[e.From]
		_, ok2 := nodes[e.To]
		if !ok1 || !ok2 || from.Kind != core.Table {
			continue
		}
		out = append(out, relationOf(from, e.To))
	}
	return out
}

func relationOf(from core.Node, to string) Relation {
	r := Relation{From: from.ID, To: to}
	primaries := 0
	for _, c := range from.Columns {
		if c.Primary {
			primaries++
		}
	}
	optional, oneToOne := true, false
	for _, c := range from.Columns {
		if c.References != to {
			continue
		}
		r.Columns = append(r.Columns, c.Name)
		optional = optional && c.Nullable
		if c.Unique || (c.Primary && primaries == 1) {
			oneToOne = true
		}
	}
	if len(r.Columns) == 0 {
		return r // a relation without a column: no kind to read
	}
	r.FromEnd, r.ToEnd = EndZeroMany, EndOne
	if oneToOne {
		r.FromEnd = EndZeroOne
	}
	if optional {
		r.ToEnd = EndZeroOne
	}
	return r
}

// keyed is a data view's edges as lines: one per pair of tables, labelled with the columns that hold
// the key — what the line is, said on it.
func keyed(view core.Model) core.Model {
	nodes := map[string]core.Node{}
	for _, n := range view.Nodes {
		nodes[n.ID] = n
	}
	seen := map[[2]string]int{}
	var edges []core.Edge
	for _, e := range view.Edges {
		k := [2]string{e.From, e.To}
		if i, ok := seen[k]; ok {
			edges[i].Prov = append(edges[i].Prov, e.Prov...)
			continue
		}
		seen[k] = len(edges)
		e.Label, e.LabelProv = "", core.Provenance{}
		if from, ok := nodes[e.From]; ok {
			e.Label = strings.Join(relationOf(from, e.To).Columns, ", ")
		}
		edges = append(edges, e)
	}
	view.Edges = edges
	return view
}

// dataGrid lays a data view out on the grid with the table a key points at above the tables pointing
// at it: placed as if each line ran from the table pointed at, then given back its own direction. Each
// line keeps its own ports at both ends, since each end carries its own kind. A long chain of keys —
// Box Office's organisers, events, ticket types, orders, tickets, check-ins — would stand as a tall
// column, a table a row; so the rows are also tried filled in that order — what a key points at above
// what points at it, or in its row, never below — and the shape nearer a page's is kept.
func dataGrid(view core.Model, group bool) (core.Layout, bool) {
	turned := view
	turned.Edges = make([]core.Edge, len(view.Edges))
	for i, e := range view.Edges {
		e.From, e.To = e.To, e.From
		turned.Edges[i] = e
	}
	l, ok := gridPlaceWith(turned, group, gridOpts{separate: true})
	if !ok {
		return l, false
	}
	if filled, ok := gridPlaceWith(turned, group, gridOpts{separate: true, fill: true}); ok && distance(aspect(filled)) < distance(aspect(l)) {
		l = filled
	}
	for i, p := range l.Paths {
		l.Paths[i].From, l.Paths[i].To = p.To, p.From // the route runs from the table pointed at
	}
	return l, true
}

// erdMarkers are the crow's-foot ends, as SVG markers, each drawn with its tip at the table's edge.
const erdMarkers = `<marker id="erd-one" viewBox="0 0 22 12" refX="22" refY="6" markerUnits="userSpaceOnUse" markerWidth="22" markerHeight="12" orient="auto-start-reverse"><path d="M12 1V11M17 1V11M0 6H22" stroke="#707070" stroke-width="1.3" fill="none"/></marker>` +
	`<marker id="erd-zero-one" viewBox="0 0 22 12" refX="22" refY="6" markerUnits="userSpaceOnUse" markerWidth="22" markerHeight="12" orient="auto-start-reverse"><path d="M10 6H22M17 1V11" stroke="#707070" stroke-width="1.3" fill="none"/><circle cx="6" cy="6" r="3.4" fill="#ffffff" stroke="#707070" stroke-width="1.3"/></marker>` +
	`<marker id="erd-zero-many" viewBox="0 0 22 12" refX="22" refY="6" markerUnits="userSpaceOnUse" markerWidth="22" markerHeight="12" orient="auto-start-reverse"><path d="M10 6H22M12 6L22 1M12 6L22 11" stroke="#707070" stroke-width="1.3" fill="none"/><circle cx="6" cy="6" r="3.4" fill="#ffffff" stroke="#707070" stroke-width="1.3"/></marker>`

// isTables is a view of tables alone: an entity-relationship diagram.
func isTables(view core.Model) bool {
	if len(view.Nodes) == 0 || len(view.Stages) > 0 {
		return false
	}
	for _, n := range view.Nodes {
		if n.Kind != core.Table {
			return false
		}
	}
	return true
}
