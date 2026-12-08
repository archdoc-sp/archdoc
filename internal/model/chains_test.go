package model

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// touch is one step of a hand-made flow: a table read or written, a job queued, a route called, a class.
type touch struct{ kind, name, call string }

func flowOf(entry string, steps ...touch) core.Flow {
	f := core.Flow{Entry: entry, Participants: []core.Participant{{ID: "H", Name: "Handler", Kind: "class"}}}
	for i, s := range steps {
		id := fmt.Sprintf("p%d", i)
		p := core.Participant{ID: id, Name: s.name, Kind: s.kind}
		if s.kind == "job" || s.kind == "route" {
			p.Element = s.name
		}
		f.Participants = append(f.Participants, p)
		f.Steps = append(f.Steps, core.Step{From: "H", To: id, Call: s.call})
	}
	return f
}

// The chains of a shop, joined by how data moves:
//
//   - placing, listing and cancelling orders write or read the orders table: one chain, named by placing
//     an order, which reaches most; its page joins it, through the routes it calls; the shipping job,
//     queued from there only and background work alone, joins it although it writes a table of its own;
//   - the receipt job is queued from two places, so it is a chain of its own that both set off;
//   - the admin route that runs four jobs dispatches them, and none joins it;
//   - users, which nearly everything touches, joins nothing;
//   - the health check is followed and calls nothing: alone. A job making one call is not, nor a command
//     archdoc did not follow.
func TestChainsFollowHowDataMoves(t *testing.T) {
	m := core.Model{}
	add := func(id, kind, path string, steps ...touch) {
		m.Entries = append(m.Entries, core.Entry{ID: id, Kind: kind, Path: path})
		if steps != nil {
			m.Flows = append(m.Flows, flowOf(id, steps...))
		}
	}
	users := touch{"table", "users", "reads"}
	add("route:POST /orders", "http", "/orders", users, touch{"table", "orders", "writes"}, touch{"table", "order_lines", "writes"},
		touch{"job", "job:ship", "queues"}, touch{"job", "job:receipt", "queues"})
	add("route:GET /orders", "http", "/orders", users, touch{"table", "orders", "reads"})
	add("route:DELETE /orders/:id", "http", "/orders/:id", users, touch{"table", "order_lines", "deletes"}, touch{"table", "orders", "deletes"})
	add("route:POST /refunds", "http", "/refunds", users, touch{"table", "refunds", "writes"}, touch{"job", "job:receipt", "queues"})
	add("job:ship", "job", "ship", touch{"table", "shipments", "writes"})
	add("job:receipt", "job", "receipt", touch{"class", "Mailer", "send"})
	add("route:PUT /jobs/:name", "http", "/jobs/:name",
		touch{"job", "job:a", "queues"}, touch{"job", "job:b", "queues"}, touch{"job", "job:c", "queues"}, touch{"job", "job:d", "queues"})
	for _, j := range []string{"a", "b", "c", "d"} {
		add("job:"+j, "job", j, touch{"class", "Worker", "run"})
	}
	add("page:/orders", "page", "/orders", touch{"route", "route:GET /orders", "GET"}, touch{"route", "route:POST /orders", "POST"})
	add("route:GET /health", "http", "/health", []touch{}...)
	add("command:export", "command", "export")
	m.Flows = append(m.Flows, core.Flow{Entry: "route:GET /health"})

	chains(&m)
	var got []string
	for _, c := range m.Chains {
		line := c.ID + " = " + strings.Join(c.Members, ", ")
		if len(c.Why) > 0 {
			line += " | why: " + strings.Join(c.Why, "; ")
		}
		if len(c.Writes) > 0 {
			line += " | writes " + strings.Join(c.Writes, ", ")
		}
		if len(c.SetsOff) > 0 {
			line += " | sets off " + strings.Join(c.SetsOff, ", ")
		}
		if c.Last != "" {
			line += " | ends " + c.Last
		}
		if c.Alone {
			line += " | alone"
		}
		got = append(got, line)
	}
	want := []string{
		"chain:route:POST /orders = route:POST /orders, job:ship, page:/orders, route:DELETE /orders/:id, route:GET /orders" +
			" | why: its pages call their routes; queues ship; writes orders; writes shipments" +
			" | writes order_lines, orders, shipments | sets off job:receipt | ends ship, receipt",
		"chain:command:export = command:export",
		"chain:job:a = job:a | ends Worker.run",
		"chain:job:b = job:b | ends Worker.run",
		"chain:job:c = job:c | ends Worker.run",
		"chain:job:d = job:d | ends Worker.run",
		"chain:job:receipt = job:receipt | ends Mailer.send",
		"chain:route:GET /health = route:GET /health | alone",
		"chain:route:POST /refunds = route:POST /refunds | why: writes refunds | writes refunds | sets off job:receipt | ends receipt",
		"chain:route:PUT /jobs/:name = route:PUT /jobs/:name | sets off job:a, job:b, job:c, job:d | ends c, d",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("chains\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// A table the schema hangs from is shared too, however few entry points touch it: the users every
// other table points at would otherwise join signing in with all who write to a user.
func TestATableTheSchemaHangsFromJoinsNothing(t *testing.T) {
	m := core.Model{}
	ref := func(name string) core.Node {
		return core.Node{ID: "table:" + name, Name: name, Kind: core.Table, Columns: []core.Column{{Name: "user_id", References: "table:users"}}}
	}
	m.Nodes = []core.Node{{ID: "table:users", Name: "users", Kind: core.Table}, ref("orders"), ref("carts"), ref("reviews"), ref("addresses")}
	for i := range 20 { // many entry points, few of them touching users
		id := fmt.Sprintf("route:GET /things/%d", i)
		m.Entries = append(m.Entries, core.Entry{ID: id, Kind: "http", Path: fmt.Sprintf("/things/%d", i)})
	}
	add := func(id, path string, steps ...touch) {
		m.Entries = append(m.Entries, core.Entry{ID: id, Kind: "http", Path: path})
		m.Flows = append(m.Flows, flowOf(id, steps...))
	}
	add("route:POST /signin", "/signin", touch{"table", "users", "writes"})
	add("route:PUT /me/name", "/me/name", touch{"table", "users", "writes"})
	add("route:POST /reviews", "/reviews", touch{"table", "users", "writes"}, touch{"table", "reviews", "writes"})
	chains(&m)
	of := map[string]string{}
	for _, c := range m.Chains {
		for _, x := range c.Members {
			of[x] = c.ID
		}
	}
	if of["route:POST /signin"] == of["route:PUT /me/name"] {
		t.Errorf("signing in and renaming joined through users, which four of the five tables reference: %v", of)
	}
	if of["route:POST /reviews"] != "chain:route:POST /reviews" {
		t.Errorf("a review is keyed by reviews, not users: %v", of)
	}
}

// The box office's chains: a refund under an order's path is the refund's, by the table its path names
// last; buying is told from the hold a page asks for, not the payment webhook that writes more; and the
// seed command, which writes what the organisers' list reads, keeps to itself.
func TestChainsByLastNameAPersonsStartAndCommandsApart(t *testing.T) {
	m := core.Model{}
	add := func(id, kind, path string, steps ...touch) {
		m.Entries = append(m.Entries, core.Entry{ID: id, Kind: kind, Path: path})
		if steps != nil {
			m.Flows = append(m.Flows, flowOf(id, steps...))
		}
	}
	add("route:POST /orders", "http", "/orders", touch{"table", "orders", "writes"})
	add("route:POST /payments/webhook", "http", "/payments/webhook", touch{"table", "orders", "updates"}, touch{"job", "job:issue", "queues"})
	add("job:issue", "job", "issue", touch{"table", "tickets", "writes"})
	add("route:POST /orders/:id/refund", "http", "/orders/:id/refund",
		touch{"table", "refunds", "writes"}, touch{"table", "orders", "updates"}, touch{"job", "job:refunded", "queues"})
	add("job:refunded", "job", "refunded", touch{"class", "Mailer", "send"})
	add("page:/events/[id]", "page", "/events/[id]", touch{"route", "route:POST /orders", "POST"})
	add("command:seed", "command", "seed", touch{"table", "organisers", "writes"}, touch{"table", "events", "writes"})
	add("route:GET /organisers", "http", "/organisers", touch{"table", "organisers", "reads"})

	chains(&m)
	got := map[string]string{}
	for _, c := range m.Chains {
		got[c.Main] = strings.Join(c.Members[1:], ", ")
	}
	want := map[string]string{
		"route:POST /orders":            "job:issue, page:/events/[id], route:POST /payments/webhook",
		"route:POST /orders/:id/refund": "job:refunded",
		"command:seed":                  "",
		"route:GET /organisers":         "",
	}
	if len(got) != len(want) {
		t.Errorf("chains %v, want %v", got, want)
	}
	for main, ms := range want {
		if g, ok := got[main]; !ok || g != ms {
			t.Errorf("chain told from %s: %q (present %v), want %q", main, g, ok, ms)
		}
	}
}
