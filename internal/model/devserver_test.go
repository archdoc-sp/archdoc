package model

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// F-63: a development server forwarding to this machine reaches the application told to listen on
// that port in development — citing the forward, the listen address and the code that reads it — and
// one forwarding to a service the repository runs reaches that service. The server's own port is not
// the person's: a shipped app is served elsewhere.
func TestADevServerForwardsToTheApplicationListeningThere(t *testing.T) {
	cite := func(file string, line int) core.Provenance { return core.Provenance{File: file, Line: line} }
	web := core.App{Name: "web", Dir: "web", Role: core.RoleWeb, Language: "TypeScript", Prov: cite("web/package.json", 1),
		Serve: &core.DevServer{File: "web/vite.config.ts", Port: 5173, PortProv: cite("web/vite.config.ts", 41), Forwards: []core.Forward{
			{Path: "/api", Target: "http://127.0.0.1:8080", Prov: cite("web/vite.config.ts", 43)},
			{Path: "/files", Target: "http://seaweedfs:8333", Prov: cite("web/vite.config.ts", 44)},
			{Path: "/nobody", Target: "http://localhost:9999", Prov: cite("web/vite.config.ts", 45)},
		}}}
	f := &core.FactSet{Name: "x", Source: "compose.yaml",
		Services: []core.Service{{Name: "seaweedfs", Image: "chrislusf/seaweedfs", Evidence: core.Declared, Prov: at(3),
			Ports: []core.Port{{Published: "8333", Target: 8333, Prov: at(4)}}}},
		DevContainers: []core.DevContainer{{File: ".devcontainer/devcontainer.json", Service: "workspace",
			Prov:    cite(".devcontainer/devcontainer.json", 4),
			Listens: []core.Endpoint{{Var: "API_ADDR", Port: 8080, Prov: cite(".devcontainer/compose.devcontainer.yaml", 10)}}}},
		Apps: []core.App{web, {Name: "api", Dir: "cmd/api", Role: core.RoleService, Language: "Go", Prov: cite("go.mod", 1)}},
		Sources: []core.Source{{App: "cmd/api", Files: []core.SourceFile{{Path: "cmd/api/main.go", Language: "Go",
			Env: []core.Literal{{Value: "API_ADDR", Prov: cite("cmd/api/main.go", 27)}}}}}},
	}
	m := Derive(f)

	var got []string
	for _, e := range m.Edges {
		if e.From == "app:web" || e.To == "app:web" {
			var cites []string
			for _, p := range e.Prov {
				cites = append(cites, p.String())
			}
			got = append(got, e.From+">"+e.To+" "+e.How()+" "+strings.Join(cites, "+"))
		}
	}
	for _, want := range []string{
		"app:web>app:cmd/api http :8080 .devcontainer/compose.devcontainer.yaml:10+cmd/api/main.go:27+web/vite.config.ts:43",
		"app:web>svc:seaweedfs http :8333 web/vite.config.ts:44",
	} {
		if !strings.Contains(strings.Join(got, "\n"), want) {
			t.Errorf("missing %q in\n  %s", want, strings.Join(got, "\n  "))
		}
	}
	if strings.Contains(strings.Join(got, "\n"), "9999") || strings.Contains(strings.Join(got, "\n"), "5173") {
		t.Errorf("a forward to a port nobody listens on, or the dev server's own port, was drawn: %v", got)
	}
}
