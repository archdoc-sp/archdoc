package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc"
)

// show answers a coding agent's question about one thing — an element, a route and its flow, or a
// file — for archdoc mcp's show tool; a person opens it in the app (it was a command of its own until
// 23 Nov 2026). Read from the committed model, so it says what a part of the system is and where that
// is proven. Every line it prints
// is a fact with its citation, or is marked as a model's (◇).
func show(e env, args []string) error {
	fs := flags("show")
	asJSON := fs.Bool("json", false, "print what was found as JSON")
	positional, err := parse(e, fs, args, nil)
	if err != nil {
		return err
	}
	if len(positional) < 2 {
		return usagef("show needs a path and what to show: an element, a route such as \"POST /api/assets\", or a file")
	}
	root, query := positional[0], strings.Join(positional[1:], " ")
	m, ok, err := archdoc.CommittedModel(root)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s is not documented yet — run archdoc . there first", absolute(root))
	}

	found := archdoc.Find(m, root, query)
	switch {
	case len(found) == 0:
		return fmt.Errorf("nothing in %s is called %q — try part of a name, a route such as \"GET /api/users\", or a file path", m.Name, query)
	case len(found) > 1:
		fmt.Fprintf(e.out, "%q matches %d things — name one:\n\n", query, len(found))
		for i, f := range found {
			if i == 15 {
				fmt.Fprintf(e.out, "  … and %d more\n", len(found)-15)
				break
			}
			fmt.Fprintf(e.out, "  %-40s %s\n", f.Key, f.What)
		}
		return fmt.Errorf("%q names %d things — ask again with one of the ids above", query, len(found))
	}
	f := found[0]
	if *asJSON {
		return printJSON(e.out, matchJSON(f, m))
	}
	printMatch(e.out, f, m)
	return nil
}

func printMatch(out io.Writer, f archdoc.Match, m archdoc.Model) {
	switch {
	case f.Entry != nil:
		printEntry(out, m, *f.Entry)
	case f.File != "":
		fmt.Fprintf(out, "%s\n  in component %s, %s\n", f.File, f.Node.Name, archdoc.KindWords(m, *f.Node))
		var here []archdoc.Entry
		for _, en := range m.Entries {
			if en.Prov.File == f.File {
				here = append(here, en)
			}
		}
		if len(here) > 0 {
			fmt.Fprintf(out, "\ndeclares %d way(s) in:\n", len(here))
			for i, en := range here {
				if i == 20 {
					fmt.Fprintf(out, "  … and %d more\n", len(here)-20)
					break
				}
				fmt.Fprintf(out, "  %-7s %-50s %s\n", en.Method, en.Path, cite(en.Prov))
			}
		}
		fmt.Fprintln(out)
		printNode(out, m, *f.Node)
	default:
		printNode(out, m, *f.Node)
	}
}

func printNode(out io.Writer, m archdoc.Model, n archdoc.Node) {
	fmt.Fprintf(out, "%s  [%s", n.Name, archdoc.KindWords(m, n))
	if n.Technology != "" {
		fmt.Fprintf(out, " · %s", n.Technology)
	}
	fmt.Fprintf(out, "]\n  id %s · declared at %s", n.ID, cite(n.Prov))
	if n.Evidence == archdoc.Referenced {
		fmt.Fprint(out, " — referred to there, not defined by this repository")
	}
	fmt.Fprintln(out)
	if n.Description != "" {
		fmt.Fprintf(out, "  %s%s\n", interpreted(n.DescProv), n.Description)
	}
	if n.Dir != "" {
		fmt.Fprintf(out, "  code in %s\n", n.Dir)
	}
	if len(n.Files) > 0 && n.Lines > 0 { // a table names its file, and counts no lines
		fmt.Fprintf(out, "  %d file(s), %d lines\n", len(n.Files), n.Lines)
	}

	name := func(id string) string {
		if x, ok := m.Node(id); ok {
			return x.Name
		}
		return id
	}
	var uses, usedBy []archdoc.Edge
	for _, e := range m.Edges {
		if e.From == n.ID {
			uses = append(uses, e)
		}
		if e.To == n.ID {
			usedBy = append(usedBy, e)
		}
	}
	// A relationship is shown by the other end's name, and its label where it says more than "uses":
	// every arrow between components is a use, so the header says it once.
	rel := func(head string, es []archdoc.Edge, other func(archdoc.Edge) string) {
		if len(es) == 0 {
			return
		}
		sort.SliceStable(es, func(i, j int) bool { return es[i].Weight > es[j].Weight })
		fmt.Fprintf(out, "\n%s (%d):\n", head, len(es))
		for i, e := range es {
			if i == 12 {
				fmt.Fprintf(out, "  … and %d more\n", len(es)-12)
				break
			}
			text := name(other(e))
			if e.Label != "" && e.Label != "uses" {
				text += " — " + interpreted(e.LabelProv) + e.Label
			}
			if e.Weight > 1 {
				text += fmt.Sprintf(" (%d imports)", e.Weight)
			}
			at := ""
			if len(e.Prov) > 0 {
				at = cite(e.Prov[0])
			}
			fmt.Fprintf(out, "  %-56s %s\n", text, at)
		}
	}
	rel("uses", uses, func(e archdoc.Edge) string { return e.To })
	rel("used by", usedBy, func(e archdoc.Edge) string { return e.From })

	if n.Kind == archdoc.Table {
		fmt.Fprintf(out, "\ncolumns (%d):\n", len(n.Columns))
		for _, c := range n.Columns {
			mark := ""
			if c.Primary {
				mark = " PK"
			}
			if c.References != "" {
				mark += " → " + name(c.References)
			}
			fmt.Fprintf(out, "  %-28s %-16s %-14s %s\n", c.Name, c.Type, strings.TrimSpace(mark), cite(c.Prov))
		}
	}

	var handles []archdoc.Entry
	for _, e := range m.Entries {
		if e.Component == n.ID {
			handles = append(handles, e)
		}
	}
	if len(handles) > 0 {
		fmt.Fprintf(out, "\nhandles %d way(s) in — show \"METHOD /path\" follows one:\n", len(handles))
		for i, e := range handles {
			if i == 15 {
				fmt.Fprintf(out, "  … and %d more\n", len(handles)-15)
				break
			}
			fmt.Fprintf(out, "  %-7s %-50s %s\n", e.Method, e.Path, cite(e.Prov))
		}
	}

	var data []archdoc.Access
	for _, a := range m.Access {
		if a.Component == n.ID || a.Element == n.ID {
			data = append(data, a)
		}
	}
	if len(data) > 0 {
		head := "tables its code queries"
		if n.Kind == archdoc.Table {
			head = "queried by"
		}
		fmt.Fprintf(out, "\n%s:\n", head)
		for _, a := range data {
			who := a.Table
			if n.Kind == archdoc.Table {
				who = name(a.Component)
			}
			fmt.Fprintf(out, "  %-8s %-40s %3d× · first at %s\n", a.Op, who, a.Count, cite(a.Prov[0]))
		}
	}

	for _, x := range m.Explanations {
		if x.Element != n.ID {
			continue
		}
		fmt.Fprintf(out, "\nwhat it does — ◇ written by %s from the facts it cites", x.Prov.Note)
		if x.Stale {
			fmt.Fprint(out, "; those facts have since changed")
		}
		fmt.Fprintln(out, ":")
		for _, c := range x.Claims {
			var at []string
			for _, p := range c.Cites {
				at = append(at, cite(p))
			}
			fmt.Fprintf(out, "  ◇ %s\n      %s\n", c.Text, strings.Join(at, " · "))
		}
	}
}

