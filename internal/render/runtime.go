package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The runtime view once the code was read (F-12): what people and schedules start, followed to its
// end. A route that queues a job is followed into that job, and the job into what it queues, so a
// flow is told as the whole of what it sets off — while the caller waits, then in the background.
// A job something else queues is not a start of its own: it is told inside what queues it.
//
// Which flows are told is a stated rule, not a judgement: each next one is the flow that adds the
// most the ones before it did not show — a table it writes or a job it sets off counts twice, a
// table it only reads once — with a flow that writes a table itself before one that only sets off
// jobs, and one a person starts before one only a request or a schedule does when they add the
// same. It stops when a flow would add nothing new, or at shownFlows. Every other flow is a line in
// the table at the end.

// shownFlows is how many flows the runtime view tells in full; the rest are a line each.
const shownFlows = 10

// reach is what a flow touches, its background included.
type reach struct {
	writes map[string]bool // tables it writes, updates or deletes
	reads  map[string]bool // tables it only reads
	jobs   map[string]bool // jobs it sets off, by name
	out    int             // calls to an address computed at run time
}

func newReach() reach {
	return reach{writes: map[string]bool{}, reads: map[string]bool{}, jobs: map[string]bool{}}
}

// runtimeIndex is what the runtime view reads the model through.
type runtimeIndex struct {
	entries  map[string]core.Entry
	flowOf   map[string]core.Flow
	queuedBy map[string][]string // a job's entry → the entries whose own flow queues it
	pagesOf  map[string][]string // a route's entry → the pages that call it
	uis      map[string]bool     // the containers with pages: what a person uses
	// sharedW and sharedR are the tables nearly every flow writes, or reads — a session kept fresh on
	// each request, a permission checked on each — and how many flows do: a quarter of the flows that
	// start something, and at least sharedFrom. Each is left out of that half of each flow's lines and
	// of the choice, and said once. Written and read are apart: a core table every route reads to
	// check a permission is still what the few that write it are about.
	sharedW, sharedR map[string]int
	flows            int // how many flows start something
}

// sharedFrom is the fewest flows a table must be touched by to be set aside as shared.
const sharedFrom = 4

func indexRuntime(m core.Model) runtimeIndex {
	x := runtimeIndex{entries: map[string]core.Entry{}, flowOf: map[string]core.Flow{}, queuedBy: map[string][]string{}, pagesOf: map[string][]string{}, uis: map[string]bool{}}
	for _, e := range m.Entries {
		x.entries[e.ID] = e
		if e.Kind == "page" {
			x.uis[e.Container] = true
		}
	}
	for _, f := range m.Flows {
		x.flowOf[f.Entry] = f
	}
	for _, f := range m.Flows {
		parts := participants(f)
		seen := map[string]bool{}
		for _, s := range f.Steps {
			p := parts[s.To]
			switch {
			case s.Call == "queues" && p.Element != "" && p.Element != f.Entry && !seen[p.Element]:
				seen[p.Element] = true
				x.queuedBy[p.Element] = append(x.queuedBy[p.Element], f.Entry)
			case p.Kind == "route" && p.Element != "" && x.entries[f.Entry].Kind == "page" && !seen[p.Element]:
				seen[p.Element] = true
				x.pagesOf[p.Element] = append(x.pagesOf[p.Element], f.Entry)
			}
		}
	}
	for _, m := range []map[string][]string{x.queuedBy, x.pagesOf} {
		for k := range m {
			sort.Strings(m[k])
		}
	}
	x.sharedW, x.sharedR = map[string]int{}, map[string]int{}
	written, read := map[string]int{}, map[string]int{}
	for _, f := range m.Flows {
		if !x.starts(f) {
			continue
		}
		x.flows++
		r := x.whole(f)
		for t := range r.writes {
			written[t]++
		}
		for t := range r.reads {
			read[t]++
		}
	}
	for t, n := range written {
		if n >= sharedFrom && n*4 >= x.flows {
			x.sharedW[t] = n
		}
	}
	for t, n := range read {
		if n >= sharedFrom && n*4 >= x.flows {
			x.sharedR[t] = n
		}
	}
	return x
}

