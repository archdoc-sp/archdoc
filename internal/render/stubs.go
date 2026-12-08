package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// Stubs are the seven sections archdoc cannot fill, written once and never touched again.
//
// OUT-08: the questions are derived from *this* model rather than copied from a template. A
// generic "describe your quality requirements" gets deleted unread. "Two containers are
// reachable from outside — what is the availability target for each?" gets answered, because it
// is about the reader's own system and archdoc already did the looking-up.
//
// This is the one place the tool asks rather than tells, and the asking is only useful if it is
// specific.

// Stubs returns the human-owned sections, keyed on file name. The caller writes each one **only
// if it does not already exist** — that is the regeneration boundary, and it is the reason these
// are returned separately from Arc42's output rather than alongside it.
// plan says which sections this repository has something to put in — see plan.go; pass Sections()
// for all of them.
func Stubs(m core.Model, plan []Section, meta Meta) map[string]string {
	view := m.Container()

	out := map[string]string{}
	for _, s := range plan {
		if s.Owner != Human {
			continue
		}

		var b strings.Builder
		fmt.Fprintf(&b, "# %d. %s\n\n", s.Number, s.Title)
		b.WriteString("<!-- This file is yours. archdoc created it once and will never change it.\n")
		b.WriteString("     It reads it only to put it in a PDF of the documentation, when someone\n")
		b.WriteString("     downloads one. Delete these prompts as you answer them. -->\n\n")
		b.WriteString(questions(s.Number, m, view))

		out[s.File()] = b.String()
	}

	return out
}

// Questions are the questions a human-owned section raises for this model — the body of its stub,
// regenerated. The app shows them for a section nobody has started, which means it never has to
// open the file a person owns (OUT-03): the questions come from the model, not from the stub.
func Questions(section int, m core.Model) string {
	return questions(section, m, m.Container())
}

// questions are asked under arc42's own sub-sections where the template has them (1, 8, 10), so the
// answers land where an arc42 reader looks for them; numbered gives them the template's numbers.
func questions(section int, m core.Model, view core.Model) string {
	return numbered(section, asked(section, m, view))
}

func asked(section int, m core.Model, view core.Model) string {
	var b strings.Builder

	switch section {
	case 1: // Introduction and Goals
		b.WriteString("archdoc found what this system is *made of*. It cannot find what it is *for*.\n\n")
		b.WriteString("### Requirements Overview\n\n")
		fmt.Fprintf(&b, "- What does **%s** do, in two sentences, for someone who has never seen it?\n", m.Name)
		b.WriteString("- What are the few things it must let people do — its main tasks?\n")
		b.WriteString("\n### Quality Goals\n\n")
		b.WriteString("- What are the top three quality goals? Section 10 is where they get measured.\n")
		b.WriteString("\n### Stakeholders\n\n")
		if actors := kindOf(view, core.Actor); len(actors) > 0 {
			b.WriteString("- Configuration shows something outside reaching in, but not who. Who are the\n")
			b.WriteString("  users, and what are they trying to do?\n")
		}
		b.WriteString("- Who else has a stake in it — who runs it, pays for it, or depends on it — and what do\n")
		b.WriteString("  they expect of this documentation?\n")

	case 2: // Architecture Constraints
		b.WriteString("A constraint is something you could not choose. archdoc sees the result of\n")
		b.WriteString("every choice and cannot tell which were free.\n\n")
		if tech := technologies(view); len(tech) > 0 {
			fmt.Fprintf(&b, "- These technologies are in use: %s. Which were imposed —\n", strings.Join(tech, ", "))
			b.WriteString("  by an existing system, a licence, a team skill, a regulation — and which were chosen?\n")
		}
		b.WriteString("- What may **not** change, and why?\n")

	case 4: // Solution Strategy
		fmt.Fprintf(&b, "The system is split into %d container(s). That split is a decision, and the\n", countContainers(view))
		b.WriteString("configuration records only its outcome.\n\n")
		b.WriteString("- Why this decomposition rather than fewer, larger pieces?\n")
		if stores := kindOf(view, core.Datastore); len(stores) > 1 {
			fmt.Fprintf(&b, "- There are %d data stores (%s). Why more than one?\n",
				len(stores), strings.Join(stores, ", "))
		}
		if ext := kindOf(view, core.External); len(ext) > 0 {
			fmt.Fprintf(&b, "- %s is depended on rather than built. What was the buy-versus-build reasoning?\n",
				strings.Join(ext, ", "))
		}

	case 8: // Cross-cutting Concepts — one sub-section a concept, as arc42 lays them out
		b.WriteString("Concerns that touch every container, and that configuration never names.\n\n")
		b.WriteString("### Authentication and Authorisation\n\n")
		b.WriteString("- Where is identity established, and how does it travel between containers?\n")
		b.WriteString("\n### Logging, Metrics and Tracing\n\n")
		b.WriteString("- Is there a shared approach?\n")
		b.WriteString("\n### Configuration and Secrets\n\n")
		b.WriteString("- How do they reach a running container?\n")
		if stores := kindOf(view, core.Datastore); len(stores) > 0 {
			b.WriteString("\n### Persistence\n\n")
			fmt.Fprintf(&b, "- %s hold state. What is the backup and migration story?\n", strings.Join(stores, ", "))
		}

	case 9: // Architecture Decisions
		b.WriteString("The decisions behind the picture in section 5. Record why, not what — the what\n")
		b.WriteString("is already generated, and git already has the change.\n\n")
		if hidden := excludedNames(m, view); len(hidden) > 0 {
			fmt.Fprintf(&b, "- %s is infrastructure and is not shown as a container. Was that the\n",
				strings.Join(hidden, ", "))
			b.WriteString("  right call for a reader of this document?\n")
		}
		b.WriteString("- Which of the technologies in section 5 were contested, and what lost?\n")
		b.WriteString("- What would you do differently if you started again?\n")

	case 10: // Quality Requirements
		b.WriteString("Goals stated so they can be checked. \"Fast\" is not checkable; \"95th percentile\n")
		b.WriteString("under 200 ms at 500 requests per second\" is.\n\n")
		b.WriteString("### Quality Requirements Overview\n\n")
		b.WriteString("- Beyond the top three goals in section 1.2, which qualities matter, and how much?\n")
		b.WriteString("\n### Quality Scenarios\n\n")
		b.WriteString("- For each quality, a situation and the response it must get, stated so it can be checked.\n")
		if entry := entryPoints(view); len(entry) > 0 {
			fmt.Fprintf(&b, "- %s is reachable from outside the system. What are its availability\n",
				strings.Join(entry, ", "))
			b.WriteString("  and latency targets?\n")
		}
		if stores := kindOf(view, core.Datastore); len(stores) > 0 {
			b.WriteString("- What is the acceptable data loss window if a data store fails?\n")
		}

	case 11: // Risks and Technical Debts
		b.WriteString("What worries you, written down before it happens.\n\n")
		if busy := mostDependedOn(view); busy != "" {
			fmt.Fprintf(&b, "- **%s** has more inbound relationships than anything else in the model.\n", busy)
			b.WriteString("  What happens when it is unavailable?\n")
		}
		if ext := kindOf(view, core.External); len(ext) > 0 {
			fmt.Fprintf(&b, "- %s is outside the system and outside your control. What is the\n",
				strings.Join(ext, ", "))
			b.WriteString("  fallback?\n")
		}
		if lonely := unconnected(view); len(lonely) > 0 {
			fmt.Fprintf(&b, "- %s appears in the model with no relationships at all. Either it is\n",
				strings.Join(lonely, ", "))
			b.WriteString("  genuinely isolated, or its connections are made somewhere configuration cannot\n")
			b.WriteString("  see — which is worth knowing either way.\n")
		}
	}

	return b.String()
}

