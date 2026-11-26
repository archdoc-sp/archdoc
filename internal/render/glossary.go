package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The glossary, from the facts: every element the model holds, grouped by what a reader looks one
// up for — what the system keeps, the jobs it runs, its parts, and what is outside it — each with
// what it is, what uses it, and where it is declared. A table's meaning is told by its columns and
// by the flows that write and read it, since a table name alone says little and the code says the
// rest. Terms only a person can define stay in section 8.

func glossarySection(m core.Model, ex *Explanation) string {
	x := indexRuntime(m)
	names := shownNames(m)

	var b strings.Builder
	b.WriteString("Every element the model contains, grouped: what the system keeps, the jobs it runs, its parts, and\n")
	b.WriteString("what is outside it — each with what it is, what uses it, and where it is declared. All of it is read\n")
	b.WriteString("from the code and the configuration. Terms only a person can define belong in section 8.\n")

	b.WriteString(conceptsExplained(ex, m))
	glossaryTables(&b, m, x, names)
	glossaryJobs(&b, m, x)
	glossaryParts(&b, m, names)
	glossaryOutside(&b, m, names)
	return b.String()
}

// shownNames is each node's name as the glossary shows it: with the container it is in when
// another node of the same section has the same name — a package two programs both compile.
func shownNames(m core.Model) map[string]string {
	section := func(n core.Node) string {
		switch n.Kind {
		case core.Table:
			return "keeps"
		case core.External, core.Actor:
			return "outside"
		}
		return "parts"
	}
	count := map[string]int{}
	byID := map[string]core.Node{}
	for _, n := range m.Nodes {
		count[section(n)+"\x00"+n.Name]++
		byID[n.ID] = n
	}
	out := map[string]string{}
	for _, n := range m.Nodes {
		name := n.Name
		if count[section(n)+"\x00"+n.Name] > 1 && n.Parent != "" {
			if p, ok := byID[n.Parent]; ok {
				name += " (in " + p.Name + ")"
			}
		}
		out[n.ID] = name
	}
	return out
}

