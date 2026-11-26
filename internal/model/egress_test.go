package model

import (
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// F-61: a service given HTTPS_PROXY reaches the outside through it — the hosts its code names and the
// services a catalog names, from the service or its parts — and NO_PROXY's hosts, and what the
// repository runs, past it.
func TestCallsLeaveThroughTheProxyAServiceIsGiven(t *testing.T) {
	f := &core.FactSet{Name: "x", Source: "compose.yaml", Services: []core.Service{
		{Name: "worker", Evidence: core.Declared, Prov: at(40),
			Endpoints: []core.Endpoint{
				{Var: "HTTPS_PROXY", Scheme: "http", Host: "proxy", Port: 8888, Prov: at(60)},
				{Var: "DATABASE_URL", Scheme: "postgres", Host: "postgres", Port: 5432, Prov: at(58)},
				{Var: "MIRROR_URL", Scheme: "https", Host: "mirror.internal.example", Prov: at(61)},
				{Var: "UPSTREAM_URL", Scheme: "https", Host: "github.com", Prov: at(62)},
			},
			Bypass: []string{"postgres", ".internal.example"},
			Vars:   []core.Var{{Name: "ANTHROPIC_API_KEY", Prov: at(70)}}},
		{Name: "postgres", Image: "postgres:18", Evidence: core.Declared, Prov: at(10)},
		{Name: "proxy", Evidence: core.Declared, Prov: at(30)},
		{Name: "api", Evidence: core.Declared, Prov: at(80),
			Endpoints: []core.Endpoint{{Var: "UPSTREAM_URL", Scheme: "https", Host: "github.com", Prov: at(82)}}},
	}}
	m := Derive(f)
	via := map[string]string{}
	label := map[string]string{}
	for _, e := range m.Edges {
		via[e.From+">"+e.To] = e.Via
		label[e.From+">"+e.To] = e.Label
	}
	for key, want := range map[string]string{
		"svc:worker>ext:github.com":              "svc:proxy",
		"svc:worker>ext:anthropic-api":           "svc:proxy",
		"svc:worker>ext:mirror.internal.example": "",
		"svc:worker>svc:postgres":                "",
		"svc:api>ext:github.com":                 "", // the api is given no proxy
	} {
		if got, ok := via[key]; !ok || got != want {
			t.Errorf("%s: via %q (present %v), want %q", key, got, ok, want)
		}
	}
	if l := label["svc:worker>svc:proxy"]; l != "sends its outside calls through" {
		t.Errorf("the arrow to the proxy says %q", l)
	}
}

func TestNoProxyBypassesByNameSuffixOrAll(t *testing.T) {
	for _, c := range []struct {
		host string
		list []string
		want bool
	}{
		{"github.com", []string{"postgres"}, false},
		{"postgres", []string{"postgres"}, true},
		{"api.example.com", []string{".example.com"}, true},
		{"api.example.com", []string{"example.com"}, true},
		{"notexample.com", []string{"example.com"}, false},
		{"anything", []string{"*"}, true},
		{"", []string{"*"}, false},
	} {
		if got := bypassed(c.host, c.list); got != c.want {
			t.Errorf("%q past %v: %v, want %v", c.host, c.list, got, c.want)
		}
	}
}