func kindOf(m core.Model, k core.Kind) []string {
	var out []string
	for _, n := range m.Nodes {
		if n.Kind == k {
			out = append(out, n.Name)
		}
	}
	return out
}

func countContainers(m core.Model) int {
	n := 0
	for _, node := range m.Nodes {
		if node.Kind.Container() {
			n++
		}
	}
	return n
}

func technologies(m core.Model) []string {
	seen := map[string]bool{}
	for _, n := range m.Nodes {
		if n.Technology != "" {
			seen[n.Technology] = true
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out) // Go randomises map iteration; AC-7
	return out
}

func excludedNames(full, view core.Model) []string {
	shown := map[string]bool{}
	for _, n := range view.Nodes {
		shown[n.ID] = true
	}

	var out []string
	for _, n := range full.Nodes {
		if !shown[n.ID] && !n.Kind.Part() {
			out = append(out, n.Name)
		}
	}
	return out
}

// entryPoints are the containers something outside the system reaches directly.
func entryPoints(m core.Model) []string {
	var out []string
	for _, e := range m.Edges {
		from, ok := m.Node(e.From)
		if !ok || from.Kind != core.Actor {
			continue
		}
		if to, ok := m.Node(e.To); ok {
			out = append(out, to.Name)
		}
	}
	return out
}

// mostDependedOn is the crudest possible single-point-of-failure hint, and it is still worth
// asking about: the thing everything talks to is the thing whose failure is worst.
func mostDependedOn(m core.Model) string {
	inbound := map[string]int{}
	for _, e := range m.Edges {
		if from, ok := m.Node(e.From); ok && from.Kind == core.Actor {
			continue // reaching in from outside is not a dependency between containers
		}
		inbound[e.To]++
	}

	best, count := "", 1 // one inbound edge is not a finding
	for _, n := range m.Nodes {
		if inbound[n.ID] > count {
			best, count = n.Name, inbound[n.ID]
		}
	}
	return best
}

// unconnected names elements in the model that nothing reaches and that reach nothing. Immich's
// machine-learning service is the standing example — every service calls it over a URL built at
// runtime, so configuration never declares the link.
func unconnected(m core.Model) []string {
	touched := map[string]bool{}
	for _, e := range m.Edges {
		touched[e.From], touched[e.To] = true, true
	}

	var out []string
	for _, n := range m.Nodes {
		if n.Kind.Container() && !touched[n.ID] {
			out = append(out, n.Name)
		}
	}
	return out
}
