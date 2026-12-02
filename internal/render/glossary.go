package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The glossary, from the facts, as arc42 has it: one table of terms and their definitions. Every
// element the model holds is a term — what the system keeps, the jobs it runs, its parts, what is
// outside it — and, where the explanation named them, the domain's own concepts. Each definition says
// what it is, what uses it, and is cited where it is declared; a table's meaning is told by its columns
// and by the flows that write and read it, since a table name alone says little and the code says the
// rest. Terms only a person can define stay in section 8.

// term is one row: the term, its definition, and where it is declared ("" for AI's concepts).
type term struct{ name, says, at string }

func glossarySection(m core.Model, ex *Explanation) string {
	x := indexRuntime(m)
	names := shownNames(m)

	var terms []term
	terms = append(terms, glossaryConcepts(ex, m)...)
	terms = append(terms, glossaryTables(m, x, names)...)
	terms = append(terms, glossaryJobs(m, x)...)
	terms = append(terms, glossaryParts(m, names)...)
	terms = append(terms, glossaryOutside(m, names)...)
	sort.SliceStable(terms, func(i, j int) bool {
		a, c := strings.ToLower(strings.Trim(terms[i].name, "*")), strings.ToLower(strings.Trim(terms[j].name, "*"))
		if a != c {
			return a < c
		}
		return terms[i].at < terms[j].at
	})

	var b strings.Builder
	b.WriteString("The terms this documentation uses for the system, each with its definition: the things it keeps,\n")
	b.WriteString("the jobs it runs, its parts, and what is outside it — what each is, what uses it, and where it is\n")
	b.WriteString("declared, read from the code and the configuration. Terms only a person can define belong in section 8.\n\n")
	if ex != nil && len(ex.Concepts) > 0 {
		b.WriteString(writtenByAI(ex))
	}
	if len(terms) == 0 {
		b.WriteString("None: the model holds no element.\n")
		return b.String()
	}
	b.WriteString("| Term | Definition | Declared at |\n|---|---|---|\n")
	for _, t := range terms {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", t.name, t.says, dash(t.at))
	}
	return b.String()
}

// glossaryConcepts are the domain's things as the explanation named them, each with the tables that
// hold it — AI's words, marked as such.
func glossaryConcepts(ex *Explanation, m core.Model) []term {
	if ex == nil || len(ex.Concepts) == 0 {
		return nil
	}
	name := map[string]string{}
	for _, n := range m.Nodes {
		name[n.ID] = n.Name
	}
	by := ""
	if ex.Model != "" {
		by = " <sup>`model: " + ex.Model + "`</sup>"
	}
	var out []term
	for _, c := range ex.Concepts {
		var ts []string
		for _, t := range c.Members {
			if n, ok := name[t]; ok {
				t = n
			}
			ts = append(ts, "`"+t+"`")
		}
		says := "A concept of the domain — *" + strings.TrimSpace(c.Says) + "*" + by
		if len(ts) > 0 {
			says += " Kept in " + strings.Join(ts, ", ") + "."
		}
		out = append(out, term{name: "**" + c.Name + "**", says: says})
	}
	return out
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

func glossaryTables(m core.Model, x runtimeIndex, names map[string]string) []term {
	tables := sortedNodes(m, func(n core.Node) bool { return n.Kind == core.Table }, names)
	if len(tables) == 0 {
		return nil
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
	var out []term
	for _, t := range tables {
		w := append(append([]string(nil), writes[t.ID]...), writes["name:"+t.Name]...)
		r := append(append([]string(nil), reads[t.ID]...), reads["name:"+t.Name]...)
		wr, rd := x.flowNames(w, 4), x.flowNames(r, 4)
		says := "A table"
		if h := holds(t, names); h != "Table" {
			says += " — " + h
		}
		if wr != "" {
			says += ". Written by " + wr
		}
		if rd != "" {
			says += ". Read by " + rd
		} else if wr == "" {
			if q := uniqueNames(queried[t.ID], names); q != "" {
				says += ". No flow reaches it; queried by " + q
			}
		}
		out = append(out, term{name: names[t.ID], says: says + ".", at: "`" + t.Prov.String() + "`"})
	}
	return out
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

func glossaryJobs(m core.Model, x runtimeIndex) []term {
	var out []term
	for _, e := range m.Entries {
		if e.Kind != "job" {
			continue
		}
		who, _ := x.start(e)
		says := "A job, started by " + who
		if f, ok := x.flowOf[e.ID]; ok {
			says += ". " + upperFirst(touches(own(f)))
		}
		out = append(out, term{name: jobName(e), says: says + ".", at: "`" + e.Prov.String() + "`"})
	}
	return out
}

func glossaryParts(m core.Model, names map[string]string) []term {
	// A folder the by-folder view draws is the same term as the component declared at the same place —
	// in most code each folder is one — so it is defined once, as the component.
	component := map[string]bool{}
	for _, n := range m.Nodes {
		if n.Kind == core.Component {
			component[n.Parent+"\x00"+n.Name+"\x00"+n.Prov.String()] = true
		}
	}
	parts := sortedNodes(m, func(n core.Node) bool {
		if n.Kind == core.Module && component[n.Parent+"\x00"+n.Name+"\x00"+n.Prov.String()] {
			return false
		}
		return n.Kind != core.Table && n.Kind != core.External && n.Kind != core.Actor
	}, names)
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
	var out []term
	for _, n := range parts {
		var says []string
		kind := article(typeName(n.Kind))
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
		out = append(out, term{name: names[n.ID], says: strings.Join(says, " — "), at: "`" + n.Prov.String() + "`"})
	}
	return out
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

func glossaryOutside(m core.Model, names map[string]string) []term {
	outside := sortedNodes(m, func(n core.Node) bool { return n.Kind == core.External || n.Kind == core.Actor }, names)
	var out []term
	for _, n := range outside {
		kind := article(typeName(n.Kind))
		if n.Kind == core.Actor {
			kind += " outside the system"
		}
		says := []string{kind}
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
		out = append(out, term{name: names[n.ID], says: strings.Join(says, " — "), at: "`" + n.Prov.String() + "`"})
	}
	return out
}

// article is a kind as the start of a definition: "Container" → "A container", "External system" →
// "An external system".
func article(kind string) string {
	if kind == "" {
		return ""
	}
	lower := strings.ToLower(kind[:1]) + kind[1:]
	if strings.ContainsRune("aeiou", rune(lower[0])) {
		return "An " + lower
	}
	return "A " + lower
}
