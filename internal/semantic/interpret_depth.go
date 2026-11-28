package semantic

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// Depth: the work split, each part its own request, then sentence. Once the grouping has made the
// features, each feature's process is told along the flow its page draws, in a request of its own; the
// scenarios are chosen by rule, one for each of the largest features, and each is told in its own
// request along that same flow, so a model never has to name the flow it means; and a check reads what
// was written against the facts each sentence cites, and keeps, rewrites or drops it.

// Depth is the requests after the grouping and the writing: a feature's, a scenario's, the check's.
// A nil Completer is a kind of request not sent.
type Depth struct {
	Feature, Scenario, Check Completer
	// Parallel is how many requests of one kind go at once: one for a local model, which answers one
	// at a time. Zero is one.
	Parallel int
}

// Process is a feature's process as its own request told it, along one flow: the flow of the
// feature's largest chain, the one its page draws.
type Process struct {
	Flow     string `json:"flow"`
	Overview Claim  `json:"overview"`
	// Steps tell the flow in runs of its steps, numbered as the flow's own, then its background on.
	Steps      []ScenarioStep `json:"steps,omitempty"`
	Fails      *Claim         `json:"fails,omitempty"`
	Background *Claim         `json:"background,omitempty"`
}

// A flow of fewer steps that sets nothing off is told by its feature's line: a request for it would
// say the line again.
const (
	processSteps = 3
	checkBatch   = 40 // sentences sentence in one request
)

const featureSystem = `You are explaining one process of a software repository, for ` + audience + ` Explain it the way ` +
	`a software architect would walk a colleague through it.

Below is the process — one of archdoc's features, made of entry points joined by how data moves and named by a ` +
	`model: what starts it, what it ends in, its entry points and what their flows reach — and its main flow step by ` +
	`step, as archdoc read it from the code: each step a call from one class or function to another, with the ` +
	`condition it is made under; where it ends early (↩) or fails (✕); then what it sets off later, in the ` +
	`background. Write:

- overview: two or three sentences: what the process does, from what starts it to what it ends in, in its users' ` +
	`words, and how it is built — the parts it crosses, what it keeps. Cite the facts.
- steps: the main flow told in 3 to 10 sentences, each one plain sentence of your own for a run of steps: what ` +
	`happens there and why, never the calls' names listed. Each names, in "from", the number at the start of the ` +
	`flow's line where its run begins — the flow's numbering, not the sentence's: a flow of 30 steps told in 8 ` +
	`sentences might start them at 1, 4, 9, 15, 22, 26, 28 and 30. The first starts at 1.
- fails: how it fails or ends early, in one or two sentences, from the ↩ and ✕ lines; cite the facts. Empty text ` +
	`when the flow shows none.
- background: what it sets off later and what that does, in one or two sentences; cite the facts. Empty text when ` +
	`it sets nothing off.

Beside the facts is what the repository's people wrote — the words its pages show [ui:N], its code's doc ` +
	`comments [code:N], its tests' names [test:N]. Use them to say what things are for, and cite them.

` + featureExample + `

Cite facts only by the ids shown in square brackets below, copied exactly, without the brackets — never a ` +
	`number alone, never an id that is not shown. Write plainly. Leave out what the facts do not support.`

const scenarioSystem = `You are telling one example of a process of a software repository, for ` + audience + `

Below is the process — what starts it, what it ends in, how it was explained — and the flow to walk along, step ` +
	`by step, as archdoc read it from the code. Tell one walk through it, as it happens to one person:

- title: a short sentence, at most twelve words: the person's first name, given below, and what they do in ` +
	`this process — what this repository's users do, in its own words. Not who they are: what they do.
- moment: when and where they do it, made up, in a few words.
- steps: 3 to 8 steps in plain words, through what happens later in the background where the flow sets that ` +
	`off. Each step's text is one sentence of your own — never the flow's lines copied, never a "Step" label. ` +
	`Each names, in "from", the number at the start of the flow's line where it begins — the flow's numbering, ` +
	`not the step's own: the first at 1, each later one further down the flow.

Make up only the person and the moment: keep every value that sounds like data general — "she has room in her ` +
	`quota", never "31 of her 100 GB". Where the flow forks, follow one path. Where a schedule or another process ` +
	`starts it, tell what happens for the people it serves.

` + scenarioExample

