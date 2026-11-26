package model

import (
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// Calls that leave through a proxy (F-61). A service given HTTPS_PROXY=http://proxy:8888 sends what
// it calls outside through that proxy: a worker on a network with no way out reaches GitHub only
// through a proxy beside it. The caller's arrow stays the caller's — it is the worker that clones —
// and records the proxy it leaves through, so that a view of where things run can draw the route. NO_PROXY's hosts go past the proxy, and so does anything the repository
// itself runs: a proxy carries what leaves.

// proxyVars are the variables, in either case, that give a program its outbound proxy. HTTPS_PROXY
// carries what most calls outside are, and is read first.
var proxyVars = []string{"HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "HTTP_PROXY", "http_proxy"}

func egress(m *core.Model, f *core.FactSet, declared map[string]string) {
	outside := map[string]string{} // an external node → the host it is, where it is one
	for _, n := range m.Nodes {
		if n.Kind == core.External {
			outside[n.ID] = strings.TrimPrefix(n.ID, "ext:")
			if n.NameProv.Origin == core.Catalog {
				outside[n.ID] = "" // a service a catalog named: no host to bypass by
			}
		}
	}
	parentOf := map[string]string{}
	for _, n := range m.Nodes {
		if n.Parent != "" {
			parentOf[n.ID] = n.Parent
		}
	}

	for _, s := range f.Services {
		via := ""
		for _, name := range proxyVars {
			for _, e := range s.Endpoints {
				if e.Var == name && via == "" {
					if proxy, ok := declared[e.Host]; ok && proxy != s.Name {
						via = serviceID(proxy)
					}
				}
			}
		}
		if via == "" {
			continue // no proxy, or one the repository does not run: nothing to draw a route through
		}
		caller := serviceID(s.Name)
		for i := range m.Edges {
			e := &m.Edges[i]
			if e.From == caller && e.To == via && e.Label == "connects to" {
				e.Label = "sends its outside calls through" // what the variable says it is for
				continue
			}
			host, out := outside[e.To]
			if !out || !e.Traffic || (e.From != caller && parentOf[e.From] != caller) || bypassed(host, s.Bypass) {
				continue
			}
			e.Via = via
		}
	}
}

// bypassed reports whether NO_PROXY sends a host past the proxy: listed by name, under a listed
// .suffix or bare domain, or everything with *.
func bypassed(host string, list []string) bool {
	if host == "" {
		return false
	}
	for _, b := range list {
		switch {
		case b == "*", b == host:
			return true
		case strings.HasPrefix(b, ".") && strings.HasSuffix(host, b):
			return true
		case strings.HasSuffix(host, "."+b):
			return true
		}
	}
	return false
}
