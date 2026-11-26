package render

import (
	"fmt"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The documents carry the explanation. What Enhance with AI wrote about the whole system — the thesis,
// the features as processes, the concepts, the areas, the scenarios, the review — goes into the
// generated sections that ask for it, each block marked Written by AI and each sentence with what it
// rests on; and the four chapters a person owns that the code can show get a draft beside them, in a
// file of archdoc's own, never in theirs. It is written from the explanation archdoc keeps, and only
// when that explanation is of this very architecture, so a run that does not enhance writes the same
// bytes, and an architecture that changed shows none until someone enhances again.

// Explanation is what the explanation of the whole system wrote, as the documents carry it. The
// renderer reads nothing else of the AI's; nil is no explanation for this architecture.
type Explanation struct {
	// Model is who wrote it: "claude-haiku-5-5", "gpt-oss:20b".
	Model     string
	Thesis    Said
	Features  []Process
	Concepts  []Group
	Areas     []Group
	AreasOf   string // the container the areas divide
	Scenarios []Walk
	Review    []Point
}

// Said is one of AI's sentences, and the facts it rests on, by their IDs.
type Said struct {
	Text  string
	Cites []string
}

// Process is a feature, as a process: its name and line, what starts it and what it ends in, and,
// where its own request told it, what it does along Flow, how it fails and what it sets off.
type Process struct {
	Name, Says, Starts, Ends string
	Flow                     string
	Overview                 Said
	Steps                    []string
	Fails, Background        Said
}

// Group is a concept or an area: its name, one sentence, what it holds.
type Group struct {
	Name, Says string
	Members    []string
	Everywhere bool
}

// Walk is a scenario: one example of a feature, along Flow.
type Walk struct {
	Title, Moment, Feature, Flow string
	Steps                        []string
}

// Point is one point of the review.
type Point struct {
	Kind string // "observation" or "question"
	Said
}

// writtenByAI opens every block of AI's: who wrote it, and how to read it.
func writtenByAI(ex *Explanation) string {
	by := ""
	if ex.Model != "" {
		by = " (" + ex.Model + ")"
	}
	return fmt.Sprintf("*◇ Written by AI%s on top of the facts archdoc proved — each sentence names the facts it rests on. "+
		"Regenerated when someone enhances again.*\n\n", by)
}

// restsOn is a sentence's citations, as a reader follows them.
func restsOn(cites []string) string {
	if len(cites) == 0 {
		return ""
	}
	var out []string
	for _, c := range cites[:min(6, len(cites))] {
		out = append(out, "`"+c+"`")
	}
	more := ""
	if len(cites) > 6 {
		more = fmt.Sprintf(" and %d more", len(cites)-6)
	}
	return " — *rests on* " + strings.Join(out, ", ") + more
}

func (s Said) line() string { return strings.TrimSpace(s.Text) + restsOn(s.Cites) }

// contextExplained is the context section's opening: what the system is, in the thesis's words.
func contextExplained(ex *Explanation) string {
	if ex == nil || ex.Thesis.Text == "" {
		return ""
	}
	return "### What it is\n\n" + writtenByAI(ex) + ex.Thesis.line() + "\n\n"
}

// areasExplained is the building blocks' grouping of one container's parts by responsibility.
func areasExplained(ex *Explanation) string {
	if ex == nil || len(ex.Areas) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n### Its areas\n\nThe parts of `%s`, grouped by what they are responsible for.\n\n", ex.AreasOf)
	b.WriteString(writtenByAI(ex))
	for _, a := range ex.Areas {
		used := ""
		if a.Everywhere {
			used = " Nearly every other part uses it."
		}
		fmt.Fprintf(&b, "- **%s** — %s%s (%s)\n", a.Name, strings.TrimSpace(a.Says), used, plural(len(a.Members), "1 part", fmt.Sprintf("%d parts", len(a.Members))))
	}
	return b.String()
}

// conceptsExplained is the glossary's opening: the domain's things, each a group of tables.
func conceptsExplained(ex *Explanation, m core.Model) string {
	if ex == nil || len(ex.Concepts) == 0 {
		return ""
	}
	name := map[string]string{}
	for _, n := range m.Nodes {
		name[n.ID] = n.Name
	}
	var b strings.Builder
	b.WriteString("\n### Its concepts\n\nThe things the system keeps, as its users would name them, each with the tables that hold it.\n\n")
	b.WriteString(writtenByAI(ex))
	for _, c := range ex.Concepts {
		var ts []string
		for _, t := range c.Members {
			if n, ok := name[t]; ok {
				t = n
			}
			ts = append(ts, "`"+t+"`")
		}
		fmt.Fprintf(&b, "- **%s** — %s Tables: %s.\n", c.Name, strings.TrimSpace(c.Says), strings.Join(ts, ", "))
	}
	return b.String()
}

// toldOf is what AI wrote along one flow, for the runtime view to say above its diagram: the process
// told along it, and the examples walked along it.
func toldOf(ex *Explanation, flow string) string {
	if ex == nil {
		return ""
	}
	var b strings.Builder
	for _, f := range ex.Features {
		if f.Flow == flow && f.Overview.Text != "" {
			fmt.Fprintf(&b, "**%s** — %s\n\n", f.Name, f.Overview.line())
			for _, st := range f.Steps {
				fmt.Fprintf(&b, "1. %s\n", st)
			}
			if len(f.Steps) > 0 {
				b.WriteString("\n")
			}
		}
	}
	for _, w := range ex.Scenarios {
		if w.Flow == flow {
			b.WriteString(walkText(w))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return writtenByAI(ex) + b.String()
}

func walkText(w Walk) string {
	var b strings.Builder
	fmt.Fprintf(&b, "*An example: %s*", strings.TrimSuffix(strings.TrimSpace(w.Title), "."))
	if w.Moment != "" {
		fmt.Fprintf(&b, " — %s", strings.TrimSuffix(strings.TrimSpace(w.Moment), "."))
	}
	b.WriteString(".\n\n")
	for _, st := range w.Steps {
		fmt.Fprintf(&b, "1. %s\n", st)
	}
	b.WriteString("\n")
	return b.String()
}

// processesExplained is the runtime view's account of the processes whose flows it did not tell in
// full: each feature's line and its account, and the examples walked along them.
func processesExplained(ex *Explanation, told map[string]bool) string {
	if ex == nil {
		return ""
	}
	var b strings.Builder
	for _, f := range ex.Features {
		if told[f.Flow] {
			continue
		}
		fmt.Fprintf(&b, "\n#### %s\n\n%s", f.Name, strings.TrimSpace(f.Says))
		if f.Starts != "" {
			fmt.Fprintf(&b, " Starts: %s.", strings.TrimSuffix(strings.TrimSpace(f.Starts), "."))
		}
		if f.Ends != "" {
			fmt.Fprintf(&b, " Ends: %s.", strings.TrimSuffix(strings.TrimSpace(f.Ends), "."))
		}
		b.WriteString("\n\n")
		if f.Overview.Text != "" {
			b.WriteString(f.Overview.line() + "\n\n")
		}
		for _, st := range f.Steps {
			fmt.Fprintf(&b, "1. %s\n", st)
		}
		if len(f.Steps) > 0 {
			b.WriteString("\n")
		}
		if f.Fails.Text != "" {
			fmt.Fprintf(&b, "How it fails: %s\n\n", f.Fails.line())
		}
		for _, w := range ex.Scenarios {
			if w.Flow != "" && w.Flow == f.Flow {
				b.WriteString(walkText(w))
			}
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return "\n### The processes, as AI told them\n\nEach feature is one process, from what starts it to what it ends in. Those whose flow is not told in\n" +
		"full above, with their steps along it.\n\n" + writtenByAI(ex) + strings.TrimLeft(b.String(), "\n") + "\n"
}

// A draft is AI's draft of a chapter a person owns: beside it, in a file of archdoc's own, rewritten on
// every run, never in theirs. Four chapters the code can show; constraints, decisions and quality
// requirements stay questions — code shows what was built, not what the team intended.

// DraftFile is where a chapter's draft lands: beside it, in the write set's .generated.md.
func DraftFile(s Section) string {
	return fmt.Sprintf("%02d-%s.draft.generated.md", s.Number, s.Slug)
}

// Drafts are the drafts of the person's chapters in plan that the explanation can show, keyed on file
// name. Nothing without an explanation.
func Drafts(plan []Section, meta Meta, ex *Explanation) map[string]string {
	out := map[string]string{}
	if ex == nil {
		return out
	}
	for _, s := range plan {
		if s.Owner != Human {
			continue
		}
		var body string
		switch s.Number {
		case 1:
			body = introductionDraft(ex)
		case 4:
			body = strategyDraft(ex)
		case 8:
			body = crossCuttingDraft(ex)
		case 11:
			body = risksDraft(ex)
		}
		if body == "" {
			continue
		}
		var b strings.Builder
		fmt.Fprintf(&b, "# Draft — %d. %s\n\n", s.Number, s.Title)
		b.WriteString(meta.stamp())
		fmt.Fprintf(&b, "> A draft for [%d. %s](%s), which is yours. archdoc rewrites this file on every run and never reads\n", s.Number, s.Title, s.File())
		b.WriteString("> or writes yours: copy what is right into it, and correct what is not.\n\n")
		b.WriteString(writtenByAI(ex))
		b.WriteString(body)
		out[DraftFile(s)] = b.String()
	}
	return out
}

func introductionDraft(ex *Explanation) string {
	if ex.Thesis.Text == "" && len(ex.Features) == 0 {
		return ""
	}
	var b strings.Builder
	if ex.Thesis.Text != "" {
		b.WriteString("## What it is\n\n" + ex.Thesis.line() + "\n\n")
	}
	if len(ex.Features) > 0 {
		b.WriteString("## What people do with it\n\n")
		for _, f := range ex.Features {
			fmt.Fprintf(&b, "- **%s** — %s", f.Name, strings.TrimSpace(f.Says))
			if f.Starts != "" {
				fmt.Fprintf(&b, " Starts: %s.", strings.TrimSuffix(strings.TrimSpace(f.Starts), "."))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("## Quality goals\n\nYours to say: the code shows what was built, not what it must be good at.\n")
	return b.String()
}

// strategyDraft is the approach and how the code is organised: without areas it would only say the
// thesis again, which the introduction's draft already says (a trial on archdoc, which has none).
func strategyDraft(ex *Explanation) string {
	if len(ex.Areas) == 0 {
		return ""
	}
	var b strings.Builder
	if ex.Thesis.Text != "" {
		b.WriteString("## The approach\n\n" + ex.Thesis.line() + "\n\n")
	}
	if len(ex.Areas) > 0 {
		fmt.Fprintf(&b, "## How `%s` is organised\n\n", ex.AreasOf)
		for _, a := range ex.Areas {
			fmt.Fprintf(&b, "- **%s** — %s\n", a.Name, strings.TrimSpace(a.Says))
		}
		b.WriteString("\n")
	}
	b.WriteString("## Why\n\nYours to say: the code shows the choices, not the reasons for them.\n")
	return b.String()
}

func crossCuttingDraft(ex *Explanation) string {
	if len(ex.Areas) == 0 && len(ex.Concepts) == 0 {
		return ""
	}
	var b strings.Builder
	for _, a := range ex.Areas {
		if a.Everywhere {
			fmt.Fprintf(&b, "## What every part relies on\n\n**%s** — %s Nearly every other part of `%s` uses it.\n\n", a.Name, strings.TrimSpace(a.Says), ex.AreasOf)
		}
	}
	if len(ex.Concepts) > 0 {
		b.WriteString("## The domain's concepts\n\n")
		for _, c := range ex.Concepts {
			fmt.Fprintf(&b, "- **%s** — %s\n", c.Name, strings.TrimSpace(c.Says))
		}
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String()
}

func risksDraft(ex *Explanation) string {
	var risks, questions []string
	for _, p := range ex.Review {
		if p.Kind == "question" {
			questions = append(questions, "- "+p.line())
		} else {
			risks = append(risks, "- "+p.line())
		}
	}
	if len(risks)+len(questions) == 0 {
		return ""
	}
	var b strings.Builder
	if len(risks) > 0 {
		b.WriteString("## What the code shows\n\n" + strings.Join(risks, "\n") + "\n\n")
	}
	if len(questions) > 0 {
		b.WriteString("## What it cannot settle\n\n" + strings.Join(questions, "\n") + "\n\n")
	}
	b.WriteString("Which of these are risks the team accepts, and what debt it knows of that the code does not show, are yours to say.\n")
	return b.String()
}