const checkSystem = `You are checking what was written about a software repository, for ` + audience + `

Below, each sentence has an id, what it is, and under it the facts it cites, as archdoc proved them from the code. ` +
	`Give each sentence one verdict:

- keep: its facts support it. A sentence may explain or conclude from its facts: keep it when they make it ` +
	`reasonable.
- rewrite: part of it is vague, or says more than its facts. Write it again saying only what they support, as ` +
	`plainly, keeping its point.
- drop: its facts do not support its point.

Judge each only against the facts under it; never add a fact. Leave text empty unless you rewrite.`

// The worked examples: one good account and one good walk, from a made-up system nothing like a real
// repository, so a model sees the form — the flow's own step numbers, plain sentences — and has nothing
// to copy. A small local model once copied the instruction's own example word for word ("Maya backs up
// a photo", for archdoc): these say they show the form only.
const featureExample = `An example of the form only, from a made-up book-lending library — never reuse its words, names or ` +
	`facts. For "Borrow a book", a flow of 24 steps: overview "A member borrows a book at the desk or online; the loans ` +
	`service checks their card, records the loan and queues a reminder, so the book shows as out until it comes ` +
	`back." Steps from 1 "The desk sends the member's card and the book.", from 6 "The loans service refuses a card ` +
	`that is blocked or over its limit.", from 11 "It records the loan and marks the copy out.", from 19 "It queues ` +
	`the reminder for the due date." Fails "A blocked card or one over its limit is refused before anything is ` +
	`kept." Background "The reminder job emails the member two days before the book is due."`

const scenarioExample = `An example of the form only, from a made-up book-lending library — never reuse its words, names or ` +
	`facts: title "Ana borrows a novel for her holiday", moment "Friday afternoon, at the library desk", steps from 1 ` +
	`"Ana hands over her card and the book.", from 6 "Her card is fine, so the loan goes ahead.", from 11 "The book is ` +
	`marked as out in her name.", from 19 "Later, a reminder reaches her before it is due."`

const claimJSON = `{"type":"object","additionalProperties":false,"required":["text","cites"],"properties":{"text":` + strJSON + `,"cites":` + arrJSON + `}}`

const stepsJSON = `{"type":"array","items":{"type":"object","additionalProperties":false,"required":["text","from"],` +
	`"properties":{"text":{"type":"string","description":"One plain sentence of your own"},` +
	`"from":{"type":"integer","description":"The number at the start of the flow's line where it begins: the flow's numbering, not the sentence's"}}}}`

// The three answers' shapes.
var (
	FeatureSchema = objectSchema([]string{"overview", "steps", "fails", "background"},
		`{"overview":`+claimJSON+`,"steps":`+stepsJSON+`,"fails":`+claimJSON+`,"background":`+claimJSON+`}`)
	ScenarioSchema = objectSchema([]string{"title", "moment", "steps"}, `{`+
		`"title":{"type":"string","description":"A short sentence, at most twelve words: the person's first name and what they do"},`+
		`"moment":{"type":"string","description":"When and where they do it, made up, in a few words"},`+
		`"steps":`+stepsJSON+`}`)
	CheckSchema = objectSchema([]string{"verdicts"}, `{"verdicts":{"type":"array","items":{"type":"object","additionalProperties":false,`+
		`"required":["id","verdict","text"],"properties":{"id":`+strJSON+`,"verdict":{"type":"string","enum":["keep","rewrite","drop"]},`+
		`"text":{"type":"string","description":"The sentence rewritten; empty unless the verdict is rewrite"}}}}}`)
)

