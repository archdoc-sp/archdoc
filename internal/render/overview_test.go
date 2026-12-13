package render

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// stack is a small system laid out by where it runs: a web app and an API run in a Dev Container on
// the Compose project's networks, a worker and its stores on a network with no way out, a proxy on
// that network and another, and outside, two Git hosts and a model's API reached through the proxy.
func stack() core.Model {
	at := func(line int) core.Provenance { return core.Provenance{File: "compose.yaml", Line: line} }
	code := func(file string) core.Provenance { return core.Provenance{File: file, Line: 1} }
	lookup := core.Provenance{Origin: core.Catalog, Note: "key: ANTHROPIC_API_KEY"}
	return core.Model{Name: "shop", Source: "compose.yaml",
		Networks: []core.Network{{Name: "back", Internal: true, Prov: at(90)}, {Name: "out", Prov: at(92)}},
		Nodes: []core.Node{
			{ID: "actor:user", Name: "User", Kind: core.Actor, Evidence: core.Declared, Prov: at(1)},
			{ID: "app:web", Name: "@shop/web", Kind: core.Application, Technology: "React · TypeScript", Evidence: core.Declared, Dir: "web", Networks: []string{"back", "out"}, Prov: code("web/package.json")},
			{ID: "app:cmd/api", Name: "api", Kind: core.Application, Technology: "Go", Evidence: core.Declared, Dir: "cmd/api", Networks: []string{"back", "out"}, Prov: code("go.mod")},
			{ID: "app:docs/bench", Name: "bench", Kind: core.Application, Technology: "Go", Evidence: core.Declared, Dir: "docs/bench", Prov: code("go.mod")},
			{ID: "app:cmd/stub", Name: "stub", Kind: core.Application, Technology: "Go", Evidence: core.Declared, Dir: "cmd/stub", Prov: code("go.mod")},
			{ID: "svc:worker", Name: "worker", Kind: core.Application, Technology: "Go", Evidence: core.Declared, Networks: []string{"back"}, Prov: at(10)},
			{ID: "svc:db", Name: "db", Kind: core.Datastore, Technology: "PostgreSQL 16", Evidence: core.Declared, Networks: []string{"back"}, Prov: at(20)},
			{ID: "svc:proxy", Name: "proxy", Kind: core.Proxy, Technology: "tinyproxy", Evidence: core.Declared, Networks: []string{"back", "out"}, Prov: at(30)},
			{ID: "ext:github.com", Name: "github.com", Kind: core.External, Evidence: core.Referenced, Prov: code("cmd/api/main.go")},
			{ID: "ext:api.github.com", Name: "api.github.com", Kind: core.External, Evidence: core.Referenced, Prov: code("cmd/api/main.go")},
			{ID: "ext:gitlab.com", Name: "gitlab.com", Kind: core.External, Evidence: core.Referenced, Prov: code("cmd/api/main.go")},
			{ID: "ext:anthropic-api", Name: "Anthropic API", NameProv: lookup, Kind: core.External, Evidence: core.Referenced, Prov: at(12)},
		},
		Edges: []core.Edge{
			{From: "actor:user", To: "app:web", Label: "uses", Traffic: true, Prov: []core.Provenance{code("web/package.json")}},
			{From: "app:web", To: "app:cmd/api", Label: "calls", Technology: "http", Port: 8080, Traffic: true, Prov: []core.Provenance{code("web/vite.config.ts")}},
			{From: "app:cmd/api", To: "svc:db", Label: "connects to", Technology: "postgres", Port: 5432, Traffic: true, Prov: []core.Provenance{code("cmd/api/main.go")}},
			{From: "app:cmd/api", To: "ext:github.com", Label: "calls", Technology: "https", Traffic: true, Prov: []core.Provenance{code("cmd/api/main.go")}},
			{From: "app:cmd/api", To: "ext:gitlab.com", Label: "calls", Technology: "https", Traffic: true, Prov: []core.Provenance{code("cmd/api/main.go")}},
			{From: "svc:worker", To: "svc:db", Label: "connects to", Technology: "postgres", Port: 5432, Traffic: true, Prov: []core.Provenance{at(11)}},
			{From: "svc:worker", To: "svc:proxy", Label: "sends its outside calls through", Technology: "http", Port: 8888, Traffic: true, Prov: []core.Provenance{at(13)}},
			{From: "svc:worker", To: "ext:api.github.com", Label: "calls", Technology: "https", Via: "svc:proxy", Traffic: true, Prov: []core.Provenance{code("worker/git.go")}},
			{From: "svc:worker", To: "ext:anthropic-api", Label: "calls a model at", Via: "svc:proxy", Traffic: true, Prov: []core.Provenance{at(12)}},
			{From: "app:docs/bench", To: "svc:db", Label: "connects to", Technology: "postgres", Port: 5432, Traffic: true, Prov: []core.Provenance{code("docs/bench/main.go")}},
		},
	}.Normalise()
}