// starts reports whether a flow starts something: it is not a job another flow queues.
func (x runtimeIndex) starts(f core.Flow) bool {
	e, ok := x.entries[f.Entry]
	return ok && !(e.Kind == "job" && len(x.queuedBy[e.ID]) > 0)
}

// trim is a reach without the shared tables.
func (x runtimeIndex) trim(r reach) reach {
	out := newReach()
	for t := range r.writes {
		if x.sharedW[t] == 0 {
			out.writes[t] = true
		}
	}
	for t := range r.reads {
		if x.sharedR[t] == 0 && !r.writes[t] {
			out.reads[t] = true
		}
	}
	for n := range r.jobs {
		out.jobs[n] = true
	}
	out.out = r.out
	return out
}

func participants(f core.Flow) map[string]core.Participant {
	out := make(map[string]core.Participant, len(f.Participants))
	for _, p := range f.Participants {
		out[p.ID] = p
	}
	return out
}

// own is what a flow's own steps touch, without following the jobs it queues.
func own(f core.Flow) reach {
	r := newReach()
	parts := participants(f)
	for _, s := range f.Steps {
		p := parts[s.To]
		switch {
		case p.Kind == "table" && s.Call == "reads":
			r.reads[p.Name] = true
		case p.Kind == "table":
			r.writes[p.Name] = true
		case s.Call == "queues":
			r.jobs[p.Name] = true
		case p.Kind == "unresolved":
			r.out++
		}
	}
	for t := range r.writes {
		delete(r.reads, t)
	}
	return r
}

// background is the jobs a flow sets off, followed: each job's entry and the jobs it sets off in
// turn, in the order they are first queued, each once.
func (x runtimeIndex) background(f core.Flow) []string {
	var out []string
	seen := map[string]bool{f.Entry: true}
	var walk func(core.Flow)
	walk = func(f core.Flow) {
		parts := participants(f)
		for _, s := range f.Steps {
			p := parts[s.To]
			if s.Call != "queues" || p.Element == "" || seen[p.Element] {
				continue
			}
			seen[p.Element] = true
			out = append(out, p.Element)
			if jf, ok := x.flowOf[p.Element]; ok {
				walk(jf)
			}
		}
	}
	walk(f)
	return out
}

// whole is a flow's reach with its background.
func (x runtimeIndex) whole(f core.Flow) reach {
	r := own(f)
	for _, id := range x.background(f) {
		jf, ok := x.flowOf[id]
		if !ok {
			continue
		}
		j := own(jf)
		for t := range j.writes {
			r.writes[t] = true
		}
		for t := range j.reads {
			r.reads[t] = true
		}
		for n := range j.jobs {
			r.jobs[n] = true
		}
		r.out += j.out
	}
	for t := range r.writes {
		delete(r.reads, t)
	}
	return r
}