// The answers' caps, with the reasoning a model does before it, which counts against them. An answer
// is about 900 tokens for a feature, 500 for a scenario, 60 a sentence sentence.
const (
	DepthCap        = 16000
	featureAnswer   = 900
	scenarioAnswer  = 500
	checkedSentence = 60
)

type featureAnswerJSON struct {
	Overview   rawClaim  `json:"overview"`
	Steps      []rawStep `json:"steps"`
	Fails      rawClaim  `json:"fails"`
	Background rawClaim  `json:"background"`
}

type rawClaim struct {
	Text  string   `json:"text"`
	Cites []string `json:"cites"`
}

type scenarioAnswerJSON struct {
	Title  string    `json:"title"`
	Moment string    `json:"moment"`
	Steps  []rawStep `json:"steps"`
}

type checkAnswerJSON struct {
	Verdicts []struct {
		ID      string `json:"id"`
		Verdict string `json:"verdict"`
		Text    string `json:"text"`
	} `json:"verdicts"`
}

// mainFlow is the flow a feature's process is told along: the main entry point of its largest chain
// that has a flow — the chain its page draws first.
func (s *seeding) mainFlow(f rawGroup) string {
	order := map[string]int{}
	for i, id := range s.seedIDs {
		order[id] = i
	}
	seeds := append([]string(nil), f.Seeds...)
	sort.SliceStable(seeds, func(i, j int) bool { return order[seeds[i]] < order[seeds[j]] })
	for _, sd := range seeds {
		if ms := s.seeds[sd].Members; len(ms) > 0 && s.flowOf(ms[0]) != nil {
			return ms[0]
		}
	}
	return ""
}

func (s *seeding) flowOf(eid string) *core.Flow {
	for i := range s.m.Flows {
		if s.m.Flows[i].Entry == eid && len(s.m.Flows[i].Steps) > 0 {
			return &s.m.Flows[i]
		}
	}
	return nil
}

// worthTelling is a flow with enough to tell: a few steps, or something it sets off.
func (s *seeding) worthTelling(eid string) bool {
	f := s.flowOf(eid)
	if f == nil {
		return false
	}
	_, bg := s.background(eid)
	return len(f.Steps) >= processSteps || len(bg) > 0
}

// processLine is a feature as a feature's and a scenario's requests open with it.
func (s *seeding) processLine(n int, f rawGroup) []string {
	line := fmt.Sprintf("[feature:%d] %s: %s", n, f.Name, f.Says)
	if f.Starts != "" {
		line += " Starts: " + strings.TrimSuffix(f.Starts, ".") + "."
	}
	if f.Ends != "" {
		line += " Ends: " + strings.TrimSuffix(f.Ends, ".") + "."
	}
	return []string{line}
}

// evidenceOf are the excerpts of kind about a set of entry points, at most n.
func (s *seeding) evidenceOf(kind string, members []string, n int) []string {
	in := map[string]bool{}
	for _, x := range members {
		in[x] = true
	}
	var out []string
	for _, x := range s.excerpts(kind) {
		if in[x.Of] && len(out) < n {
			out = append(out, fmt.Sprintf("[%s] %s (%s)", x.ID, clip(x.Text, 180), x.Of))
		}
	}
	return out
}

