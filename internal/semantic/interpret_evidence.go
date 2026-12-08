package semantic

import (
	"fmt"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The evidence Interpret's requests carry beside the facts (the engine's decisions, "The evidence an
// explanation reads"): what the repository's people wrote — README, documents, tests' names, the words
// its pages show, its code's doc comments — and how each flow forks, read from the code. Each excerpt
// is cited by its ID in the writing request, so a sentence resting on it is shown resting on it.

// How much of each a request carries: enough to say what things are for, bounded so a large
// repository's request stays a size a run affords.
const (
	readmeGiven = 30  // README paragraphs
	docsGiven   = 60  // documents' titles and openings
	testsGiven  = 220 // tests' names
	uiGiven     = 10  // words per page
	failsGiven  = 4   // a system's ways of failing
	exitsGiven  = 14  // a stepped flow's early stops
)

// excerpts are the model's evidence of one kind, in order.
func (s *seeding) excerpts(kind string) []core.Excerpt {
	var out []core.Excerpt
	for _, x := range s.m.Evidence {
		if strings.HasPrefix(x.ID, kind+":") {
			out = append(out, x)
		}
	}
	return out
}

// writtenLines are the README's paragraphs and the documents' openings, cited by their IDs or not.
func (s *seeding) writtenLines(cited bool) []string {
	var out []string
	line := func(x core.Excerpt, n int) string {
		if cited {
			return fmt.Sprintf("[%s] %s", x.ID, clip(x.Text, n))
		}
		return "- " + clip(x.Text, n)
	}
	readme, docs := s.excerpts("readme"), s.excerpts("doc")
	if len(readme)+len(docs) == 0 {
		return nil
	}
	out = append(out, "\n## What its people wrote about it (its README, then its documents' titles and openings)")
	for _, x := range readme[:min(readmeGiven, len(readme))] {
		out = append(out, line(x, 280))
	}
	for _, x := range docs[:min(docsGiven, len(docs))] {
		out = append(out, line(x, 180))
	}
	return out
}

// testLines are the tests' names: behaviours the people who know the code wrote down.
func (s *seeding) testLines(cited bool) []string {
	ts := s.excerpts("test")
	if len(ts) == 0 {
		return nil
	}
	out := []string{"\n## Its tests' names (behaviours its people wrote down; file in brackets)"}
	for _, x := range ts[:min(testsGiven, len(ts))] {
		where := x.Prov.File[strings.LastIndex(x.Prov.File, "/")+1:]
		if cited {
			out = append(out, fmt.Sprintf("[%s] %s (%s)", x.ID, clip(x.Text, 160), where))
		} else {
			out = append(out, fmt.Sprintf("- %s (%s)", clip(x.Text, 160), where))
		}
	}
	return out
}

// pageWords are the words each page shows, by page.
func (s *seeding) pageWords(cited bool) []string {
	byPage := map[string][]core.Excerpt{}
	var order []string
	for _, x := range s.excerpts("ui") {
		if _, ok := byPage[x.Of]; !ok {
			order = append(order, x.Of)
		}
		byPage[x.Of] = append(byPage[x.Of], x)
	}
	if len(order) == 0 {
		return nil
	}
	out := []string{"\n## What its pages show a person (by page)"}
	for _, p := range order {
		var ws []string
		for _, x := range byPage[p][:min(uiGiven, len(byPage[p]))] {
			if cited {
				ws = append(ws, fmt.Sprintf("[%s] %s", x.ID, clip(x.Text, 60)))
			} else {
				ws = append(ws, clip(x.Text, 60))
			}
		}
		out = append(out, fmt.Sprintf("%s: %s", p, strings.Join(ws, "; ")))
	}
	return out
}

// codeLines are the doc comments of each flow's handler and of what it calls first.
func (s *seeding) codeLines() []string {
	cs := s.excerpts("code")
	if len(cs) == 0 {
		return nil
	}
	out := []string{"\n## What the code says each entry point does (doc comments; the entry point after it)"}
	for _, x := range cs {
		out = append(out, fmt.Sprintf("[%s] %s (%s)", x.ID, clip(x.Text, 180), x.Of))
	}
	return out
}

// docsOf are the doc comments of a set of entry points, for a seed's line.
func (s *seeding) docsOf(members []string) []string {
	in := map[string]bool{}
	for _, x := range members {
		in[x] = true
	}
	var out []string
	for _, x := range s.excerpts("code") {
		if in[x.Of] && len(out) < 2 {
			out = append(out, clip(x.Text, 110))
		}
	}
	return out
}

// failsOf are the distinct ways a set of entry points' flows fail, as the code states them.
func (s *seeding) failsOf(members []string) []string {
	flows := map[string]core.Flow{}
	for _, f := range s.m.Flows {
		flows[f.Entry] = f
	}
	seen := map[string]bool{}
	var out []string
	for _, x := range members {
		for _, e := range flows[x].Exits {
			what := clip(e.What, 70)
			if e.Fails && !seen[what] && len(out) < failsGiven {
				seen[what] = true
				out = append(out, what)
			}
		}
	}
	return out
}

// forkNote is what a stepped flow's step is made under, as the line shows it.
func forkNote(st core.Step) string {
	if st.When == "" {
		return ""
	}
	return " (only when " + clip(st.When, 70) + ")"
}

// exitLines are a stepped flow's early stops that come before step i: unnumbered, so the step numbers
// a scenario starts at stay the flow's.
func exitLines(f core.Flow, i int, shown *int) []string {
	var out []string
	for _, x := range f.Exits {
		if x.Before != i || *shown == exitsGiven {
			continue
		}
		*shown++
		mark, how := "↩", "ends early"
		if x.Fails {
			mark, how = "✕", "fails"
		}
		when := ""
		if x.When != "" {
			when = " when " + clip(x.When, 70)
		}
		out = append(out, fmt.Sprintf("   %s%s %s%s: %s", strings.Repeat("  ", x.Depth), mark, how, when, clip(x.What, 80)))
	}
	return out
}
