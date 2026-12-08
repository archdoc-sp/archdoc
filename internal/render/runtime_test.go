package render

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

func code(file string, line int) core.Provenance { return core.Provenance{File: file, Line: line} }

// A shop: a page that calls the order route; the route writes orders and queues a job that writes
// shipments; a report route that only reads; a nightly job nothing queues.
func shop() core.Model {
	m := fixture()
	m.Nodes = append(m.Nodes,
		core.Node{ID: "tbl:orders", Name: "orders", Kind: core.Table, Parent: "svc:api", Prov: code("db/1.sql", 1),
			Columns: []core.Column{{Name: "id", Primary: true}, {Name: "customer_id", References: "tbl:customers"}, {Name: "total"}}},
		core.Node{ID: "tbl:customers", Name: "customers", Kind: core.Table, Parent: "svc:api", Prov: code("db/1.sql", 9)},
		core.Node{ID: "tbl:shipments", Name: "shipments", Kind: core.Table, Parent: "svc:api", Prov: code("db/1.sql", 20)},
		core.Node{ID: "cmp:api/shared", Name: "shared", Kind: core.Component, Parent: "svc:api", Prov: code("api/shared/a.ts", 1)},
		core.Node{ID: "cmp:db/shared", Name: "shared", Kind: core.Component, Parent: "svc:db", Prov: code("db/shared/a.ts", 1)},
	)
	m.Entries = []core.Entry{
		{ID: "page:web /checkout", Kind: "page", Path: "/checkout", Container: "svc:api", Prov: code("web/checkout.tsx", 1)},
		{ID: "route:api POST /orders", Kind: "http", Method: "POST", Path: "/orders", Handler: "Orders.place", Container: "svc:api", Prov: code("api/orders.ts", 3)},
		{ID: "route:api GET /report", Kind: "http", Method: "GET", Path: "/report", Handler: "Report.get", Container: "svc:api", Prov: code("api/report.ts", 3)},
		{ID: "job:api ship", Kind: "job", Path: "ship", Container: "svc:api", Prov: code("api/ship.ts", 1)},
		{ID: "job:api nightly", Kind: "job", Path: "nightly", PathNote: "scheduled: every day at 02:00", Container: "svc:api", Prov: code("api/nightly.ts", 1)},
	}
	route := core.Participant{ID: "route:api POST /orders", Name: "POST /orders", Kind: "route", Element: "route:api POST /orders"}
	orders := core.Participant{ID: "table:orders", Name: "orders", Kind: "table", Element: "tbl:orders"}
	customers := core.Participant{ID: "table:customers", Name: "customers", Kind: "table", Element: "tbl:customers"}
	shipments := core.Participant{ID: "table:shipments", Name: "shipments", Kind: "table", Element: "tbl:shipments"}
	ship := core.Participant{ID: "job:ship", Name: "ship", Kind: "job", Element: "job:api ship"}
	cls := func(n string) core.Participant { return core.Participant{ID: n, Name: n, Kind: "class"} }
	m.Flows = []core.Flow{
		{Entry: "page:web /checkout", Participants: []core.Participant{cls("Checkout"), route},
			Steps: []core.Step{{From: "Checkout", To: route.ID, Call: "placeOrder", Prov: code("web/checkout.tsx", 9)}}},
		{Entry: "route:api POST /orders", Participants: []core.Participant{cls("Orders"), orders, customers, ship},
			Steps: []core.Step{
				{From: "Orders", To: "table:customers", Call: "reads", Prov: code("api/orders.ts", 5)},
				{From: "Orders", To: "table:orders", Call: "writes", Prov: code("api/orders.ts", 6)},
				{From: "Orders", To: "job:ship", Call: "queues", Prov: code("api/orders.ts", 7)},
			}},
		{Entry: "route:api GET /report", Participants: []core.Participant{cls("Report"), orders},
			Steps: []core.Step{{From: "Report", To: "table:orders", Call: "reads", Prov: code("api/report.ts", 5)}}},
		{Entry: "job:api ship", Participants: []core.Participant{cls("Ship"), shipments},
			Steps: []core.Step{{From: "Ship", To: "table:shipments", Call: "writes", Prov: code("api/ship.ts", 4)}}},
		{Entry: "job:api nightly", Participants: []core.Participant{cls("Nightly"), customers},
			Steps: []core.Step{{From: "Nightly", To: "table:customers", Call: "updates", Prov: code("api/nightly.ts", 4)}}},
	}
	return m
}

