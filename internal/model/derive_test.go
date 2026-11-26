package model

import (
	"reflect"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

func at(line int) core.Provenance {
	return core.Provenance{File: "docker-compose.yml", Line: line}
}

// facts is the hand-made FactSet the delivery plan calls for: the contract between the two
// tracks, written by hand so neither waits on the other. It is small and deliberately awkward —
// a gateway in front of the app, a datastore, a queue, an external host the repository only
// references, and one relationship attested twice.
func facts() *core.FactSet {
	return &core.FactSet{
		Root:   "/repo",
		Name:   "example",
		Source: "docker-compose.yml",
		Services: []core.Service{
			{
				Name: "gateway", Image: "nginx:1.27", Evidence: core.Declared, Prov: at(3),
				Ports:     []core.Port{{Published: "80", Target: 80, Prov: at(5)}},
				DependsOn: []core.Dependency{{Service: "api", Prov: at(7)}},
				// The gateway is configured with an upstream, so there is evidence that
				// traffic flows through it and not merely that it starts second.
				Endpoints: []core.Endpoint{
					{Var: "UPSTREAM_URL", Scheme: "http", Host: "api", Port: 8080, Prov: at(8)},
				},
			},
			{
				Name: "api", Image: "example/api:2.1", Evidence: core.Declared, Prov: at(10),
				DependsOn: []core.Dependency{{Service: "db", Prov: at(12)}},
				Endpoints: []core.Endpoint{
					// The same relationship as the depends_on above, said a second way.
					{Var: "DATABASE_URL", Scheme: "postgres", Host: "db", Port: 5432, Prov: at(15)},
					{Var: "QUEUE_URL", Scheme: "amqp", Host: "broker", Prov: at(16)},
					{Var: "S3_ENDPOINT", Scheme: "https", Host: "s3.example.com", Prov: at(17)},
				},
			},
			{Name: "db", Image: "postgres:16-alpine", Evidence: core.Declared, Prov: at(20)},
			{Name: "broker", Image: "rabbitmq:3.13", Evidence: core.Declared, Prov: at(25)},
		},
	}
}

func TestKindsAndTechnologyComeFromTheImage(t *testing.T) {
	m := Derive(facts())

	want := map[string]struct {
		kind core.Kind
		tech string
	}{
		"svc:gateway": {core.Proxy, "nginx 1.27"},
		"svc:api":     {core.Application, ""},
		"svc:db":      {core.Datastore, "PostgreSQL 16"},
		"svc:broker":  {core.Queue, "RabbitMQ 3.13"},
	}

	for id, w := range want {
		n, ok := m.Node(id)
		if !ok {
			t.Fatalf("%s missing", id)
		}
		if n.Kind != w.kind {
			t.Errorf("%s is %q, want %q", id, n.Kind, w.kind)
		}
		if n.Technology != w.tech {
			t.Errorf("%s technology is %q, want %q", id, n.Technology, w.tech)
		}
	}
}

// A custom-built image is an application with no technology. Empty says "not known from
// configuration", which is the honest answer and the one MDL-08 hands to the semantic layer.
func TestUnknownImageGetsNoInventedTechnology(t *testing.T) {
	if n, _ := Derive(facts()).Node("svc:api"); n.Technology != "" {
		t.Errorf("technology invented for a custom image: %q", n.Technology)
	}
}

// A host the repository names but does not define is outside the system. That is the evidence
// rule doing double duty — referenced is also where C4 draws the boundary.
func TestUndeclaredHostsBecomeReferencedExternals(t *testing.T) {
	m := Derive(facts())

	n, ok := m.Node("ext:s3.example.com")
	if !ok {
		t.Fatal("no external node for s3.example.com")
	}
	if n.Evidence != core.Referenced {
		t.Errorf("evidence is %q, want referenced", n.Evidence)
	}
	if n.Kind != core.External {
		t.Errorf("kind is %q, want external", n.Kind)
	}

	// broker *is* declared, so naming it in a URL must not also create an external twin.
	if _, ok := m.Node("ext:broker"); ok {
		t.Error("a declared service was duplicated as an external system")
	}
}

// One relationship, two attestations: depends_on says api needs db, and DATABASE_URL says how.
// That is one edge carrying both citations, not two edges.
func TestRepeatedAttestationsMergeIntoOneEdge(t *testing.T) {
	m := Derive(facts())

	count := 0
	var edge core.Edge
	for _, e := range m.Edges {
		if e.From == "svc:api" && e.To == "svc:db" {
			count++
			edge = e
		}
	}

	if count != 1 {
		t.Fatalf("got %d edges api->db, want 1", count)
	}
	if len(edge.Prov) != 2 {
		t.Errorf("got %d citations, want 2: %+v", len(edge.Prov), edge.Prov)
	}
	if edge.Technology != "postgres" {
		t.Errorf("technology is %q, want postgres — the URL knows it and depends_on does not", edge.Technology)
	}
}

// A published port is the only evidence configuration offers that something outside reaches in.
func TestActorComesFromPublishedPorts(t *testing.T) {
	m := Derive(facts())

	a, ok := m.Node(actorID)
	if !ok {
		t.Fatal("no actor derived from the published port")
	}
	if a.Prov.Line != 5 {
		t.Errorf("actor cited at line %d, want 5 — the port mapping", a.Prov.Line)
	}

	for _, e := range m.Edges {
		if e.From == actorID && e.To == "svc:gateway" {
			return
		}
	}
	t.Error("no edge from the actor to the service publishing the port")
}

// A repository with no published port has no evidence of anyone outside, and archdoc must not
// draw a user it cannot cite.
func TestNoPortsMeansNoActor(t *testing.T) {
	f := facts()
	f.Services[0].Ports = nil

	if _, ok := Derive(f).Node(actorID); ok {
		t.Error("an actor was drawn with nothing to cite")
	}
}

// The container view applies the derivation rule: the gateway is infrastructure and leaves,
// but the user still reaches the API through it.
func TestContainerViewOverTheDerivedModel(t *testing.T) {
	view := Derive(facts()).Container()

	want := []string{"actor:user", "svc:api", "svc:db", "svc:broker", "ext:s3.example.com"}
	got := make([]string, 0, len(view.Nodes))
	for _, n := range view.Nodes {
		got = append(got, n.ID)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nodes: got %v, want %v", got, want)
	}

	for _, e := range view.Edges {
		if e.From == actorID && e.To == "svc:api" {
			return
		}
	}
	t.Error("excluding the gateway lost the user's route into the system")
}

// Context keeps only what crosses the boundary. Everything declared becomes one box.
func TestContextViewOverTheDerivedModel(t *testing.T) {
	view := Derive(facts()).Context()

	want := []string{"actor:user", "system", "ext:s3.example.com"}
	got := make([]string, 0, len(view.Nodes))
	for _, n := range view.Nodes {
		got = append(got, n.ID)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nodes: got %v, want %v", got, want)
	}

	if sys, _ := view.Node("system"); sys.Name != "example" {
		t.Errorf("system box is named %q, want the project name", sys.Name)
	}
}

func TestDerivationIsDeterministic(t *testing.T) {
	for range 20 {
		if !reflect.DeepEqual(Derive(facts()), Derive(facts())) {
			t.Fatal("derivation differs between runs")
		}
	}
}

// A gateway names upstreams by hostname, and the hostname is often not the service key. Without
// alias resolution a real container is drawn twice — once as itself, once as a stranger the
// repository appears to depend on.
func TestRouteTargetsResolveThroughAliases(t *testing.T) {
	f := facts()
	f.Services = append(f.Services, core.Service{
		Name: "admin", Image: "example/admin:1.0", Evidence: core.Declared, Prov: at(30),
		Aliases: []string{"admin-console.internal"},
	})
	f.Routes = []core.Route{{
		Gateway: "gateway", Target: "admin-console.internal",
		Config: "conf/cds.yaml", Prov: core.Provenance{File: "conf/cds.yaml", Line: 22},
	}}

	m := Derive(f)

	if _, ok := m.Node("ext:admin-console.internal"); ok {
		t.Error("a declared service was drawn a second time as an external system")
	}

	for _, e := range m.Edges {
		if e.From == "svc:gateway" && e.To == "svc:admin" {
			return
		}
	}
	t.Errorf("no route edge to the aliased service: %+v", m.Edges)
}

// A gateway routes by path, and the bridge cannot see paths. Joining every inbound edge to every
// outbound one turns a service's single call into a fan-out across everything the gateway
// serves — which is what Supabase produced before this was restricted.
func TestServiceCallingAGatewayDoesNotFanOut(t *testing.T) {
	f := facts()
	f.Services = append(f.Services, core.Service{
		Name: "caller", Image: "example/caller:1.0", Evidence: core.Declared, Prov: at(40),
		Endpoints: []core.Endpoint{
			{Var: "GATEWAY_URL", Scheme: "http", Host: "gateway", Prov: at(41)},
		},
	})
	f.Routes = []core.Route{{
		Gateway: "gateway", Target: "db",
		Config: "conf/cds.yaml", Prov: core.Provenance{File: "conf/cds.yaml", Line: 11},
	}}

	view := Derive(f).Container()

	for _, e := range view.Edges {
		if e.From == "svc:caller" && e.To == "svc:db" {
			t.Error("a service's single call to a gateway was fanned out across its routes")
		}
	}

	// The actor's route through the gateway is the case that *is* sound, and must survive.
	for _, e := range view.Edges {
		if e.From == actorID && e.To == "svc:db" {
			return
		}
	}
	t.Error("the actor's route through the gateway was lost")
}

// The repository's own words come through: the root manifest's description is what the system is
// for; an application's is what its container does — on the Compose service it is deployed as, or
// on its own node — each cited to the manifest line, as read, not interpreted.
func TestManifestDescriptionsAreQuoted(t *testing.T) {
	f := facts()
	f.Apps = []core.App{
		{Name: "monorepo", Dir: ".", Manifest: "package.json", Role: core.RoleWorkspace,
			Description: "Orders, paid and shipped", DescProv: core.Provenance{File: "package.json", Line: 3}},
		{Name: "api", Dir: "api", Manifest: "api/package.json", Role: core.RoleService, Prov: core.Provenance{File: "api/package.json", Line: 2},
			Description: "Takes and tracks orders", DescProv: core.Provenance{File: "api/package.json", Line: 3},
			Deployed: &core.Deployment{Service: "api", Prov: at(11)}},
		{Name: "admin", Dir: "admin", Manifest: "admin/package.json", Role: core.RoleWeb, Prov: core.Provenance{File: "admin/package.json", Line: 2},
			Description: "Where staff refund an order", DescProv: core.Provenance{File: "admin/package.json", Line: 4}},
	}
	m := Derive(f)
	if m.Description != "Orders, paid and shipped" || m.DescProv.File != "package.json" || m.DescProv.Line != 3 || m.DescProv.Origin == core.Semantic {
		t.Errorf("system: %q %+v", m.Description, m.DescProv)
	}
	for id, want := range map[string]string{serviceID("api"): "Takes and tracks orders", "app:admin": "Where staff refund an order"} {
		var got *core.Node
		for i := range m.Nodes {
			if m.Nodes[i].ID == id {
				got = &m.Nodes[i]
			}
		}
		if got == nil || got.Description != want || got.DescProv.Line == 0 {
			t.Errorf("%s: %+v", id, got)
		}
	}
}

// F-58: the address that proves a relationship names the port it reaches, and the port is kept —
// postgres://…@db:5432 is postgres on 5432 — through the merge with depends_on's attestation.
func TestARelationshipKeepsThePortItsAddressNames(t *testing.T) {
	m := Derive(facts())
	ports := map[string]int{}
	for _, e := range m.Edges {
		ports[e.From+"->"+e.To] = e.Port
	}
	for key, want := range map[string]int{"svc:api->svc:db": 5432, "svc:gateway->svc:api": 8080, "svc:api->svc:broker": 0} {
		if ports[key] != want {
			t.Errorf("%s: port %d, want %d", key, ports[key], want)
		}
	}
}

// F-59: a built service is what the program its Dockerfile starts is, cited at that line — unless it
// is built from an application's code, which it then is, whatever serves it.
func TestABuiltServiceIsWhatItsProgramIs(t *testing.T) {
	runs := func(program string) *core.Program {
		return &core.Program{Name: program, Prov: core.Provenance{File: "deploy/Dockerfile", Line: 4}}
	}
	f := &core.FactSet{Name: "x", Source: "compose.yaml", Services: []core.Service{
		{Name: "proxy", Evidence: core.Declared, Prov: at(2), Runs: runs("tinyproxy")},
		{Name: "web", Evidence: core.Declared, Prov: at(5), Runs: runs("nginx")},
		{Name: "tool", Evidence: core.Declared, Prov: at(8), Runs: runs("something-of-its-own")},
	}, Apps: []core.App{{Name: "web", Dir: "web", Role: core.RoleWeb, Language: "TypeScript",
		Prov: core.Provenance{File: "web/package.json", Line: 1}, Deployed: &core.Deployment{Service: "web", Prov: at(5)}}}}
	m := Derive(f)
	for id, want := range map[string]struct {
		kind core.Kind
		tech string
	}{"svc:proxy": {core.Proxy, "tinyproxy"}, "svc:web": {core.Application, "TypeScript"}, "svc:tool": {core.Application, ""}} {
		n, ok := m.Node(id)
		if !ok || n.Kind != want.kind || n.Technology != want.tech {
			t.Errorf("%s: %v %q, want %v %q", id, n.Kind, n.Technology, want.kind, want.tech)
		}
	}
	if n, _ := m.Node("svc:proxy"); n.TechProv.String() != "deploy/Dockerfile:4" || n.TechProv.Origin != core.Catalog {
		t.Errorf("the proxy's technology cites %+v, want the catalog, at deploy/Dockerfile:4", n.TechProv)
	}
}

// A leading v is how many tags spell a version: Mailpit's v1.29.0 is 1.29.0.
func TestAVersionMaySayV(t *testing.T) {
	for tag, want := range map[string]string{"v1.29.0": "1.29.0", "v3": "3", "very": "", "16-alpine": "16"} {
		if got := version(tag); got != want {
			t.Errorf("%q: %q, want %q", tag, got, want)
		}
	}
}