// featureInput is one feature's request: the process, its entry points and what they reach, its main
// flow step by step, and what its code and pages say about it.
func (s *seeding) featureInput(n int, f rawGroup, flow string) (string, []givenStep) {
	members := s.expand("processes", f.Seeds)
	out := []string{"# " + s.m.Name, "", "## The process"}
	out = append(out, s.processLine(n, f)...)
	ex := s.widestFirst(members)
	var es []string
	for _, x := range ex[:min(20, len(ex))] {
		es = append(es, "["+x+"] "+s.entryLabel(s.entries[x]))
	}
	line := fmt.Sprintf("Its %d entry points: %s", len(members), strings.Join(es, "; "))
	if len(ex) > 20 {
		line += fmt.Sprintf("; and %d more", len(ex)-20)
	}
	out = append(out, line+".")
	if reach := s.reachLine(members); reach != "" {
		out = append(out, "What their flows reach: "+reach+".")
	}
	if fails := s.failsOf(members); len(fails) > 0 {
		out = append(out, "Fails with: "+strings.Join(fails, "; ")+".")
	}
	if ids := s.touchedIDs(members); len(ids) > 0 {
		out = append(out, "What its flows touch, to cite: "+strings.Join(ids, ", ")+".")
	}
	out = append(out, "", "## Its main flow, step by step (step numbers are what your steps start at)")
	steps, given := s.stepped(flow)
	out = append(out, steps...)
	if docs := s.evidenceOf("code", members, 12); len(docs) > 0 {
		out = append(out, "", "## What its code says (doc comments; the entry point after each)")
		out = append(out, docs...)
	}
	if words := s.evidenceOf("ui", members, 12); len(words) > 0 {
		out = append(out, "", "## What its pages show")
		out = append(out, words...)
	}
	if tests := s.evidenceOf("test", members, 12); len(tests) > 0 {
		out = append(out, "", "## Its tests' names")
		out = append(out, tests...)
	}
	return strings.Join(out, "\n"), given
}

// touchedIDs are the citable IDs of what a set of entry points' flows touch: the components they pass
// through, the tables they read and write, the containers those are in — at most forty, in brackets.
func (s *seeding) touchedIDs(members []string) []string {
	seen := map[string]bool{}
	var out []string
	put := func(id string) {
		if id != "" && !seen[id] && len(out) < 40 {
			seen[id] = true
			out = append(out, "["+id+"]")
		}
	}
	for _, x := range members {
		put(s.entries[x].Container)
		if r := s.reach[x]; r != nil {
			for _, c := range r.components {
				put(s.nodes[c].Parent)
				put(c)
			}
			for _, t := range sortedKeys(r.tables) {
				put("table:" + t)
			}
		}
	}
	return out
}

// people are the first names the scenarios are told with, one each in turn: each scenario is asked
// apart, and a model asked apart reaches for the same name every time.
var people = []string{"Maya", "Tom", "Priya", "Lucas", "Amara", "Kenji", "Sofia", "Omar"}

// scenarioInput is one scenario's request: the person, the process as told, and the flow to walk along.
func (s *seeding) scenarioInput(i, n int, f rawGroup, p *Process, flow string) (string, []givenStep) {
	out := []string{"# " + s.m.Name, "", "The person: " + people[i%len(people)], "", "## The process"}
	out = append(out, s.processLine(n, f)...)
	if p != nil && p.Overview.Text != "" {
		out = append(out, p.Overview.Text)
	}
	if p != nil && p.Fails != nil {
		out = append(out, "How it fails: "+p.Fails.Text)
	}
	out = append(out, "", "## The flow to walk along, step by step (step numbers are what your steps start at)")
	steps, given := s.stepped(flow)
	out = append(out, steps...)
	if words := s.evidenceOf("ui", s.expand("processes", f.Seeds), 8); len(words) > 0 {
		out = append(out, "", "## What its pages show")
		out = append(out, words...)
	}
	return strings.Join(out, "\n"), given
}

// told is a feature to tell: its number, its group, the flow its process follows.
type told struct {
	n    int
	f    rawGroup
	flow string
}

// toTell are the features whose process is told in a request of its own, largest first: those whose
// main flow has enough to tell.
func (s *seeding) toTell(g grouping) []told {
	var out []told
	for i, f := range g.largestFirst(s) {
		if flow := s.mainFlow(f); flow != "" && s.worthTelling(flow) {
			out = append(out, told{n: i + 1, f: f, flow: flow})
		}
	}
	return out
}