// A route that queues a job is told whole — the job inside it, never as a start of its own — and a
// route a page calls is started by a person.
func TestRuntimeViewTellsAFlowWithItsBackground(t *testing.T) {
	out := Arc42(shop(), fixtureFacts(), Sections(), meta(), nil)["06-runtime-view.generated.md"]

	for _, want := range []string{
		"### 6.1 POST /orders",
		"**Started by** a person, from `/checkout`.",
		"**While the caller waits, it** writes `orders`, reads `customers`, queues `ship`.",
		"**Then in the background**, each job as it is queued:\n  - `ship` writes `shipments`.",
		"**In all** it writes 2 tables, reads 1 more and sets off 1 job.",
		"In the background: the job ship, as a sequence",
		" The job nightly\n",
		"**Started by** a schedule — every day at 02:00.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the runtime view does not say %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, " The job ship\n") {
		t.Error("a job another flow queues is told as a start of its own")
	}
}

// The order the flows are told in is the stated rule: what adds the most comes first, and a flow
// that adds nothing new is not told in full — but every flow is a line at the end.
func TestRuntimeViewChoosesByWhatEachAdds(t *testing.T) {
	out := Arc42(shop(), fixtureFacts(), Sections(), meta(), nil)["06-runtime-view.generated.md"]

	orders, nightly := strings.Index(out, "### 6.1 POST /orders"), strings.Index(out, " The job nightly\n")
	if orders < 0 || nightly < 0 || orders > nightly {
		t.Errorf("the flow that writes and sets off the most is not first:\n%s", out)
	}
	if strings.Contains(out, " GET /report\n") {
		t.Error("a flow that only reads what was already shown is told in full")
	}
	if !strings.Contains(out, "| GET /report | a request | — | — | `api/report.ts:3` |") {
		t.Errorf("every flow is not a line at the end:\n%s", out)
	}
}

// The glossary is arc42's table of terms and definitions: it tells a table by its columns and by the
// flows that write and read it, names a part with its container when two share a name, and says what
// reaches outside — in alphabetical order.
func TestGlossaryTellsWhatUsesEachTerm(t *testing.T) {
	out := Arc42(shop(), fixtureFacts(), Sections(), meta(), nil)["12-glossary.generated.md"]

	for _, want := range []string{
		"| Term | Definition | Declared at |",
		"| orders | A table — 3 columns; its key `id`; points to `customers`. Written by POST /orders. Read by GET /report. | `db/1.sql:1` |",
		"| shipments | A table. Written by the job ship. |",
		"| nightly | A job, started by a schedule — every day at 02:00. Updates… ",
		"| ship | A job, started by another flow, which queues it — `POST /orders`.",
		"shared (in api)",
		"shared (in db)",
		"| s3.amazonaws.com | An external system — reached by `api` |",
		"| User | A person outside the system — reaches `api` |",
	} {
		want = strings.TrimSuffix(want, "Updates… ")
		if !strings.Contains(out, want) {
			t.Errorf("the glossary does not say %q:\n%s", want, out)
		}
	}
}

// The deployment view says its shape in sentences before its tables.
func TestDeploymentViewTellsItsShape(t *testing.T) {
	out := Arc42(fixture(), fixtureFacts(), Sections(), meta(), nil)["07-deployment-view.generated.md"]

	for _, want := range []string{
		"**In short.** `docker-compose.yml` runs 3 services on one host.",
		"One is built from this repository: `api`.",
		"2 run an image as it is published: `db` (`postgres:16`) and `gateway` (`nginx:1.27`).",
		"From outside, only one of the 3 can be reached: `api` on host port 8080.",
		"One network is cut off from the outside world (`internal: true`): `backend`.",
		"Their environments tell `api` where to find `s3.amazonaws.com`.",
		"The repository hands 2 of its own paths into 2 services.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the deployment view does not say %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "### 7.1 Infrastructure Level 1") || strings.Index(out, "**In short.**") > strings.Index(out, "Mapping of Building Blocks to Infrastructure") {
		t.Error("the sentences come after the tables")
	}
}

