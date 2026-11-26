package model

import (
	"net/url"
	"strconv"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A web application's development server forwarding a path to another server (F-63): Vite forwards
// /api to 127.0.0.1:8080, and an API is told to listen on :8080 (API_ADDR, in a Dev Container) by a
// variable its code reads. That chain is the evidence the web app calls the API, and the arrow cites
// each link. A forward to a service the repository runs goes to it by name; one to
// this machine goes to the application told to listen on that port, when exactly one is.
func devServer(m *core.Model, f *core.FactSet, declared map[string]string) {
	has := map[string]bool{}
	for _, n := range m.Nodes {
		has[n.ID] = true
	}
	idOf := func(a core.App) string {
		if a.Deployed != nil && has[serviceID(a.Deployed.Service)] {
			return serviceID(a.Deployed.Service)
		}
		return appID(a)
	}

	// Who listens on which port in development: a Dev Container's listen address, read by an
	// application's code.
	type listener struct {
		id   string
		prov []core.Provenance
	}
	listening := map[int][]listener{}
	named := map[string]map[string]core.Literal{}
	for _, src := range f.Sources {
		for _, file := range src.Files {
			for _, l := range file.Env {
				if named[src.App] == nil {
					named[src.App] = map[string]core.Literal{}
				}
				if _, seen := named[src.App][l.Value]; !seen {
					named[src.App][l.Value] = l
				}
			}
		}
	}
	for _, dc := range f.DevContainers {
		for _, ep := range dc.Listens {
			for _, a := range f.Apps {
				if lit, ok := named[a.Dir][ep.Var]; ok && a.Deployed == nil && has[appID(a)] {
					listening[ep.Port] = append(listening[ep.Port], listener{appID(a), []core.Provenance{ep.Prov, lit.Prov}})
				}
			}
		}
	}

	for _, a := range f.Apps {
		if a.Serve == nil || !has[idOf(a)] {
			continue
		}
		from := idOf(a)
		for _, fw := range a.Serve.Forwards {
			u, err := url.Parse(fw.Target)
			if err != nil || u.Hostname() == "" {
				continue
			}
			port, _ := strconv.Atoi(u.Port())
			to, cites := "", []core.Provenance{fw.Prov}
			switch host := u.Hostname(); {
			case declared[host] != "":
				to = serviceID(declared[host])
			case loopback[host] && len(listening[port]) == 1:
				to = listening[port][0].id
				cites = append(cites, listening[port][0].prov...)
				// This machine is the listener's: the dev server runs where the program it reaches does.
				placeBeside(m, from, to)
			}
			if to == "" || to == from {
				continue // a server this repository does not say it runs, or one it cannot tell apart
			}
			m.Edges = append(m.Edges, core.Edge{From: from, To: to, Label: "calls", Technology: u.Scheme, Port: port,
				Traffic: true, Prov: cites})
		}
		// The port the server listens on stays off the person's arrow: it is where the app is served
		// while it is written, and a shipped app is served elsewhere — the engine's by archdoc serve.
	}
}

// loopback names this machine: a development server forwarding there reaches a program beside it.
var loopback = map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true, "0.0.0.0": true}

// placeBeside puts a node on the networks of the one it runs beside, when it has none of its own.
func placeBeside(m *core.Model, id, beside string) {
	var nets []string
	for _, n := range m.Nodes {
		if n.ID == beside {
			nets = n.Networks
		}
	}
	for i := range m.Nodes {
		if m.Nodes[i].ID == id && len(m.Nodes[i].Networks) == 0 && len(nets) > 0 {
			m.Nodes[i].Networks = append([]string(nil), nets...)
		}
	}
}
