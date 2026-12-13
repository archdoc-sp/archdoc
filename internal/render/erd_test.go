package render

import (
	"context"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// shop is a schema with every kind of relationship: orders to events, mandatory (one to many); orders to
// coupons, optional; refunds to orders, unique (one to one); profiles sharing users' key (one to one);
// and a relation an ORM declares without a column, which says no kind.
func erdShop() core.Model {
	at := func(line int) core.Provenance { return core.Provenance{File: "db.sql", Line: line} }
	tbl := func(id string, cols ...core.Column) core.Node {
		return core.Node{ID: "tbl:" + id, Name: id, Kind: core.Table, Parent: "app:api", Evidence: core.Declared, Columns: cols, Prov: at(1)}
	}
	pk := core.Column{Name: "id", Type: "uuid", Primary: true}
	m := core.Model{Name: "shop", Nodes: []core.Node{
		{ID: "app:api", Name: "api", Kind: core.Application, Evidence: core.Declared},
		tbl("events", pk),
		tbl("coupons", pk),
		tbl("users", pk),
		tbl("orders", pk, core.Column{Name: "event_id", References: "tbl:events"}, core.Column{Name: "coupon_id", References: "tbl:coupons", Nullable: true}),
		tbl("refunds", pk, core.Column{Name: "order_id", References: "tbl:orders", Unique: true}),
		tbl("profiles", core.Column{Name: "user_id", Primary: true, References: "tbl:users"}),
		tbl("tags", pk),
	}}
	for _, e := range [][3]string{{"orders", "events", "references"}, {"orders", "coupons", "references"}, {"refunds", "orders", "references"},
		{"profiles", "users", "references"}, {"tags", "events", "relates to"}} {
		m.Edges = append(m.Edges, core.Edge{From: "tbl:" + e[0], To: "tbl:" + e[1], Label: e[2], Prov: []core.Provenance{at(9)}})
	}
	return m.Normalise()
}

// Each line's kind, at both ends, is read from its key: never guessed where there is no key.
func TestRelationshipsAreReadFromTheirKeys(t *testing.T) {
	view := dataView(erdShop(), "app:api").Model
	got := map[string]string{}
	for _, r := range RelationsOf(view) {
		got[strings.TrimPrefix(r.From, "tbl:")+">"+strings.TrimPrefix(r.To, "tbl:")] = r.FromEnd + " " + r.ToEnd + " " + strings.Join(r.Columns, ",")
	}
	for pair, want := range map[string]string{
		"orders>events":  "zero-many one event_id",       // every order has its event; an event, any orders
		"orders>coupons": "zero-many zero-one coupon_id", // the key may be empty
		"refunds>orders": "zero-one one order_id",        // unique: a refund per order, at most
		"profiles>users": "zero-one one user_id",         // its one primary key: one profile per user
		"tags>events":    "  ",                           // no column: no kind
	} {
		if got[pair] != want {
			t.Errorf("%s: %q, want %q", pair, got[pair], want)
		}
	}
}

// The tables are laid out on the grid with what a key points at above what points at it, or in its
// row — never below; each line carries its column and its kind at both ends, in the downloaded drawing too.
func TestTheTablesStandUnderWhatTheyPointAt(t *testing.T) {
	view := dataView(erdShop(), "app:api").Model
	l, err := Layout(context.Background(), view, true)
	if err != nil {
		t.Fatal(err)
	}
	if l.Version != LayoutVersion {
		t.Fatalf("not the grid's layout: version %d", l.Version)
	}
	y := map[string]float64{}
	for _, b := range l.Boxes {
		y[b.ID] = b.Rect.Y
	}
	for _, pair := range [][2]string{{"orders", "events"}, {"refunds", "orders"}, {"profiles", "users"}} {
		if y["tbl:"+pair[0]] < y["tbl:"+pair[1]] {
			t.Errorf("%s is above %s, which it points at", pair[0], pair[1])
		}
	}
	for _, p := range l.Paths {
		if !strings.HasPrefix(p.From, "tbl:") || p.From == p.To {
			t.Errorf("a line %s → %s", p.From, p.To)
		}
	}
	svg := SVG(view, l)
	for _, want := range []string{`marker-start="url(#erd-one)" marker-end="url(#erd-zero-many)"`, `marker-start="url(#erd-zero-one)"`, `marker-end="url(#erd-zero-one)"`, ">event_id<"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the drawing lacks %s", want)
		}
	}
	if strings.Contains(svg, `marker-end="url(#arrow)"`) {
		t.Error("a table's line ends in an arrowhead")
	}
}

// A long chain of keys folds into a few rows instead of standing as a column, a table a row.
func TestALongChainOfKeysFolds(t *testing.T) {
	m := core.Model{Name: "chain", Nodes: []core.Node{{ID: "app:api", Name: "api", Kind: core.Application, Evidence: core.Declared}}}
	names := []string{"a", "b", "c", "d", "e", "f", "g"}
	for i, name := range names {
		cols := []core.Column{{Name: "id", Type: "uuid", Primary: true}, {Name: "name", Type: "text"}, {Name: "created_at", Type: "timestamptz"}}
		if i > 0 {
			cols = append(cols, core.Column{Name: names[i-1] + "_id", References: "tbl:" + names[i-1]})
			m.Edges = append(m.Edges, core.Edge{From: "tbl:" + name, To: "tbl:" + names[i-1], Label: "references", Prov: []core.Provenance{{File: "db.sql", Line: i}}})
		}
		m.Nodes = append(m.Nodes, core.Node{ID: "tbl:" + name, Name: name, Kind: core.Table, Parent: "app:api", Evidence: core.Declared, Columns: cols, Prov: core.Provenance{File: "db.sql", Line: i}})
	}
	l, err := Layout(context.Background(), dataView(m.Normalise(), "app:api").Model, true)
	if err != nil {
		t.Fatal(err)
	}
	rows := map[float64]bool{}
	y := map[string]float64{}
	for _, b := range l.Boxes {
		rows[b.Rect.Y], y[b.ID] = true, b.Rect.Y
	}
	if len(rows) >= len(names) {
		t.Errorf("seven tables in %d rows", len(rows))
	}
	for i := 1; i < len(names); i++ {
		if y["tbl:"+names[i]] < y["tbl:"+names[i-1]] {
			t.Errorf("%s stands above %s, which it points at", names[i], names[i-1])
		}
	}
}