// A table nearly every flow writes — a session kept fresh on each request — is said once and left
// out of each flow's lines; a table every flow only reads stays in the lines of the flows that
// write it.
func TestRuntimeViewSetsAsideWhatEveryFlowTouches(t *testing.T) {
	m := fixture()
	sessions := core.Participant{ID: "table:sessions", Name: "sessions", Kind: "table"}
	users := core.Participant{ID: "table:users", Name: "users", Kind: "table"}
	for i, path := range []string{"/a", "/b", "/c", "/d", "/e"} {
		id := "route:api POST " + path
		m.Entries = append(m.Entries, core.Entry{ID: id, Kind: "http", Method: "POST", Path: path, Prov: code("api.ts", i+1)})
		steps := []core.Step{{From: "H", To: "table:sessions", Call: "updates"}, {From: "H", To: "table:users", Call: "reads"}}
		if path == "/a" {
			steps = append(steps, core.Step{From: "H", To: "table:users", Call: "writes"})
		}
		m.Flows = append(m.Flows, core.Flow{Entry: id, Participants: []core.Participant{{ID: "H", Name: "H", Kind: "class"}, sessions, users}, Steps: steps})
	}
	out := Arc42(m, fixtureFacts(), Sections(), meta(), nil)["06-runtime-view.generated.md"]

	if !strings.Contains(out, "Written by nearly every flow, `sessions` (5); read by nearly every flow, `users` (4).") {
		t.Errorf("the tables every flow touches are not said once:\n%s", out)
	}
	if !strings.Contains(out, "| POST /a | a request | `users` |") || !strings.Contains(out, "| POST /b | a request | — |") {
		t.Errorf("a shared table is not left out of the lines, or a core table one flow writes is:\n%s", out)
	}
}

// A flow's forks, told: the steps made under a condition in an opt box, where it stops early as a note
// over whose code it is — ✕ where it fails — and listed under the flow, failures first. A route no page
// calls but an application's own code does is started by a person in that application.
func TestRuntimeViewTellsHowAFlowForks(t *testing.T) {
	m := shop()
	for i, e := range m.Entries {
		if e.ID == "route:api POST /orders" {
			m.Entries[i].Callers = []core.Caller{{Container: "svc:cli", Call: "fetch", Prov: code("cli/order.ts", 4)}}
		}
		if e.ID == "route:api GET /report" {
			m.Entries[i].Callers = []core.Caller{
				{Container: "svc:cli", Call: "fetch", Prov: code("cli/report.ts", 3)},
				{Container: "svc:api", Call: "getReport", Prov: code("web/report.tsx", 7)},
				{Container: "svc:api", Call: "uploadRequest", Prov: code("web/upload.ts", 9)},
			}
		}
	}
	for i, f := range m.Flows {
		if f.Entry != "route:api POST /orders" {
			continue
		}
		m.Flows[i].Steps[2].When = "order.ship"
		m.Flows[i].Exits = []core.Exit{
			{Before: 0, At: "Orders", Fails: true, When: "!cart", What: "BadRequestException(`no cart`)", Prov: code("api/orders.ts", 4)},
			{Before: 2, At: "Orders", When: "order.free", What: "return order", Prov: code("api/orders.ts", 6)},
		}
	}
	out := Arc42(m, fixtureFacts(), Sections(), meta(), nil)["06-runtime-view.generated.md"]
	for _, want := range []string{
		"- **It fails** — 1 way, read from the code:\n  - when `!cart`: `` BadRequestException(`no cart`) `` — `api/orders.ts:4`",
		"- **It ends early** — 1 way, read from the code:\n  - when `order.free`: `return order` — `api/orders.ts:6`",
		"    opt !cart\n    Note over p0: ✕ BadRequestException('no cart')\n    end\n    p0->>p2: reads",
		"    opt order.ship\n    p0->>p3: queues\n    end",
		"| GET /report | a person, in `api` — `getReport` (web/report.tsx:7), `uploadRequest` (web/upload.ts:9), and 1 more call |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the runtime view does not say %q:\n%s", want, out)
		}
	}
}