func boxesOf(d OverviewDrawing) map[string]OverviewBox {
	out := map[string]OverviewBox{}
	for _, b := range d.Boxes {
		out[b.ID] = b
	}
	return out
}

// Zones are where things run: the Compose project, inside it the network with no way out, and the
// proxy on that network and another across its border.
func TestTheOverviewIsLaidOutByWhereThingsRun(t *testing.T) {
	d, err := OverviewLayout(context.Background(), stack())
	if err != nil {
		t.Fatal(err)
	}
	boxes := boxesOf(d)
	zone := map[string]core.Rect{}
	for _, z := range d.Zones {
		zone[z.ID] = z.Rect
	}
	if _, ok := zone["compose"]; !ok {
		t.Fatalf("no Compose zone: %+v", d.Zones)
	}
	closed, ok := zone["closed"]
	if !ok {
		t.Fatalf("no closed zone: %+v", d.Zones)
	}
	inside := func(r, z core.Rect) bool { return r.X >= z.X && r.Y >= z.Y && r.X+r.W <= z.X+z.W && r.Y+r.H <= z.Y+z.H }
	for id, want := range map[string]bool{"svc:worker": true, "svc:db": true, "app:cmd/api": false, "app:web": false} {
		if got := inside(boxes[id].Rect, closed); got != want {
			t.Errorf("%s inside the closed zone: %v, want %v", id, got, want)
		}
	}
	p := boxes["svc:proxy"].Rect
	if bottom := closed.Y + closed.H; !(p.Y < bottom && p.Y+p.H > bottom) {
		t.Errorf("the proxy %+v is not across the closed zone's border at %v", p, bottom)
	}
	// Callers left of what they call: the web app left of the API, level with it.
	if w, a := boxes["app:web"].Rect, boxes["app:cmd/api"].Rect; !(w.X < a.X && w.Y == a.Y) {
		t.Errorf("web %+v, api %+v", w, a)
	}
}

// Outside, one box per provider and one per family of several: GitHub's hosts are GitHub's, two Git
// hosts share a box with both logos; a catalog's name finds its provider and its API's host.
func TestOutsideServicesAreGroupedByProvider(t *testing.T) {
	d, _ := OverviewLayout(context.Background(), stack())
	boxes := boxesOf(d)
	git, ok := boxes["out:git"]
	if !ok || git.Name != "Git" || strings.Join(git.Marks, ",") != "github,gitlab" || git.Host != "github.com · gitlab.com" {
		t.Errorf("the Git box: %+v", git)
	}
	ai := boxes["out:anthropic"]
	if ai.Name != "Anthropic" || ai.Host != "api.anthropic.com" || strings.Join(ai.Marks, ",") != "claude" {
		t.Errorf("the Anthropic box: %+v", ai)
	}
	for _, id := range []string{"ext:github.com", "ext:api.github.com", "ext:gitlab.com", "ext:anthropic-api"} {
		if _, drawn := boxes[id]; drawn {
			t.Errorf("%s is drawn on its own", id)
		}
	}
}

