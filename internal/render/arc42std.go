package render

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The chapters follow arc42's template as it is published — its twelve sections and, inside them, its
// own sub-sections in its own words: 3.1 Business Context and 3.2 Technical Context, 5.1 Whitebox
// Overall System and 5.2 Level 2, one runtime scenario a sub-section, 7.1 Infrastructure Level 1. What
// archdoc adds — its evidence tables — sits inside those, a level down. The template is Dr. Peter
// Hruschka's, Dr. Gernot Starke's and its contributors'; the documentation credits it (Arc42Credit).

// Arc42Version is the version of the template the chapters follow.
const Arc42Version = "9.1.3"

// Arc42Credit is the template's credit, as a line of Markdown: what the documentation is structured
// after, and whose it is.
const Arc42Credit = "Structured after [arc42](https://arc42.org), the template for documentation of software and system " +
	"architecture, version " + Arc42Version + " — created, maintained and © by Dr. Peter Hruschka, Dr. Gernot Starke and contributors."

// numbered gives a chapter's sub-sections arc42's numbers: "### Business Context" in chapter 3 becomes
// "### 3.1 Business Context", and a "####" under it "#### 3.1.1 …". A link to a heading follows it to its
// new anchor. Headings inside a fenced block are code, and left alone.
func numbered(chapter int, md string) string {
	lines := strings.Split(md, "\n")
	sub, subsub := 0, 0
	anchors := map[string]string{}
	fenced := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		var title, num string
		switch {
		case strings.HasPrefix(l, "### "):
			sub++
			subsub = 0
			title = strings.TrimPrefix(l, "### ")
			num = fmt.Sprintf("%d.%d", chapter, sub)
			lines[i] = "### " + num + " " + title
		case strings.HasPrefix(l, "#### ") && sub > 0:
			subsub++
			title = strings.TrimPrefix(l, "#### ")
			num = fmt.Sprintf("%d.%d.%d", chapter, sub, subsub)
			lines[i] = "#### " + num + " " + title
		default:
			continue
		}
		anchors["#"+anchor(title)] = "#" + anchor(num+" "+title)
	}
	out := strings.Join(lines, "\n")
	for from, to := range anchors {
		out = strings.ReplaceAll(out, "]("+from+")", "]("+to+")")
	}
	return out
}

var notInAnchor = regexp.MustCompile(`[^\p{L}\p{N}\- _]`)

// anchor is a heading's anchor as GitHub and most Markdown sites make it: lower case, punctuation
// gone, spaces as hyphens.
func anchor(heading string) string {
	s := strings.ToLower(strings.TrimSpace(heading))
	s = notInAnchor.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, " ", "-")
}

// technicalContext is arc42's 3.2: the channels between the system and its partners — which of its
// containers each partner reaches or is reached by, and over what — from the container view, where
// the edges that cross the system's boundary carry their technology.
func technicalContext(m core.Model) string {
	view := m.Container()
	var b strings.Builder
	b.WriteString("\n### Technical Context\n\n")
	b.WriteString("The channels between the system and its partners: which container each one reaches, or is reached\n")
	b.WriteString("by, and over what.\n\n")

	type row struct{ partner, way, container, how, cites string }
	var rows []row
	for _, e := range view.Edges {
		from, ok1 := view.Node(e.From)
		to, ok2 := view.Node(e.To)
		if !ok1 || !ok2 {
			continue
		}
		cites := make([]string, 0, len(e.Prov))
		for _, p := range e.Prov {
			cites = append(cites, "`"+p.String()+"`")
		}
		switch {
		case from.Kind == core.Actor || from.Kind == core.External:
			rows = append(rows, row{from.Name, "reaches in to", to.Name, e.How(), strings.Join(cites, ", ")})
		case to.Kind == core.External || to.Kind == core.Actor:
			rows = append(rows, row{to.Name, "is reached by", from.Name, e.How(), strings.Join(cites, ", ")})
		}
	}
	if len(rows) == 0 {
		b.WriteString("None: no container of this repository is declared to reach, or be reached from, anything outside it.\n")
		return b.String()
	}
	b.WriteString("| Partner | | Container | Technology | Declared at |\n|---|---|---|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", r.partner, r.way, r.container, dash(r.how), dash(r.cites))
	}
	return b.String()
}

// levelTwo is arc42's 5.2: a white box for each container whose code archdoc read — its parts drawn
// (the main ones, for a container too big to draw whole) and listed, with what each handles. Each part
// has its own page in Components.
func levelTwo(m core.Model, meta Meta, ex *Explanation) string {
	ids := m.Components()
	if len(ids) == 0 {
		return ""
	}
	mains := map[string]bool{}
	for _, id := range Mains(m) {
		mains[id] = true
	}
	handles := map[string]map[string]int{}
	for _, e := range m.Entries {
		if e.Component == "" {
			continue
		}
		if handles[e.Component] == nil {
			handles[e.Component] = map[string]int{}
		}
		handles[e.Component][e.Kind]++
	}

	var b strings.Builder
	b.WriteString("\n### Level 2\n\n")
	fmt.Fprintf(&b, "Inside each container whose code archdoc reads: its parts, and which uses which. Every arrow is an\n")
	fmt.Fprintf(&b, "import, cited at its line in `.archdoc/model.json`; [each part](%s) has its own page.\n", ComponentsFile)
	areasShown := false
	for _, id := range ids {
		v := componentView(m, id)
		if mains[id] {
			v = mainView(m, id)
		}
		container, _ := m.Node(id)
		name := container.Name
		if name == "" {
			name = v.Model.Name
		}
		fmt.Fprintf(&b, "\n#### White Box %s\n\n", name)
		b.WriteString(figure(meta, v.Title, v.File+".svg", Mermaid(v.Model, v.Group)))
		if mains[id] {
			b.WriteString("\n*Its main parts: those the most others use. Every part is in the table below.*\n")
		}
		if ex != nil && len(ex.Areas) > 0 && (ex.AreasOf == id || ex.AreasOf == name) {
			b.WriteString(areasExplained(ex))
			areasShown = true
		}
		var parts []core.Node
		for _, n := range m.Nodes {
			if n.Parent == id && n.Kind == core.Component {
				parts = append(parts, n)
			}
		}
		if len(parts) == 0 {
			continue
		}
		b.WriteString("\n| Part | What it is | Declared at |\n|---|---|---|\n")
		for _, n := range sortedNodes(core.Model{Nodes: parts}, func(core.Node) bool { return true }, shownNames(m)) {
			says := []string{typeName(n.Kind)}
			if n.Description != "" {
				says = append(says, cited(n.Description, n.DescProv))
			}
			if h := handled(handles[n.ID]); h != "" {
				says = append(says, h)
			}
			if n.UsedBy > 0 {
				says = append(says, fmt.Sprintf("used by %d of the %d others", n.UsedBy, n.Among))
			}
			fmt.Fprintf(&b, "| %s | %s | `%s` |\n", n.Name, strings.Join(says, " — "), n.Prov)
		}
	}
	if !areasShown {
		b.WriteString(areasExplained(ex))
	}
	return b.String()
}
