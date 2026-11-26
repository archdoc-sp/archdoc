package model

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// F-62: an application no Compose service runs reaches what its Dev Container's environment names,
// for each variable its own code names — the relationship cites both lines; a variable it does not
// name, and an application a service runs, are left alone.
func TestARunInDevelopmentApplicationReachesWhatItsCodeReads(t *testing.T) {
	dev := func(line int) core.Provenance {
		return core.Provenance{File: ".devcontainer/compose.devcontainer.yaml", Line: line}
	}
	code := func(file string, line int) core.Provenance { return core.Provenance{File: file, Line: line} }
	f := &core.FactSet{Name: "x", Source: "compose.yaml",
		Services: []core.Service{
			{Name: "postgres", Image: "postgres:18", Evidence: core.Declared, Prov: at(2)},
			{Name: "mailpit", Image: "axllent/mailpit", Evidence: core.Declared, Prov: at(5)},
			{Name: "worker", Evidence: core.Declared, Prov: at(9)},
		},
		DevContainers: []core.DevContainer{{File: ".devcontainer/devcontainer.json", Service: "workspace",
			Prov: core.Provenance{File: ".devcontainer/devcontainer.json", Line: 4},
			Endpoints: []core.Endpoint{
				{Var: "DATABASE_URL", Scheme: "postgres", Host: "postgres", Port: 5432, Prov: dev(8)},
				{Var: "MAIL_SMTP", Scheme: "smtp", Host: "mailpit", Port: 1025, Prov: dev(9)},
			}}},
		Apps: []core.App{
			{Name: "api", Dir: "cmd/api", Role: core.RoleService, Language: "Go", Prov: code("go.mod", 1)},
			{Name: "seed", Dir: "cmd/seed", Role: core.RoleCLI, Language: "Go", Prov: code("go.mod", 1)},
			{Name: "worker", Dir: "cmd/worker", Role: core.RoleService, Language: "Go", Prov: code("go.mod", 1),
				Deployed: &core.Deployment{Service: "worker", Prov: at(9)}},
		},
		Sources: []core.Source{
			{App: "cmd/api", Files: []core.SourceFile{{Path: "cmd/api/main.go", Language: "Go", Env: []core.Literal{
				{Value: "DATABASE_URL", Prov: code("cmd/api/main.go", 20)}, {Value: "MAIL_SMTP", Prov: code("cmd/api/main.go", 31)}}}}},
			{App: "cmd/seed", Files: []core.SourceFile{{Path: "cmd/seed/main.go", Language: "Go", Env: []core.Literal{
				{Value: "DATABASE_URL", Prov: code("cmd/seed/main.go", 12)}}}}},
			{App: "cmd/worker", Files: []core.SourceFile{{Path: "cmd/worker/main.go", Language: "Go", Env: []core.Literal{
				{Value: "DATABASE_URL", Prov: code("cmd/worker/main.go", 15)}}}}},
		},
	}
	m := Derive(f)
	var got []string
	for _, e := range m.Edges {
		if strings.HasPrefix(e.From, "app:") || e.From == "svc:worker" {
			var cites []string
			for _, p := range e.Prov {
				cites = append(cites, p.String())
			}
			got = append(got, e.From+">"+e.To+" "+e.How()+" "+strings.Join(cites, "+"))
		}
	}
	want := []string{
		"app:cmd/api>svc:mailpit smtp :1025 .devcontainer/compose.devcontainer.yaml:9+cmd/api/main.go:31",
		"app:cmd/api>svc:postgres postgres :5432 .devcontainer/compose.devcontainer.yaml:8+cmd/api/main.go:20",
		"app:cmd/seed>svc:postgres postgres :5432 .devcontainer/compose.devcontainer.yaml:8+cmd/seed/main.go:12",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}