// What is drawn: a tool kept in docs/ and a part with no arrow are left out; a package's scope is not
// its name; each box says the host and port it is reached on, and its logos.
func TestWhatTheOverviewDraws(t *testing.T) {
	d, _ := OverviewLayout(context.Background(), stack())
	boxes := boxesOf(d)
	for _, id := range []string{"app:docs/bench", "app:cmd/stub"} {
		if _, drawn := boxes[id]; drawn {
			t.Errorf("%s is drawn", id)
		}
	}
	if b := boxes["app:web"]; b.Name != "web" || strings.Join(b.Marks, ",") != "react,typescript" {
		t.Errorf("web: %+v", b)
	}
	if b := boxes["svc:db"]; b.Host != "db:5432" || b.Style != "store" || strings.Join(b.Marks, ",") != "postgresql" {
		t.Errorf("db: %+v", b)
	}
	if b := boxes["app:cmd/api"]; b.Host != ":8080" {
		t.Errorf("api: %+v", b)
	}
}

// Each arrow says how it travels — a database's wire protocol as TCP — and a call through the proxy is
// drawn through it: the worker to the proxy, the proxy to the outside, and never the worker straight out.
func TestArrowsSayHowAndGoThroughTheProxy(t *testing.T) {
	d, _ := OverviewLayout(context.Background(), stack())
	chips := map[string]string{}
	for _, a := range d.Arrows {
		chips[a.From+">"+a.To] = a.Chip
		if len(a.Points) < 2 {
			t.Errorf("%s>%s has no route", a.From, a.To)
		}
	}
	for key, want := range map[string]string{
		"svc:worker>svc:db":       "TCP :5432",
		"app:web>app:cmd/api":     "HTTP :8080",
		"svc:worker>svc:proxy":    "HTTP :8888",
		"svc:proxy>out:git":       "HTTPS",
		"svc:proxy>out:anthropic": "",
		"app:cmd/api>out:git":     "HTTPS",
	} {
		if got, ok := chips[key]; !ok || got != want {
			t.Errorf("%s: %q (drawn %v), want %q", key, got, ok, want)
		}
	}
	for _, out := range []string{"svc:worker>out:git", "svc:worker>out:anthropic"} {
		if _, ok := chips[out]; ok {
			t.Errorf("%s is drawn straight out, not through the proxy", out)
		}
	}
}

// A repository with no Compose file runs on the machine it is run on.
func TestWithoutComposeEverythingRunsOnThisMachine(t *testing.T) {
	m := core.Model{Name: "tool", Source: "go.mod", Nodes: []core.Node{
		{ID: "app:cmd/tool", Name: "tool", Kind: core.Application, Technology: "Go", Evidence: core.Declared, Dir: "cmd/tool", Prov: core.Provenance{File: "go.mod", Line: 1}},
	}}
	d, err := OverviewLayout(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Zones) != 1 || d.Zones[0].ID != "machine" || d.Boxes[0].Zone != "machine" {
		t.Errorf("zones %+v, boxes %+v", d.Zones, d.Boxes)
	}
	if !HasOverview(m) || HasOverview(core.Model{Nodes: []core.Node{{ID: "ext:x", Kind: core.External}}}) {
		t.Error("an overview is for something that runs")
	}
}

// AC-7: the same model draws the same file, every time.
func TestTheOverviewIsDrawnTheSameEachTime(t *testing.T) {
	first := ""
	for i := 0; i < 5; i++ {
		d, err := OverviewLayout(context.Background(), stack())
		if err != nil {
			t.Fatal(err)
		}
		svg := OverviewSVG(stack(), d)
		if i == 0 {
			first = svg
			if !strings.Contains(svg, "Overview of shop") || !strings.Contains(svg, "<title>GitHub</title>") || !strings.Contains(svg, "TCP :5432") {
				t.Fatal("the drawing lacks its title, a logo or a chip")
			}
		} else if svg != first {
			t.Fatalf("run %d drew a different file", i+1)
		}
	}
}

