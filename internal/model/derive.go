// Package model turns facts into a graph.
//
// It is the seam where the two halves of the pipeline meet: everything above it reads files,
// everything below it draws. Nothing here touches the disk or the network, and nothing here
// invents a node — every node and every edge is built from a fact that already carried the line
// proving it.
package model

import (
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The actor is a single node rather than one per entry point. A published port proves that
// something outside reaches in; it does not say who, or that two ports mean two audiences.
const actorID = "actor:user"

// Derive builds the model from a FactSet. One model — the C4 levels are projections over it,
// not separate derivations.
func Derive(f *core.FactSet) core.Model {
	m := core.Model{Name: f.Name, Source: f.Source, Networks: f.Networks}
	if m.Source == "" {
		// No Compose file: the model is built from the applications' manifests alone.
		var manifests []string
		for _, a := range f.Apps {
			if a.Role.Container() {
				manifests = append(manifests, a.Manifest)
			}
		}
		m.Source = strings.Join(manifests, ", ")
	}

	// A host names a declared service if it matches the service key or any name that service
	// also answers to. Without alias resolution a real container is drawn twice — once as
	// itself, once as a stranger the repository appears to depend on.
	declared := make(map[string]string, len(f.Services))
	for _, s := range f.Services {
		declared[s.Name] = s.Name
	}
	for _, s := range f.Services {
		for _, a := range s.Aliases {
			if _, taken := declared[a]; !taken {
				declared[a] = s.Name
			}
		}
	}

	// A service built from an application's code is that application, whatever serves it: a
	// frontend's last stage is often nginx, and calling it a proxy would hide the app (F-59).
	runsApp := map[string]bool{}
	for _, a := range f.Apps {
		if a.Deployed != nil {
			runsApp[a.Deployed.Service] = true
		}
	}

	for _, s := range f.Services {
		kind, tech, techProv := classify(s.Image)
		if s.Image == "" && s.Runs != nil && !runsApp[s.Name] {
			kind, tech, techProv = classifyProgram(*s.Runs)
		}

		nets := make([]string, 0, len(s.Networks))
		for _, n := range s.Networks {
			nets = append(nets, n.Name)
		}

		m.Nodes = append(m.Nodes, core.Node{
			ID:         serviceID(s.Name),
			Name:       s.Name,
			Kind:       kind,
			Technology: tech,
			TechProv:   techProv,
			Evidence:   core.Declared,
			Networks:   nets,
			Prov:       s.Prov,
		})
	}

	// Applications found by their manifests (F-02). One the deployed Compose file runs — tied by
	// a build line, or by an exact name — enriches that service with its code; any other is a
	// container of its own, which is how a repository with no Compose file gets a diagram at all.
	byID := map[string]int{}
	for i, n := range m.Nodes {
		byID[n.ID] = i
	}
	for _, a := range f.Apps {
		if !a.Role.Container() {
			continue
		}
		tech := a.Framework
		if a.Language != "" {
			tech = strings.TrimPrefix(tech+" · "+a.Language, " · ")
		}
		// With no framework recognised the technology is the language alone, and what says so is
		// the manifest itself: a go.mod is Go.
		techProv := a.FrameworkProv
		if !techProv.Known() {
			techProv = a.Prov
		}
		if a.Deployed != nil {
			if i, ok := byID[serviceID(a.Deployed.Service)]; ok {
				n := &m.Nodes[i]
				n.Dir, n.DirProv = a.Dir, a.Deployed.Prov
				n.Role = string(a.Role)
				if n.Technology == "" {
					n.Technology, n.TechProv = tech, techProv
				}
				if n.Description == "" && a.Description != "" {
					n.Description, n.DescProv = a.Description, a.DescProv
				}
				continue
			}
		}
		m.Nodes = append(m.Nodes, core.Node{
			ID:         appID(a),
			Name:       a.Name,
			Kind:       core.Application,
			Technology: tech,
			TechProv:   techProv,
			Evidence:   core.Declared,
			Dir:        a.Dir,
			DirProv:    a.Prov,
			Role:       string(a.Role),
			Prov:       a.Prov,
			// The manifest's own words, when it has them.
			Description: a.Description,
			DescProv:    a.DescProv,
		})
	}

	// What the system is for, in the repository's own words: its root manifest's description.
	for _, a := range f.Apps {
		if a.Dir == "." && a.Description != "" && m.Description == "" {
			m.Description, m.DescProv = a.Description, a.DescProv
		}
	}

	componentOf := components(&m, f.Sources)
	tables(&m, f.Sources)
	springData(f.Sources)

	external := map[string]core.Node{}
	var actor *core.Node

	for _, s := range f.Services {
		from := serviceID(s.Name)

		// depends_on states a relationship without saying what flows along it. The label
		// stays dull on purpose: this is a deterministic fact, and making it read well is
		// the semantic layer's job, not extraction's.
		for _, d := range s.DependsOn {
			if _, ok := declared[d.Service]; !ok {
				continue // a dependency on something not in this file is not ours to draw
			}
			m.Edges = append(m.Edges, core.Edge{
				From:  from,
				To:    serviceID(d.Service),
				Label: "depends on",
				Prov:  []core.Provenance{d.Prov},
			})
		}

		for _, e := range s.Endpoints {
			to := target(e.Host, declared, external, e.Prov)

			m.Edges = append(m.Edges, core.Edge{
				From:       from,
				To:         to,
				Label:      "connects to",
				Technology: e.Scheme,
				Port:       e.Port,
				Traffic:    true,
				Prov:       []core.Provenance{e.Prov},
			})
		}

		// A published port is declared evidence that something outside the system reaches
		// in. It is the only actor evidence configuration offers.
		for _, p := range s.Ports {
			if actor == nil {
				actor = &core.Node{
					ID:       actorID,
					Name:     "User",
					Kind:     core.Actor,
					Evidence: core.Declared,
					Prov:     p.Prov,
				}
			}
			m.Edges = append(m.Edges, core.Edge{
				From:    actorID,
				To:      from,
				Label:   "reaches",
				Traffic: true,
				Prov:    []core.Provenance{p.Prov},
			})
		}
	}

	// Routes are the gateway's own configuration saying where traffic goes. depends_on says a
	// gateway starts after a service; only a route says it reaches one.
	for _, r := range f.Routes {
		from, ok := declared[r.Gateway]
		if !ok {
			continue
		}
		m.Edges = append(m.Edges, core.Edge{
			From:    serviceID(from),
			To:      target(r.Target, declared, external, r.Prov),
			Label:   "routes to",
			Traffic: true,
			Prov:    []core.Provenance{r.Prov},
		})
	}

	devEnv(&m, f, declared, external)

	if actor != nil {
		m.Nodes = append(m.Nodes, *actor)
	}
	for _, id := range sortedKeys(external) {
		m.Nodes = append(m.Nodes, external[id])
	}

	fromCode(&m, f.Sources, componentOf, declared)
	starters(&m, f)
	keys(&m, f)
	calls := apiCalls(&m, f)
	people(&m, f)
	devServer(&m, f, declared)
	tableOf := shareTables(&m)
	flows(&m, f.Sources, componentOf, tableOf)
	pageCalls(&m, f, componentOf, calls)
	evidence(&m, f)
	chains(&m)
	access(&m, f.Sources, componentOf, tableOf)
	dependencies(&m, f, componentOf)
	manifests(&m, f)
	egress(&m, f, declared)

	return m.Normalise()
}

// target resolves a hostname to the node it names, creating an external node when the
// repository never declared it. That is the evidence rule doing double duty: referenced is also
// where C4 draws the system boundary.
func target(host string, declared map[string]string, external map[string]core.Node, prov core.Provenance) string {
	if name, ok := declared[host]; ok {
		return serviceID(name)
	}

	id := externalID(host)
	if _, seen := external[id]; !seen {
		external[id] = core.Node{
			ID:       id,
			Name:     host,
			Kind:     core.External,
			Evidence: core.Referenced,
			Prov:     prov,
		}
	}
	return id
}

func serviceID(name string) string { return "svc:" + name }

// appID is an application's identity: where it is, or — at the root, where "." says nothing and
// reads badly in every ID and file name built on it — what it is called.
func appID(a core.App) string {
	if a.Dir != "." {
		return "app:" + a.Dir
	}
	var b strings.Builder
	for _, r := range strings.ToLower(a.Name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	if name := strings.Trim(b.String(), "-."); name != "" {
		return "app:" + name
	}
	return "app:root"
}
func externalID(host string) string { return "ext:" + host }

// sortedKeys exists for the same reason as every other sort in this codebase: Go randomises map
// iteration, and AC-7 requires five runs to produce byte-identical output.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
