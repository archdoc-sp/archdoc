package model

import (
	"github.com/cruzambrociogl/archdoc/internal/core"
)

// What an application run in development reaches (F-62). An API started in a Dev Container runs in no
// Compose service of the deployment: the Dev Container's Compose service gives it DATABASE_URL and
// the rest, and its code reads them by name — config.Must("DATABASE_URL"). The
// address is the configuration's to state and the reading is the code's: the relationship cites both.
// A variable the code does not name says nothing about it — the Dev Container gives the same
// environment to every program run inside it.
func devEnv(m *core.Model, f *core.FactSet, declared map[string]string, external map[string]core.Node) {
	if len(f.DevContainers) == 0 {
		return
	}
	named := map[string]map[string]core.Literal{} // an application's directory → a name → where its code first names it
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
	index := map[string]int{}
	for i, n := range m.Nodes {
		index[n.ID] = i
	}
	for _, a := range f.Apps {
		from := appID(a)
		i, has := index[from]
		if !a.Role.Container() || a.Deployed != nil || !has {
			continue // a deployed one has its own service's environment
		}
		for _, dc := range f.DevContainers {
			reads := false
			for _, ep := range dc.Endpoints {
				lit, ok := named[a.Dir][ep.Var]
				if !ok {
					continue
				}
				reads = true
				m.Edges = append(m.Edges, core.Edge{From: from, To: target(ep.Host, declared, external, ep.Prov),
					Label: "connects to", Technology: ep.Scheme, Port: ep.Port, Traffic: true,
					Prov: []core.Provenance{ep.Prov, lit.Prov}})
			}
			for _, ep := range dc.Listens {
				_, ok := named[a.Dir][ep.Var]
				reads = reads || ok
			}
			// An application that reads the Dev Container's environment runs in it: on its service's
			// networks, where the views that show where things run place it.
			if reads && len(m.Nodes[i].Networks) == 0 {
				m.Nodes[i].Networks = append([]string(nil), dc.Networks...)
			}
		}
	}
}