// What a person says in rules.yaml is drawn: a service moved outside stands in the outside column
// under its new name, reached at its own host and port, with its tag; an outside service's tag is on
// its provider's box. An object store's HTTP is its S3 API.
func TestTagsAndWhatAPersonMovedOutside(t *testing.T) {
	m := stack()
	rule := core.Provenance{Origin: core.Rules, File: ".archdoc/rules.yaml", Line: 2}
	m.Nodes = append(m.Nodes,
		core.Node{ID: "svc:mailpit", Name: "Email", Kind: core.External, Evidence: core.Declared, Tag: "temporary", TagProv: rule,
			Networks: []string{"back"}, Prov: core.Provenance{File: "compose.yaml", Line: 40}},
		core.Node{ID: "svc:files", Name: "files", Kind: core.Datastore, Technology: "SeaweedFS 4.47", Evidence: core.Declared,
			Networks: []string{"back"}, Prov: core.Provenance{File: "compose.yaml", Line: 50}})
	for i := range m.Nodes {
		if m.Nodes[i].ID == "ext:anthropic-api" {
			m.Nodes[i].Tag, m.Nodes[i].TagProv = "optional", rule
		}
	}
	m.Edges = append(m.Edges,
		core.Edge{From: "app:cmd/api", To: "svc:mailpit", Label: "connects to", Technology: "smtp", Port: 1025, Traffic: true, Prov: []core.Provenance{{File: "x", Line: 1}}},
		core.Edge{From: "svc:worker", To: "svc:files", Label: "connects to", Technology: "http", Port: 8333, Traffic: true, Prov: []core.Provenance{{File: "x", Line: 2}}})
	m = m.Normalise()
	d, err := OverviewLayout(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	boxes := boxesOf(d)
	mail, ok := boxes["out:svc:mailpit"]
	if !ok || mail.Name != "Email" || mail.Host != "mailpit:1025" || mail.Tag != "temporary" || mail.Style != "external" {
		t.Errorf("the service moved outside: %+v (drawn %v)", mail, ok)
	}
	if boxes["out:anthropic"].Tag != "optional" {
		t.Errorf("the outside service's tag: %+v", boxes["out:anthropic"])
	}
	for _, a := range d.Arrows {
		if a.From == "svc:worker" && a.To == "svc:files" && a.Chip != "S3 :8333" {
			t.Errorf("an object store's chip: %q", a.Chip)
		}
	}
	svg := OverviewSVG(m, d)
	if !strings.Contains(svg, ">temporary<") || !strings.Contains(svg, ">optional<") {
		t.Error("the tags are not drawn")
	}
}

// Past MainExternals outside services, the overview draws the ones the most arrows reach, and says
// how many more there are.
func TestTheOutsideColumnIsCapped(t *testing.T) {
	m := core.Model{Name: "big", Source: "compose.yaml", Nodes: []core.Node{
		{ID: "svc:api", Name: "api", Kind: core.Application, Evidence: core.Declared, Prov: core.Provenance{File: "compose.yaml", Line: 1}},
		{ID: "svc:jobs", Name: "jobs", Kind: core.Application, Evidence: core.Declared, Prov: core.Provenance{File: "compose.yaml", Line: 9}},
	}}
	for i := 0; i < MainExternals+3; i++ {
		host := fmt.Sprintf("service%02d.example%02d.com", i, i)
		m.Nodes = append(m.Nodes, core.Node{ID: "ext:" + host, Name: host, Kind: core.External, Evidence: core.Referenced, Prov: core.Provenance{File: "a.go", Line: i + 1}})
		m.Edges = append(m.Edges, core.Edge{From: "svc:api", To: "ext:" + host, Technology: "https", Traffic: true, Prov: []core.Provenance{{File: "a.go", Line: i + 1}}})
		if i < 2 { // the two the most reach
			m.Edges = append(m.Edges, core.Edge{From: "svc:jobs", To: "ext:" + host, Technology: "https", Traffic: true, Prov: []core.Provenance{{File: "b.go", Line: i + 1}}})
		}
	}
	m = m.Normalise()
	d, err := OverviewLayout(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	outside := 0
	for _, b := range d.Boxes {
		if b.Style == "external" {
			outside++
		}
	}
	boxes := boxesOf(d)
	if outside != MainExternals || d.More != 3 || d.MoreAt.Y == 0 {
		t.Errorf("%d outside drawn, %d more at %+v", outside, d.More, d.MoreAt)
	}
	for _, id := range []string{"out:domain:example00.com", "out:domain:example01.com"} {
		if _, ok := boxes[id]; !ok {
			t.Errorf("%s, reached the most, is not drawn", id)
		}
	}
	if !strings.Contains(OverviewSVG(m, d), "and 3 more outside services") {
		t.Error("the drawing does not say what it left out")
	}
}

// Where nothing else places a part, its role does: a front end runs in the browser, a mobile app on
// a phone, a command on this machine — three zones stacked in one column.
func TestARolePlacesWhatNothingElseDoes(t *testing.T) {
	at := core.Provenance{File: "package.json", Line: 1}
	m := core.Model{Name: "x", Source: "package.json", Nodes: []core.Node{
		{ID: "app:web", Name: "web", Kind: core.Application, Role: "web", Evidence: core.Declared, Dir: "web", Prov: at},
		{ID: "app:mobile", Name: "mobile", Kind: core.Application, Role: "mobile", Evidence: core.Declared, Dir: "mobile", Prov: at},
		{ID: "app:cli", Name: "cli", Kind: core.Application, Role: "cli", Evidence: core.Declared, Dir: "cli", Prov: at},
	}}
	d, err := OverviewLayout(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	var zones []string
	for _, z := range d.Zones {
		zones = append(zones, z.ID)
	}
	if strings.Join(zones, ",") != "browser,phone,machine" {
		t.Errorf("zones %v", zones)
	}
	boxes := boxesOf(d)
	for id, zone := range map[string]string{"app:web": "browser", "app:mobile": "phone", "app:cli": "machine"} {
		if boxes[id].Zone != zone {
			t.Errorf("%s in %q, want %q", id, boxes[id].Zone, zone)
		}
	}
}

// Layouts asked for at once — a part's diagram and the overview, from two requests — each succeed:
// Graphviz's one shared module takes them one at a time (graphvizMu).
func TestLayoutsAtOnceEachSucceed(t *testing.T) {
	m := stack()
	errs := make(chan error, 16)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, err := OverviewLayout(context.Background(), m)
			errs <- err
		}()
		go func() {
			defer wg.Done()
			_, err := Layout(context.Background(), m.Container(), true)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

// An outside service a person renamed keeps its own box under that name, beside its provider's.
func TestARenamedOutsideServiceKeepsItsOwnBox(t *testing.T) {
	m := stack()
	m.Nodes = append(m.Nodes, core.Node{ID: "ext:token.actions.githubusercontent.com", Name: "Client CI",
		NameProv: core.Provenance{Origin: core.Rules, File: ".archdoc/rules.yaml", Line: 2}, Kind: core.External, Evidence: core.Referenced,
		Prov: core.Provenance{File: "token.go", Line: 24}})
	m.Edges = append(m.Edges, core.Edge{From: "ext:token.actions.githubusercontent.com", To: "app:cmd/api", Label: "publishes the record",
		Technology: "https", Traffic: true, Prov: []core.Provenance{{Origin: core.Rules, File: ".archdoc/rules.yaml", Line: 4}}})
	m = m.Normalise()
	d, err := OverviewLayout(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	b, ok := boxesOf(d)["out:ext:token.actions.githubusercontent.com"]
	if !ok || b.Name != "Client CI" || b.Host != "token.actions.githubusercontent.com" {
		t.Errorf("the renamed outside service: %+v (drawn %v)", b, ok)
	}
	var in bool
	for _, a := range d.Arrows {
		in = in || (a.From == b.ID && a.To == "app:cmd/api" && a.Chip == "HTTPS")
	}
	if !in {
		t.Error("its arrow into the API is not drawn")
	}
}

// Two repositories as one system: each its own zones, named after it; the outside service both reach
// one box; arrows between each one's parts, none across that neither states.
func TestASystemIsItsRepositoriesSideBySide(t *testing.T) {
	cli := core.Model{Name: "engine", Source: "go.mod", Nodes: []core.Node{
		{ID: "app:cmd/tool", Name: "tool", Kind: core.Application, Technology: "Go", Role: "cli", Evidence: core.Declared, Dir: "cmd/tool", Prov: core.Provenance{File: "go.mod", Line: 1}},
		{ID: "ext:anthropic-api", Name: "Anthropic API", NameProv: core.Provenance{Origin: core.Catalog, Note: "library"}, Kind: core.External, Evidence: core.Referenced, Prov: core.Provenance{File: "claude.go", Line: 3}},
	}, Edges: []core.Edge{{From: "app:cmd/tool", To: "ext:anthropic-api", Label: "calls a model at", Traffic: true, Prov: []core.Provenance{{File: "claude.go", Line: 3}}}}}
	d, err := SystemOverviewLayout(context.Background(), []OverviewRepo{{Name: "engine", Model: cli}, {Name: "platform", Model: stack()}})
	if err != nil {
		t.Fatal(err)
	}
	var zones []string
	for _, z := range d.Zones {
		zones = append(zones, z.ID+"="+z.Label)
	}
	want := "engine/machine=engine · On this machine,platform/compose=platform · Docker Compose,platform/closed=No internet access"
	if strings.Join(zones, ",") != want {
		t.Errorf("zones:\n  %s\nwant\n  %s", strings.Join(zones, ","), want)
	}
	boxes := boxesOf(d)
	if _, ok := boxes["engine/app:cmd/tool"]; !ok {
		t.Errorf("the engine's tool is not drawn: %v", d.Boxes)
	}
	ai := 0
	for _, b := range d.Boxes {
		if b.ID == "out:anthropic" {
			ai++
		}
	}
	if ai != 1 {
		t.Errorf("%d Anthropic boxes, want one shared", ai)
	}
	var from []string
	for _, a := range d.Arrows {
		if a.To == "out:anthropic" {
			from = append(from, a.From)
		}
	}
	sort.Strings(from)
	if strings.Join(from, ",") != "engine/app:cmd/tool,platform/svc:proxy" {
		t.Errorf("into the shared box: %v", from)
	}
}

// Across a system, a provider one repository reaches alone joins its family's box where another
// repository's is drawn: one box for one kind of service.
func TestASystemFoldsAProviderIntoItsFamily(t *testing.T) {
	lookup := core.Provenance{Origin: core.Catalog, Note: "library"}
	ai := core.Model{Name: "engine", Source: "go.mod", Nodes: []core.Node{
		{ID: "app:cmd/tool", Name: "tool", Kind: core.Application, Role: "cli", Evidence: core.Declared, Dir: "cmd/tool", Prov: core.Provenance{File: "go.mod", Line: 1}},
		{ID: "ext:anthropic-api", Name: "Anthropic API", NameProv: lookup, Kind: core.External, Evidence: core.Referenced, Prov: core.Provenance{File: "a.go", Line: 1}},
		{ID: "ext:openai-api", Name: "OpenAI API", NameProv: lookup, Kind: core.External, Evidence: core.Referenced, Prov: core.Provenance{File: "o.go", Line: 1}},
	}, Edges: []core.Edge{
		{From: "app:cmd/tool", To: "ext:anthropic-api", Traffic: true, Prov: []core.Provenance{{File: "a.go", Line: 1}}},
		{From: "app:cmd/tool", To: "ext:openai-api", Traffic: true, Prov: []core.Provenance{{File: "o.go", Line: 1}}},
	}}
	d, err := SystemOverviewLayout(context.Background(), []OverviewRepo{{Name: "engine", Model: ai}, {Name: "platform", Model: stack()}})
	if err != nil {
		t.Fatal(err)
	}
	boxes := boxesOf(d)
	if _, ok := boxes["out:anthropic"]; ok {
		t.Error("Anthropic is drawn apart from AI models")
	}
	if _, ok := boxes["out:ai"]; !ok {
		t.Fatalf("no AI models box: %v", d.Boxes)
	}
	reached := false
	for _, a := range d.Arrows {
		reached = reached || (a.From == "platform/svc:proxy" && a.To == "out:ai")
	}
	if !reached {
		t.Error("the platform's call is not drawn into the family's box")
	}
}

// One part that talks to nothing — a small Express app — is drawn with no arrows, and its drawing
// says so as an empty list: the app reads [] where Go would write null.
func TestOnePartTalkingToNothingHasAnEmptyListOfArrows(t *testing.T) {
	m := core.Model{Name: "express", Source: "package.json", Nodes: []core.Node{
		{ID: "app:.", Name: "express", Kind: core.Application, Technology: "Express · JavaScript", Evidence: core.Declared, Dir: ".", Prov: core.Provenance{File: "package.json", Line: 1}},
	}}
	d, err := OverviewLayout(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"arrows":[]`) || strings.Contains(string(b), "null") {
		t.Errorf("the drawing: %s", b)
	}
}