// start is who or what starts an entry, in words, and how strongly a person does: 0 a person, 1 a
// request, 2 a schedule or something archdoc did not see.
func (x runtimeIndex) start(e core.Entry) (string, int) {
	switch e.Kind {
	case "page":
		return "a person, on the page `" + e.Path + "`", 0
	case "command":
		return "someone at a terminal", 0
	case "job":
		if e.Schedule != "" {
			return "a schedule — " + e.Schedule, 2
		}
		if when, ok := strings.CutPrefix(e.PathNote, "scheduled: "); ok {
			return "a schedule — " + when, 2 // a record of format 1, before entries carried it
		}
		if by := x.queuedBy[e.ID]; len(by) > 0 {
			return "another flow, which queues it — " + x.names(by, 3), 2
		}
		return "nothing archdoc read queues it: a schedule or another program starts it", 2
	}
	if pages := x.pagesOf[e.ID]; len(pages) > 0 {
		return "a person, from " + x.names(pages, 3), 0
	}
	if len(e.Callers) > 0 {
		// Called by an application's own code, outside its pages: a person in it, where it has pages.
		// The application named is one with pages, where there is one; its own calls are listed.
		callers := append([]core.Caller(nil), e.Callers...)
		sort.SliceStable(callers, func(i, j int) bool { return x.uis[callers[i].Container] && !x.uis[callers[j].Container] })
		app := callers[0].Container
		var where []string
		others := 0
		for _, c := range callers {
			switch {
			case c.Container != app:
				others++
			case len(where) < 2:
				where = append(where, fmt.Sprintf("`%s` (%s:%d)", c.Call, c.Prov.File, c.Prov.Line))
			default:
				others++
			}
		}
		_, name, _ := strings.Cut(app, ":")
		said := strings.Join(where, ", ")
		if others > 0 {
			said += fmt.Sprintf(", and %d more %s", others, plural(others, "call", "calls"))
		}
		if x.uis[app] {
			return "a person, in `" + name + "` — " + said, 0
		}
		return "the code of `" + name + "` — " + said, 1
	}
	return "a request", 1
}

// title is how an entry is named in a heading or a sentence.
func (x runtimeIndex) title(id string) string {
	e, ok := x.entries[id]
	if !ok {
		return id
	}
	switch e.Kind {
	case "page":
		return "the page " + e.Path
	case "job":
		return "the job " + jobName(e)
	case "command":
		if e.Path != "" {
			return "the command " + e.Path
		}
	}
	return strings.TrimSpace(e.Method + " " + e.Path)
}

// jobName is a job entry's name: its path, or what its ID ends in.
func jobName(e core.Entry) string {
	if e.Path != "" {
		return e.Path
	}
	_, n, ok := strings.Cut(e.ID, " ")
	if !ok {
		return e.ID
	}
	return n
}

// ordered is entries as a reader looks for them: what people start before what runs out of line —
// a page, a route, a command, then a job — each by its title.
func (x runtimeIndex) ordered(ids []string) []string {
	out := append([]string(nil), ids...)
	rank := map[string]int{"page": 0, "http": 1, "command": 2, "job": 3}
	sort.SliceStable(out, func(i, j int) bool {
		a, c := x.entries[out[i]], x.entries[out[j]]
		if rank[a.Kind] != rank[c.Kind] {
			return rank[a.Kind] < rank[c.Kind]
		}
		return x.title(out[i]) < x.title(out[j])
	})
	return out
}

func (x runtimeIndex) names(ids []string, most int) string {
	ids = x.ordered(ids)
	var out []string
	for i, id := range ids {
		if i == most {
			out = append(out, fmt.Sprintf("and %d more", len(ids)-most))
			break
		}
		t := x.title(id)
		switch {
		case strings.HasPrefix(t, "the page "):
			out = append(out, "`"+strings.TrimPrefix(t, "the page ")+"`")
		case strings.HasPrefix(t, "the job "):
			out = append(out, "the job `"+strings.TrimPrefix(t, "the job ")+"`")
		default:
			out = append(out, "`"+t+"`")
		}
	}
	return strings.Join(out, ", ")
}

// candidate is a flow that starts something.
type candidate struct {
	flow  core.Flow
	whole reach
	by    int
	// itself is whether the flow's own steps write a table — it does something while it runs, not
	// only set off jobs, as an admin's "run every queue" does.
	itself bool
}