// fixProcess checks a feature's answer: its claims cite what resolves; its steps rise within the flow,
// those that do not dropped; an empty claim is none.
func fixProcess(a featureAnswerJSON, flow string, given []givenStep, keep citer, fixes map[string]int) *Process {
	p := &Process{Flow: flow}
	claim := func(c rawClaim, where string) *Claim {
		if strings.TrimSpace(c.Text) == "" {
			return nil
		}
		if saysNothing(c.Text) {
			fixes[where+": a sentence saying none made none"]++
			return nil
		}
		return &Claim{Text: strings.TrimSpace(c.Text), Cites: keep(c.Cites, where), Mark: WrittenByAI}
	}
	if c := claim(a.Overview, "features"); c != nil {
		p.Overview = *c
	}
	p.Steps, _ = walk(a.Steps, given, strings.HasPrefix(flow, "job:"), false, "features", fixes)
	if countedOwn(p.Steps, len(given)) {
		fixes["features: steps numbered as sentences, not as the flow's, set aside"]++
		p.Steps = nil
	}
	p.Fails = claim(a.Fails, "features")
	p.Background = claim(a.Background, "features")
	if p.Overview.Text == "" && len(p.Steps) == 0 && p.Fails == nil && p.Background == nil {
		fixes["features: an empty account dropped"]++
		return nil
	}
	return p
}

// countedOwn is an account whose steps were numbered as its own sentences — 1, 2, 3 … — not as the
// flow's lines: its last sentence would then stand for more than half the flow, and each sentence would
// sit on the wrong step. Told in one sentence a step, a short flow is numbered 1, 2, 3 rightly.
func countedOwn(steps []ScenarioStep, n int) bool {
	if len(steps) < 3 {
		return false
	}
	for i, st := range steps {
		if st.From != i+1 {
			return false
		}
	}
	last := steps[len(steps)-1]
	return 2*(last.To-last.From+1) > n
}

// saysNothing is an answer's way of leaving a field empty in words: "None", "N/A", "Nothing.".
func saysNothing(text string) bool {
	switch strings.ToLower(strings.Trim(strings.TrimSpace(text), ".!-–— ")) {
	case "", "none", "n/a", "na", "nothing", "no", "null", "not applicable", "none shown", "none found":
		return true
	}
	return false
}

// sentence is one sentence the check reads: its id in the request, what it is, and where it is kept.
type sentence struct {
	id, what string
	about    string // what it is, for a reader: LeftOut's About
	claim    *Claim // the thesis, an overview, a process's fails or background
	point    *Point
	note     *Note
}

func (c sentence) text() string {
	switch {
	case c.claim != nil:
		return c.claim.Text
	case c.point != nil:
		return c.point.Text
	default:
		return c.note.Text
	}
}

// labelGroup is a bracketed group in a sentence's words — "(code:19)", "[svc:api, table:orders]" —
// with the space before it.
var labelGroup = regexp.MustCompile(`\s*[(\[]([^()\[\]]+)[)\]]`)

// withoutLabels takes out of a sentence's words what the check copied from the facts it was shown:
// a bracketed group holding nothing but the labels of the facts the sentence cites, which a reader
// can't use — "a draft (code:19), and" reads "a draft, and". Its citations stay with the sentence.
func withoutLabels(text string, cites []string) string {
	known := map[string]bool{}
	for _, id := range cites {
		known[id] = true
	}
	out := labelGroup.ReplaceAllStringFunc(text, func(g string) string {
		inner := labelGroup.FindStringSubmatch(g)[1]
		for _, id := range strings.Split(inner, ",") {
			if !known[strings.TrimSpace(id)] {
				return g
			}
		}
		return ""
	})
	return strings.Join(strings.Fields(strings.NewReplacer(" ,", ",", " .", ".", " ;", ";").Replace(out)), " ")
}

func (c sentence) cites() []string {
	switch {
	case c.claim != nil:
		return c.claim.Cites
	case c.point != nil:
		return c.point.Cites
	default:
		return c.note.Cites
	}
}