func printEntry(out io.Writer, m archdoc.Model, en archdoc.Entry) {
	fmt.Fprintf(out, "%s %s  [%s in %s]\n", en.Method, en.Path, en.Kind, nameOf(m, en.Container))
	if en.Summary != "" {
		fmt.Fprintf(out, "  %q — the code's own description, %s\n", en.Summary, cite(en.SummaryProv))
	}
	fmt.Fprintf(out, "  handled by %s, declared at %s\n", en.Handler, cite(en.Prov))
	if en.Component != "" {
		fmt.Fprintf(out, "  in component %s\n", nameOf(m, en.Component))
	}
	if en.PathNote != "" {
		fmt.Fprintf(out, "  path: %s\n", en.PathNote)
	}
	for _, f := range m.Flows {
		if f.Entry != en.ID {
			continue
		}
		label := map[string]string{}
		for _, p := range f.Participants {
			switch p.Kind {
			case "table":
				label[p.ID] = "table " + p.Name
			case "job":
				label[p.ID] = "job " + p.Name
			case "unresolved":
				label[p.ID] = "? an address computed at run time"
			default:
				label[p.ID] = p.Name
			}
		}
		fmt.Fprintf(out, "\nflow — %d step(s) through %d participant(s), followed by name through the code:\n", len(f.Steps), len(f.Participants))
		for i, s := range f.Steps {
			text := fmt.Sprintf("%s%s → %s", strings.Repeat("  ", s.Depth), label[s.From], label[s.To])
			if s.Call != "" && !strings.HasPrefix(s.To, "table:") && s.Call != "queues" {
				text += "." + s.Call
			} else if s.Call != "" {
				text = fmt.Sprintf("%s%s %s %s", strings.Repeat("  ", s.Depth), label[s.From], s.Call, strings.TrimPrefix(strings.TrimPrefix(label[s.To], "table "), "job "))
			}
			fmt.Fprintf(out, "%3d  %-64s %s\n", i+1, text, cite(s.Prov))
			if s.Note != "" {
				fmt.Fprintf(out, "     %s%s\n", strings.Repeat("  ", s.Depth), s.Note)
			}
		}
		if f.Cut {
			fmt.Fprintln(out, "     … cut here: the flow goes deeper or longer than archdoc follows")
		}
		return
	}
	if en.Kind == "http" || en.Kind == "job" {
		fmt.Fprintln(out, "\nno flow: nothing the handler calls could be followed to a class, a table or a call that leaves")
	}
}

func matchJSON(f archdoc.Match, m archdoc.Model) any {
	switch {
	case f.Entry != nil:
		var flow *archdoc.Flow
		for i := range m.Flows {
			if m.Flows[i].Entry == f.Entry.ID {
				flow = &m.Flows[i]
			}
		}
		return map[string]any{"route": f.Entry, "flow": flow}
	case f.File != "":
		return map[string]any{"file": f.File, "component": f.Node}
	}
	var access []archdoc.Access
	for _, a := range m.Access {
		if a.Component == f.Node.ID || a.Element == f.Node.ID {
			access = append(access, a)
		}
	}
	var explanation *archdoc.Explanation
	for i := range m.Explanations {
		if m.Explanations[i].Element == f.Node.ID {
			explanation = &m.Explanations[i]
		}
	}
	return map[string]any{"element": f.Node, "access": access, "explanation": explanation}
}