// chosen picks the flows told in full, by the rule the package comment states.
func (x runtimeIndex) chosen(m core.Model) []candidate {
	var pool []candidate
	for _, f := range m.Flows {
		if !x.starts(f) {
			continue // told inside what queues it
		}
		_, by := x.start(x.entries[f.Entry])
		pool = append(pool, candidate{flow: f, whole: x.trim(x.whole(f)), by: by, itself: len(x.trim(own(f)).writes) > 0})
	}
	sort.SliceStable(pool, func(i, j int) bool { return pool[i].flow.Entry < pool[j].flow.Entry })

	shown := newReach()
	var out []candidate
	for len(out) < shownFlows {
		best, bestGain := -1, 0
		for i, c := range pool {
			if c.flow.Entry == "" {
				continue
			}
			gain := 0
			for t := range c.whole.writes {
				if !shown.writes[t] {
					gain += 2
				}
			}
			for n := range c.whole.jobs {
				if !shown.jobs[n] {
					gain += 2
				}
			}
			for t := range c.whole.reads {
				if !shown.reads[t] && !shown.writes[t] {
					gain++
				}
			}
			if gain == 0 {
				continue // adds nothing the ones before did not show
			}
			if best >= 0 && pool[best].itself && !c.itself {
				continue // a flow that writes itself comes before one that only sets off jobs
			}
			if best < 0 || (c.itself && !pool[best].itself) || gain > bestGain || (gain == bestGain && c.by < pool[best].by) {
				best, bestGain = i, gain
			}
		}
		if best < 0 {
			break
		}
		c := pool[best]
		out = append(out, c)
		for t := range c.whole.writes {
			shown.writes[t] = true
		}
		for t := range c.whole.reads {
			shown.reads[t] = true
		}
		for n := range c.whole.jobs {
			shown.jobs[n] = true
		}
		pool[best].flow.Entry = ""
	}
	return out
}

func runtimeFromCode(m core.Model, ex *Explanation) string {
	x := indexRuntime(m)
	chosen := x.chosen(m)

	var b strings.Builder
	fmt.Fprintf(&b, "Read from the code: %d flows. A route, a page, a command or a job is followed from its handler into\n", len(m.Flows))
	b.WriteString("the classes it is given, down to the tables their queries name and the calls that leave the\n")
	b.WriteString("container — each step at its line. A job it queues is followed too, so each flow below is told\n")
	b.WriteString("whole: what happens while the caller waits, then what runs in the background.\n\n")
	if len(chosen) > 0 {
		fmt.Fprintf(&b, "**The %d told in full** were chosen by a rule, not a judgement: each next one is the flow that adds\n", len(chosen))
		b.WriteString("the most the ones before it did not show — a table it writes or a job it sets off counts twice, a\n")
		b.WriteString("table it only reads once. A flow that writes a table itself comes before one that only sets off\n")
		b.WriteString("jobs, and one a person starts before one a request or a schedule starts, when they add the same.\n")
		b.WriteString("Every flow is a line in [Every flow](#every-flow), at the end.\n")
		b.WriteString("How a flow forks is read from the code too: a step made only under a condition sits in an `opt`\n")
		b.WriteString("box with the condition as written, and where the code stops early a note says what it does — ✕\n")
		b.WriteString("where it fails: a throw, an error it makes, an HTTP status of 400 or more. An error only handed on\n")
		b.WriteString("is not a fork of its own. A call whose target only a run decides is not drawn.\n")
	}
	if len(x.sharedW)+len(x.sharedR) > 0 {
		said := func(m map[string]int) string {
			var out []string
			for _, t := range sortedKeys(m) {
				out = append(out, fmt.Sprintf("`%s` (%d)", t, m[t]))
			}
			return list(out)
		}
		var parts []string
		if len(x.sharedW) > 0 {
			parts = append(parts, "written by nearly every flow, "+said(x.sharedW))
		}
		if len(x.sharedR) > 0 {
			parts = append(parts, "read by nearly every flow, "+said(x.sharedR))
		}
		fmt.Fprintf(&b, "\n**Left out of the lines below**, with how many of the %d flows that start something touch them that way:\n", x.flows)
		fmt.Fprintf(&b, "%s. A table every flow writes, or reads, says little about any one of them; the diagrams still\n", upperFirst(strings.Join(parts, "; ")))
		b.WriteString("draw it, and the glossary lists who writes and reads it.\n")
	}

	drawn := map[string]string{} // a job whose sequence is already drawn → the flow it is under
	told := map[string]bool{}
	for _, c := range chosen {
		x.tellFlow(&b, c, drawn, ex)
		told[c.flow.Entry] = true
	}
	b.WriteString(processesExplained(ex, told))
	x.everyFlow(&b, m)
	return b.String()
}