// toCheck is every sentence the check reads: the thesis, each feature's overview, the review's points,
// the diagrams' notes — each that cites something. How a process fails and what it sets off are told
// from its flow's exits and background, like its steps, which the check is not shown: read against
// citations alone, true sentences were cut (a trial on archdoc, 26 Nov). A scenario makes up its person.
// None of those is read.
func toCheck(out *Interpretation) []sentence {
	var cs []sentence
	add := func(c sentence) {
		if strings.TrimSpace(c.text()) != "" && len(c.cites()) > 0 {
			c.id = fmt.Sprintf("s%d", len(cs)+1)
			cs = append(cs, c)
		}
	}
	add(sentence{what: "the thesis", about: "what the system is", claim: &out.Thesis})
	for i := range out.Features {
		f := &out.Features[i]
		if p := f.Process; p != nil {
			add(sentence{what: fmt.Sprintf("feature:%d %s — what it does", i+1, f.Name), about: "what the feature " + f.Name + " does", claim: &p.Overview})
		}
	}
	for i := range out.Review {
		add(sentence{what: "a review point (" + out.Review[i].Kind + ")", about: "a point of the review", point: &out.Review[i]})
	}
	for i := range out.Notes {
		add(sentence{what: "a note on the diagram " + out.Notes[i].Diagram, about: "a note on a diagram", note: &out.Notes[i]})
	}
	return cs
}

// checkInput is one check request: each sentence with the facts it cites.
func (s *seeding) checkInput(batch []sentence, facts func(string) string) string {
	out := []string{"# " + s.m.Name}
	for _, c := range batch {
		out = append(out, "", fmt.Sprintf("## %s — %s", c.id, c.what), c.text(), "It cites:")
		for _, id := range c.cites() {
			out = append(out, "- ["+id+"] "+facts(id))
		}
	}
	return strings.Join(out, "\n")
}

// facts says what a citable ID is, as the facts hold it: what the check reads a sentence against.
func (s *seeding) facts(groups map[string]string) func(string) string {
	edges := map[string]string{}
	for _, e := range s.m.Edges {
		edges[e.From+">"+e.To] = short(e.From) + " " + e.Label + " " + short(e.To)
	}
	excerpts := map[string]core.Excerpt{}
	for _, x := range s.m.Evidence {
		excerpts[x.ID] = x
	}
	return func(id string) string {
		if g, ok := groups[id]; ok {
			return g
		}
		if id == "S" {
			return "what the repository says it is: " + clip(s.m.Description, 200)
		}
		if e, ok := edges[id]; ok {
			return e
		}
		if x, ok := excerpts[id]; ok {
			t := clip(x.Text, 220)
			if x.Of != "" {
				t += " (about " + x.Of + ")"
			}
			return t
		}
		if e, ok := s.entries[id]; ok {
			line := s.entryLabel(e)
			if e.Handler != "" {
				line += "; handled by " + e.Handler
			}
			if reach := s.reachLine([]string{id}); reach != "" {
				line += "; its flow: " + reach
			}
			if fails := s.failsOf([]string{id}); len(fails) > 0 {
				line += "; fails with: " + strings.Join(fails, "; ")
			}
			return line
		}
		if t, ok := strings.CutPrefix(id, "table:"); ok {
			for _, n := range s.m.Nodes {
				if n.Kind == core.Table && n.Name == t {
					var cols []string
					for _, c := range n.Columns {
						col := c.Name
						if c.References != "" {
							col += " → " + short(c.References)
						}
						cols = append(cols, col)
					}
					return "a table, columns " + clip(strings.Join(cols, ", "), 200)
				}
			}
		}
		if n, ok := s.nodes[id]; ok {
			line := fmt.Sprintf("%s %s", n.Kind, n.Name)
			if n.Technology != "" {
				line += " (" + n.Technology + ")"
			}
			if n.Parent != "" {
				line += " in " + short(n.Parent)
			}
			if len(n.Files) > 0 {
				line += "; files " + clip(strings.Join(n.Files, ", "), 120)
			}
			return line
		}
		return ""
	}
}

