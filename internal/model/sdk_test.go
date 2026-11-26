package model

import (
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// F-60: a Go client library is matched by its module path — the module, or a package inside it, at any
// major version — and an object store's or a sign-in library is not matched at all.
func TestGoClientLibrariesNameTheirService(t *testing.T) {
	for pkg, want := range map[string]string{
		"github.com/anthropics/anthropic-sdk-go":        "Anthropic API",
		"github.com/anthropics/anthropic-sdk-go/option": "Anthropic API",
		"github.com/openai/openai-go/v2/responses":      "OpenAI API",
		"github.com/stripe/stripe-go/v82":               "Stripe",
		"go.opentelemetry.io/otel/exporters/otlp":       "Telemetry collector (OpenTelemetry)",
		"github.com/minio/minio-go/v7":                  "",
		"github.com/coreos/go-oidc/v3/oidc":             "",
		"github.com/anthropics/anthropic-sdk-gopher":    "",
	} {
		s, _ := lookupSDK(pkg)
		if s.system != want {
			t.Errorf("%s: %q, want %q", pkg, s.system, want)
		}
	}
}

// F-60: a service given a known service's key reaches that service, cited at the line that sets the
// key, the catalog named for what the key is for — and a library naming the same service is the same
// node, not a second one.
func TestAKeyNamesTheServiceItIsFor(t *testing.T) {
	key := core.Provenance{File: "compose.yaml", Line: 12}
	f := &core.FactSet{Name: "x", Source: "compose.yaml", Services: []core.Service{
		{Name: "worker", Evidence: core.Declared, Prov: at(40), Vars: []core.Var{
			{Name: "ANTHROPIC_API_KEY", Prov: key}, {Name: "DATABASE_URL", Prov: at(58)}}},
		{Name: "explainer", Evidence: core.Declared, Prov: at(80)},
	}, Sources: []core.Source{{App: "explainer", Files: []core.SourceFile{{Path: "explainer/main.go", Language: "Go",
		Imports: []core.Import{{Spec: "github.com/anthropics/anthropic-sdk-go", Package: "github.com/anthropics/anthropic-sdk-go",
			How: core.ByPackage, Prov: core.Provenance{File: "explainer/main.go", Line: 9}}}}}}},
		Apps: []core.App{{Name: "explainer", Dir: "explainer", Role: core.RoleService, Language: "Go",
			Prov: core.Provenance{File: "explainer/go.mod", Line: 1}, Deployed: &core.Deployment{Service: "explainer", Prov: at(80)}}}}
	m := Derive(f)

	nodes := 0
	for _, n := range m.Nodes {
		if n.Name == "Anthropic API" {
			nodes++
		}
	}
	if nodes != 1 {
		t.Fatalf("%d nodes for the Anthropic API, want 1", nodes)
	}
	var found bool
	for _, e := range m.Edges {
		if e.From == "svc:worker" && e.To == "ext:anthropic-api" {
			found = true
			if e.Label != "calls a model at" || e.LabelProv.Note != "key: ANTHROPIC_API_KEY" || len(e.Prov) != 1 || e.Prov[0] != key {
				t.Errorf("the worker's arrow: %+v", e)
			}
		}
		if e.To == "ext:anthropic-api" && e.From != "svc:worker" && e.From != "svc:explainer" {
			t.Errorf("an arrow from %s", e.From)
		}
	}
	if !found {
		t.Error("the worker given ANTHROPIC_API_KEY has no arrow to the Anthropic API")
	}
}