func (x runtimeIndex) tellFlow(b *strings.Builder, c candidate, drawn map[string]string, ex *Explanation) {
	f := c.flow
	e := x.entries[f.Entry]
	title := x.title(f.Entry)
	fmt.Fprintf(b, "\n### %s\n\n", upperFirst(title))
	b.WriteString(toldOf(ex, f.Entry))
	if e.Summary != "" {
		fmt.Fprintf(b, "%s.\n\n", strings.TrimSuffix(cited(e.Summary, e.SummaryProv), "."))
	}
	who, _ := x.start(e)
	fmt.Fprintf(b, "- **Started by** %s.", who)
	switch e.Kind {
	case "page":
		fmt.Fprintf(b, " `%s`.\n", e.Prov)
	default:
		if e.Handler != "" {
			fmt.Fprintf(b, " Handled by `%s`, `%s`.\n", e.Handler, e.Prov)
		} else {
			fmt.Fprintf(b, " `%s`.\n", e.Prov)
		}
	}
	mine := x.trim(own(f))
	fmt.Fprintf(b, "- **%s** %s.\n", whileLabel(e), touches(mine))

	bg := x.background(f)
	if len(bg) > 0 {
		b.WriteString("- **Then in the background**, each job as it is queued:\n")
		for _, id := range bg {
			name := "`" + jobName(x.entries[id]) + "`"
			if j, ok := x.flowOf[id]; ok {
				fmt.Fprintf(b, "  - %s %s.\n", name, touches(x.trim(own(j))))
			} else {
				fmt.Fprintf(b, "  - %s, whose own steps archdoc did not follow.\n", name)
			}
		}
	}
	if gone := unfollowed(f, x); len(gone) > 0 {
		fmt.Fprintf(b, "- **It also queues** %s, which no program here takes.\n", strings.Join(gone, ", "))
	}
	var all []string
	if n := len(c.whole.writes); n > 0 {
		all = append(all, fmt.Sprintf("writes %d %s", n, plural(n, "table", "tables")))
	}
	if n := len(c.whole.reads); n > 0 {
		all = append(all, fmt.Sprintf("reads %d more", n))
	}
	if n := len(c.whole.jobs); n > 0 {
		all = append(all, fmt.Sprintf("sets off %d %s", n, plural(n, "job", "jobs")))
	}
	if len(all) > 1 || len(bg) > 0 {
		fmt.Fprintf(b, "- **In all** it %s.\n", list(all))
	}
	stopsEarly(b, f)
	b.WriteString("\n")

	b.WriteString(fence(FlowMermaid(f)))
	if f.Cut {
		b.WriteString("\nCut at four calls deep or forty steps: what it does further down is not drawn.\n")
	}
	var already []string
	for _, id := range bg {
		j, ok := x.flowOf[id]
		if !ok {
			continue
		}
		if under, ok := drawn[id]; ok {
			already = append(already, "`"+jobName(x.entries[id])+"` under "+under)
			continue
		}
		drawn[id] = upperFirst(title)
		fmt.Fprintf(b, "\n<details>\n<summary>In the background: the job %s, as a sequence</summary>\n\n", jobName(x.entries[id]))
		b.WriteString(fence(FlowMermaid(j)))
		b.WriteString("\n</details>\n")
	}
	if len(already) > 0 {
		fmt.Fprintf(b, "\nDrawn above: %s.\n", list(already))
	}
}

// shownStops is how many of each kind of early stop a flow's lines list; the diagram draws them all.
const shownStops = 6