func sortedNodes(m core.Model, keep func(core.Node) bool, names map[string]string) []core.Node {
	var out []core.Node
	for _, n := range m.Nodes {
		if keep(n) {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if a, c := names[out[i].ID], names[out[j].ID]; a != c {
			return a < c
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// tableUse is, for each table, the flows whose own steps write it and those that only read it.
func tableUse(m core.Model) (writes, reads map[string][]string) {
	writes, reads = map[string][]string{}, map[string][]string{}
	for _, f := range m.Flows {
		parts := participants(f)
		w, r := map[string]bool{}, map[string]bool{}
		for _, s := range f.Steps {
			p := parts[s.To]
			if p.Kind != "table" {
				continue
			}
			key := p.Element
			if key == "" {
				key = "name:" + p.Name
			}
			if s.Call == "reads" {
				r[key] = true
			} else {
				w[key] = true
			}
		}
		for k := range w {
			writes[k] = append(writes[k], f.Entry)
		}
		for k := range r {
			if !w[k] {
				reads[k] = append(reads[k], f.Entry)
			}
		}
	}
	for _, mp := range []map[string][]string{writes, reads} {
		for k := range mp {
			sort.Strings(mp[k])
		}
	}
	return writes, reads
}

func glossaryTables(b *strings.Builder, m core.Model, x runtimeIndex, names map[string]string) {
	tables := sortedNodes(m, func(n core.Node) bool { return n.Kind == core.Table }, names)
	if len(tables) == 0 {
		return
	}
	writes, reads := tableUse(m)
	queried := map[string][]string{} // a table → the components whose queries touch it
	for _, a := range m.Access {
		key := a.Element
		if key == "" {
			continue
		}
		c := a.Component
		if c == "" {
			c = a.Container
		}
		queried[key] = append(queried[key], c)
	}

	b.WriteString("\n### What it keeps\n\n")
	b.WriteString("Each table, with what its columns say and the flows that write and read it — the routes, pages,\n")
	b.WriteString("commands and jobs whose own steps reach it (section 6).\n\n")
	b.WriteString("| Table | What it holds | Written by | Read by | Declared at |\n|---|---|---|---|---|\n")
	for _, t := range tables {
		w := append(append([]string(nil), writes[t.ID]...), writes["name:"+t.Name]...)
		r := append(append([]string(nil), reads[t.ID]...), reads["name:"+t.Name]...)
		wr, rd := x.flowNames(w, 4), x.flowNames(r, 4)
		if wr == "" && rd == "" {
			if q := uniqueNames(queried[t.ID], names); q != "" {
				rd = "no flow reaches it; queried by " + q
			}
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | `%s` |\n", names[t.ID], holds(t, names), dash(wr), dash(rd), t.Prov)
	}
}

// holds is what a table's columns say: how many, its key, and what it points to.
func holds(t core.Node, names map[string]string) string {
	var parts []string
	if t.Description != "" {
		parts = append(parts, cited(t.Description, t.DescProv))
	}
	if len(t.Columns) > 0 {
		var key, refs []string
		for _, c := range t.Columns {
			if c.Primary {
				key = append(key, "`"+c.Name+"`")
			}
			if c.References != "" {
				to := names[c.References]
				if to == "" {
					to = c.References
				}
				refs = append(refs, "`"+to+"`")
			}
		}
		s := fmt.Sprintf("%d %s", len(t.Columns), plural(len(t.Columns), "column", "columns"))
		if len(key) > 0 {
			s += "; its key " + strings.Join(key, ", ")
		}
		if refs = unique(refs); len(refs) > 0 {
			s += "; points to " + strings.Join(refs, ", ")
		}
		parts = append(parts, s)
	}
	if len(parts) == 0 {
		return "Table"
	}
	return strings.Join(parts, " — ")
}

func (x runtimeIndex) flowNames(ids []string, most int) string {
	ids = unique(ids)
	ids = x.ordered(ids)
	var out []string
	for i, id := range ids {
		if i == most {
			out = append(out, fmt.Sprintf("and %d more", len(ids)-most))
			break
		}
		out = append(out, x.title(id))
	}
	return strings.Join(out, ", ")
}

func uniqueNames(ids []string, names map[string]string) string {
	var out []string
	for _, id := range unique(ids) {
		n := names[id]
		if n == "" {
			n = id
		}
		out = append(out, "`"+n+"`")
	}
	return strings.Join(unique(out), ", ")
}

func unique(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range xs {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func glossaryJobs(b *strings.Builder, m core.Model, x runtimeIndex) {
	var jobs []core.Entry
	for _, e := range m.Entries {
		if e.Kind == "job" {
			jobs = append(jobs, e)
		}
	}
	if len(jobs) == 0 {
		return
	}
	sort.Slice(jobs, func(i, j int) bool {
		return jobName(jobs[i]) < jobName(jobs[j]) || (jobName(jobs[i]) == jobName(jobs[j]) && jobs[i].ID < jobs[j].ID)
	})
	b.WriteString("\n### The jobs it runs\n\n")
	b.WriteString("Work that runs out of line — queued by a flow, or started by a schedule.\n\n")
	b.WriteString("| Job | Started by | What it does | Declared at |\n|---|---|---|---|\n")
	for _, e := range jobs {
		who, _ := x.start(e)
		does := "—"
		if f, ok := x.flowOf[e.ID]; ok {
			does = upperFirst(touches(own(f)))
		}
		fmt.Fprintf(b, "| %s | %s | %s | `%s` |\n", jobName(e), who, does, e.Prov)
	}
}

func glossaryParts(b *strings.Builder, m core.Model, names map[string]string) {
	parts := sortedNodes(m, func(n core.Node) bool {
		return n.Kind != core.Table && n.Kind != core.External && n.Kind != core.Actor
	}, names)
	if len(parts) == 0 {
		return
	}
	handles := map[string]map[string]int{} // a container or component → entry kind → count
	for _, e := range m.Entries {
		for _, id := range []string{e.Container, e.Component} {
			if id == "" {
				continue
			}
			if handles[id] == nil {
				handles[id] = map[string]int{}
			}
			handles[id][e.Kind]++
		}
	}
	b.WriteString("\n### Its parts\n\n")
	b.WriteString("What the system is made of: the containers and what runs in them, and the parts of their code.\n\n")
	b.WriteString("| Part | What it is | Declared at |\n|---|---|---|\n")
	for _, n := range parts {
		var says []string
		kind := typeName(n.Kind)
		if n.Technology != "" {
			kind += ", " + n.Technology
		}
		says = append(says, kind)
		if n.Parent != "" {
			if p := names[n.Parent]; p != "" {
				says = append(says, "in "+p)
			}
		}
		if n.Description != "" {
			says = append(says, cited(n.Description, n.DescProv))
		}
		if h := handled(handles[n.ID]); h != "" {
			says = append(says, h)
		}
		if n.UsedBy > 0 {
			says = append(says, fmt.Sprintf("used by %d of the %d others", n.UsedBy, n.Among))
		}
		fmt.Fprintf(b, "| %s | %s | `%s` |\n", names[n.ID], strings.Join(says, " — "), n.Prov)
	}
}

// handled says what entry points a part handles: "handles 12 routes and 2 jobs".
func handled(kinds map[string]int) string {
	if len(kinds) == 0 {
		return ""
	}
	word := map[string][2]string{"http": {"route", "routes"}, "page": {"page", "pages"}, "job": {"job", "jobs"}, "command": {"command", "commands"}}
	var out []string
	for _, k := range []string{"http", "page", "command", "job"} {
		if n := kinds[k]; n > 0 {
			out = append(out, fmt.Sprintf("%d %s", n, plural(n, word[k][0], word[k][1])))
		}
	}
	if len(out) == 0 {
		return ""
	}
	if len(out) > 1 {
		out = append(out[:len(out)-2], out[len(out)-2]+" and "+out[len(out)-1])
	}
	return "handles " + strings.Join(out, ", ")
}

func glossaryOutside(b *strings.Builder, m core.Model, names map[string]string) {
	outside := sortedNodes(m, func(n core.Node) bool { return n.Kind == core.External || n.Kind == core.Actor }, names)
	if len(outside) == 0 {
		return
	}
	b.WriteString("\n### Outside it\n\n")
	b.WriteString("Who reaches in, and the systems it reaches out to — named by the configuration and the code, defined\n")
	b.WriteString("elsewhere.\n\n")
	b.WriteString("| Term | What it is | Declared at |\n|---|---|---|\n")
	for _, n := range outside {
		says := []string{typeName(n.Kind)}
		if n.Description != "" {
			says = append(says, cited(n.Description, n.DescProv))
		}
		var with []string
		for _, e := range m.Edges {
			switch {
			case n.Kind == core.Actor && e.From == n.ID:
				with = append(with, "`"+names[e.To]+"`")
			case n.Kind == core.External && e.To == n.ID:
				with = append(with, "`"+names[e.From]+"`")
			}
		}
		if with = unique(with); len(with) > 0 {
			if n.Kind == core.Actor {
				says = append(says, "reaches "+strings.Join(with, ", "))
			} else {
				says = append(says, "reached by "+strings.Join(with, ", "))
			}
		}
		fmt.Fprintf(b, "| %s | %s | `%s` |\n", names[n.ID], strings.Join(says, " — "), n.Prov)
	}
}