// applyCheck applies the check's verdicts: a rewrite replaces the sentence, a drop removes it — but
// the thesis, which is rewritten at most, never dropped. A sentence with no verdict is kept.
func applyCheck(out *Interpretation, cs []sentence, a checkAnswerJSON, fixes map[string]int) {
	byID := map[string]sentence{}
	for _, c := range cs {
		byID[c.id] = c
	}
	dropPoint, dropNote := map[*Point]bool{}, map[*Note]bool{}
	dropped := map[string]string{} // by sentence id, its words before it went
	narrowed := map[string]string{}
	for _, v := range a.Verdicts {
		c, ok := byID[strings.Trim(strings.TrimSpace(v.ID), "[]")]
		if !ok {
			fixes["check: a verdict for no sentence"]++
			continue
		}
		delete(byID, c.id)
		text := withoutLabels(strings.TrimSpace(v.Text), c.cites())
		switch {
		case v.Verdict == "rewrite" && text != "":
			fixes["check: rewritten"]++
			if old := c.text(); strings.TrimSpace(old) != text {
				narrowed[c.id] = old
			}
			switch {
			case c.claim != nil:
				c.claim.Text = text
			case c.point != nil:
				c.point.Text = text
			default:
				c.note.Text = text
			}
		case v.Verdict == "drop" && c.claim == &out.Thesis:
			fixes["check: the thesis kept, never dropped"]++
		case v.Verdict == "drop":
			fixes["check: dropped"]++
			dropped[c.id] = c.text()
			switch {
			case c.claim != nil:
				c.claim.Text = "" // an overview, how it fails or what it sets off: emptied, then left out
			case c.point != nil:
				dropPoint[c.point] = true
			default:
				dropNote[c.note] = true
			}
		}
	}
	// What the check took out, kept with why, in the order the sentences were written (AC-7).
	for _, c := range cs {
		if text, ok := dropped[c.id]; ok && strings.TrimSpace(text) != "" {
			out.LeftOut = append(out.LeftOut, LeftOut{About: c.about, Text: text, Why: "its facts don't support it"})
		}
		if old, ok := narrowed[c.id]; ok && strings.TrimSpace(old) != "" {
			out.LeftOut = append(out.LeftOut, LeftOut{About: c.about, Text: old, Now: c.text(), Why: "it said more than its facts; rewritten to say only what they support"})
		}
	}
	for i := range out.Features {
		if p := out.Features[i].Process; p != nil {
			if p.Fails != nil && p.Fails.Text == "" {
				p.Fails = nil
			}
			if p.Background != nil && p.Background.Text == "" {
				p.Background = nil
			}
			if p.Overview.Text == "" {
				p.Overview = Claim{}
			}
		}
	}
	review := out.Review[:0:0]
	for i := range out.Review {
		if !dropPoint[&out.Review[i]] {
			review = append(review, out.Review[i])
		}
	}
	notes := out.Notes[:0:0]
	for i := range out.Notes {
		if !dropNote[&out.Notes[i]] {
			notes = append(notes, out.Notes[i])
		}
	}
	out.Review, out.Notes = review, notes
}

// sent is one request's outcome: its call, kept for the run, and its error.
type sent struct {
	call Call
	ok   bool // a call worth keeping: answered, or failed after it was charged
	err  error
}

// fanOut runs n requests, at most parallel at once, each writing its own slot: what comes back is in
// the order asked, whatever order they finish in.
func fanOut(ctx context.Context, n, parallel int, do func(ctx context.Context, i int)) {
	if parallel < 1 {
		parallel = 1
	}
	var wg sync.WaitGroup
	slots := make(chan struct{}, parallel)
	for i := range n {
		if ctx.Err() != nil {
			break
		}
		slots <- struct{}{}
		wg.Add(1)
		go func(i int) {
			defer func() { <-slots; wg.Done() }()
			do(ctx, i)
		}(i)
	}
	wg.Wait()
}