// stopsEarly lists where a flow stops early, read from the code: how it fails, then how it ends early.
func stopsEarly(b *strings.Builder, f core.Flow) {
	var fails, ends []core.Exit
	for _, x := range f.Exits {
		if x.Fails {
			fails = append(fails, x)
		} else {
			ends = append(ends, x)
		}
	}
	say := func(label string, xs []core.Exit) {
		if len(xs) == 0 {
			return
		}
		fmt.Fprintf(b, "- **%s** — %d %s, read from the code:\n", label, len(xs), plural(len(xs), "way", "ways"))
		for i, x := range xs {
			if i == shownStops {
				fmt.Fprintf(b, "  - and %d more, in the diagram.\n", len(xs)-shownStops)
				break
			}
			if x.When != "" {
				fmt.Fprintf(b, "  - when %s: %s — `%s`\n", codeSpan(x.When), codeSpan(x.What), x.Prov)
			} else {
				fmt.Fprintf(b, "  - %s — `%s`\n", codeSpan(x.What), x.Prov)
			}
		}
	}
	say("It fails", fails)
	say("It ends early", ends)
}

// codeSpan is code as Markdown shows it inline: in backticks, or in two with spaces when it holds one
// itself — a template string's.
func codeSpan(s string) string {
	if strings.Contains(s, "`") {
		return "`` " + s + " ``"
	}
	return "`" + s + "`"
}

// unfollowed are the jobs a flow queues that no program here handles.
func unfollowed(f core.Flow, x runtimeIndex) []string {
	parts := participants(f)
	seen := map[string]bool{}
	var out []string
	for _, s := range f.Steps {
		p := parts[s.To]
		if s.Call == "queues" && p.Element == "" && !seen[p.Name] {
			seen[p.Name] = true
			out = append(out, "`"+p.Name+"`")
		}
	}
	return out
}

func whileLabel(e core.Entry) string {
	if e.Kind == "job" {
		return "When it runs, it"
	}
	return "While the caller waits, it"
}

// touches says what a reach writes, reads and queues, in one clause.
func touches(r reach) string {
	var parts []string
	if w := sortedKeys(r.writes); len(w) > 0 {
		parts = append(parts, "writes "+codeList(w, 6))
	}
	if rd := sortedKeys(r.reads); len(rd) > 0 {
		parts = append(parts, "reads "+codeList(rd, 6))
	}
	if j := sortedKeys(r.jobs); len(j) > 0 {
		parts = append(parts, "queues "+codeList(j, 6))
	}
	if r.out > 0 {
		parts = append(parts, fmt.Sprintf("makes %d %s to an address computed at run time", r.out, plural(r.out, "call", "calls")))
	}
	if len(parts) == 0 {
		return "touches no table and queues nothing archdoc saw"
	}
	return strings.Join(parts, ", ")
}

// everyFlow is the table of every flow that starts something, one line each.
func (x runtimeIndex) everyFlow(b *strings.Builder, m core.Model) {
	type row struct{ title, by, writes, queues, prov string }
	var rows []row
	for _, f := range m.Flows {
		if !x.starts(f) {
			continue
		}
		e := x.entries[f.Entry]
		who, _ := x.start(e)
		r := x.trim(x.whole(f))
		rows = append(rows, row{x.title(f.Entry), who, codeList(sortedKeys(r.writes), 4), codeList(sortedKeys(r.jobs), 4), e.Prov.String()})
	}
	if len(rows) == 0 {
		return
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].title < rows[j].title })
	b.WriteString("\n### Every flow\n\n")
	b.WriteString("Each flow that starts something, with what it writes and sets off — its background included. A job\n")
	b.WriteString("another flow queues is in that flow's line, not one of its own.\n\n")
	b.WriteString("| Flow | Started by | Writes | Sets off | Declared at |\n|---|---|---|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(b, "| %s | %s | %s | %s | `%s` |\n", r.title, r.by, dash(r.writes), dash(r.queues), r.prov)
	}
}

// codeList is names in code type, the first most of them, and how many more.
func codeList(names []string, most int) string {
	var out []string
	for i, n := range names {
		if i == most {
			out = append(out, fmt.Sprintf("and %d more", len(names)-most))
			break
		}
		out = append(out, "`"+n+"`")
	}
	return strings.Join(out, ", ")
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
