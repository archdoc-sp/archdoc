package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// Interpret explains a model the way an architect would: what the system is and how it is organised
// (the thesis), its features, concepts and areas, a few key scenarios told across flows and the
// background work they set off, and a review. From facts — what the model already proves — and the
// evidence its people wrote beside them, cited as facts are (interpret_evidence.go):
//
//  1. The grouping request names and merges the seeds archdoc made by rule (interpret_seeds.go) into
//     concepts, areas and features — each feature a process, from the chains the entry points make by
//     how data moves — and says which chains are supporting, no process of the system's users. It never
//     splits a seed, so whatever it answers, every group is a union of groups a rule made.
//  2. One request for each feature tells its process along the flow its page draws (interpret_depth.go).
//  3. The writing request writes the thesis, the review and the diagrams' notes from a summary of those
//     groups and processes.
//  4. One request for each scenario, an example of one of the largest features, walks its flow with a
//     person and a moment; and the check reads every sentence that cites against what it cites.
//
// Nothing is sent back for repair: what the model gets wrong mechanically is fixed in code and
// counted (interpret_fix.go), and every claim it makes cites facts that resolve, or is dropped.
// Before the requests of step 2 to 4, measured on Immich: about 1¢ for a first read with Haiku writing,
// 5¢ with Sonnet.

// The models the requests go to: the grouping's, and the writing's, which the rest go to as well. Both
// are Haiku by default: measured on three repositories, its
// writing matched Sonnet's at a twentieth of the cost, once the slips it makes more often — shortened
// IDs, steps given the same start, too many points — are repaired in code (interpret_fix.go). Sonnet
// stays a choice of the caller's (decisions, 18 Nov 2026).
const (
	Haiku      = "claude-haiku-5-5"
	Sonnet     = "claude-sonnet-5-5"
	GroupModel = Haiku
	WriteModel = Haiku
)

// The marks a claim carries (platform-surface §4.7): Proven when it rests on facts alone, a grouping a
// rule made; Written by AI when a model wrote it on top of them.
const (
	Proven      = "proven"
	WrittenByAI = "written-by-ai"
)

// Interpretation is what Interpret makes of a model: every claim with the facts it cites and its
// mark, and what it cost.
type Interpretation struct {
	Thesis Claim `json:"thesis"`
	// Features are the program's processes, each followed end to end: a group of chains, with what
	// starts it and what it ends in.
	Features []Group `json:"features"`
	// Supporting are the chains that are no process of the system's users: a health check, a development
	// tool. Listed apart, each with what it is and who uses it.
	Supporting []Support `json:"supporting,omitempty"`
	// Concepts are the domain's things, each a group of tables.
	Concepts []Group `json:"concepts"`
	// Areas divide the components of AreasOf, the container with the most, when it has enough to need
	// them.
	Areas     []Group    `json:"areas,omitempty"`
	AreasOf   string     `json:"areas_of,omitempty"`
	Scenarios []Scenario `json:"scenarios"`
	Review    []Point    `json:"review"`
	// Notes are what to notice in a diagram, by its name: at most one each, where there was something
	// worth saying.
	Notes []Note `json:"notes,omitempty"`
	// Flags are features that look drawn by container or by kind rather than by purpose. Said, not
	// changed.
	Flags []string `json:"flags,omitempty"`
	// Fixes counts what was corrected in code, by kind of correction.
	Fixes map[string]int `json:"fixes,omitempty"`
	// LeftOut is what the AI wrote and archdoc took out rather than show: each sentence the check
	// found its facts don't support, and each it narrowed to say only what they do — in the order
	// written. Kept so a reader knows what was not invented (Coverage, What wasn't read).
	LeftOut []LeftOut `json:"left_out,omitempty"`
	Calls   []Call    `json:"calls"`
	// Fingerprint is the architecture it explains: when the model's changes, it is out of date.
	Fingerprint string `json:"fingerprint,omitempty"`
	// Cost is the run's cost in US dollars; CostKnown is false when a model's price is unknown.
	Cost      float64 `json:"cost"`
	CostKnown bool    `json:"cost_known"`
}

// Claim is a sentence and the facts it rests on.
type Claim struct {
	Text  string   `json:"text"`
	Cites []string `json:"cites"`
	Mark  string   `json:"mark"`
}

// Group is a feature, a concept or an area: its name, one sentence, and what it holds — entry IDs, a
// concept's table IDs, an area's component IDs.
type Group struct {
	Name    string   `json:"name"`
	Says    string   `json:"says"`
	Members []string `json:"members"`
	// Starts and Ends are a feature's: what starts the process — a person, and where; a schedule;
	// another process — and what is true or visible when it is done. In the model's words.
	Starts string `json:"starts,omitempty"`
	Ends   string `json:"ends,omitempty"`
	// Chains are the chains a feature is made of, its largest first.
	Chains []string `json:"chains,omitempty"`
	// Process is a feature's process as its own request told it; nil where none was.
	Process *Process `json:"process,omitempty"`
	// Parts are the components a feature's flows pass through; empty for the others.
	Parts []string `json:"parts,omitempty"`
	// Everywhere is the area that holds the plumbing: the parts nearly every other one uses.
	Everywhere bool   `json:"everywhere,omitempty"`
	Mark       string `json:"mark"`
}

// Support is one chain that is no process of the system's users: what it is, and who uses it.
type Support struct {
	Chain   string   `json:"chain"`
	Members []string `json:"members"`
	What    string   `json:"what"`
	Who     string   `json:"who,omitempty"`
	Mark    string   `json:"mark"`
}

// Scenario is one example of a feature: one walk through it, told with a person and a moment, along a
// flow's steps and through the background work it sets off.
type Scenario struct {
	Title string `json:"title"` // a sentence with its person: "Maya backs up a photo from her phone"
	// Moment is who, when and where — made up, and nothing else is: "Saturday evening, on her phone".
	Moment string `json:"moment,omitempty"`
	// Feature is the feature it is an example of: "feature:2", the feature whose chains hold its flow.
	Feature string `json:"feature,omitempty"`
	// Flow is the entry point whose flow the story follows.
	Flow  string         `json:"flow"`
	Steps []ScenarioStep `json:"steps"`
	Mark  string         `json:"mark"`
}

// ScenarioStep is one sentence of a scenario, standing for steps From to To of the flow as the model
// was given it: the flow's own steps, then its background work numbered on.
type ScenarioStep struct {
	Text string `json:"text"`
	From int    `json:"from"`
	To   int    `json:"to"`
	// Background is a step that happens later, in a job: not while the request waits.
	Background bool `json:"background,omitempty"`
	// Crosses are the elements those steps touch: components, tables, jobs, routes.
	Crosses []string `json:"crosses,omitempty"`
}

// Point is one point of the review: an observation the facts show, or a question they cannot settle.
type Point struct {
	Text  string   `json:"text"`
	Kind  string   `json:"kind"` // "observation" or "question"
	Cites []string `json:"cites"`
	Mark  string   `json:"mark"`
}

// Note is what to notice in one diagram: the second half of its walkthrough, beneath the picture.
type Note struct {
	Diagram string   `json:"diagram"` // a view's name: "container", "component:svc:immich-server"
	Text    string   `json:"text"`
	Cites   []string `json:"cites"`
	Mark    string   `json:"mark"`
}

// LeftOut is one sentence the AI wrote that was taken out: what it was about, its words, and why.
type LeftOut struct {
	About string `json:"about"` // "what the system is", "what the feature Uploads does", "a point of the review"
	Text  string `json:"text"`  // what the AI wrote
	// Now is what it says instead, when it was narrowed rather than taken out.
	Now string `json:"now,omitempty"`
	Why string `json:"why"`
}

// Call is one request a run sent.
type Call struct {
	Stage        string  `json:"stage"` // "group" or "write"
	Model        string  `json:"model"`
	Stop         string  `json:"stop,omitempty"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	Cost         float64 `json:"cost"`
	CostKnown    bool    `json:"cost_known"`
}

const audience = "an architecture explanation of a software repository, for a developer who uses AI to write code " +
	"and can no longer keep up with what it built. They have some technical skill; what they lack is time."

const groupSystem = `You are grouping the parts of a software repository for ` + audience + `

archdoc has already made a first grouping by rule. Each seed below has an id. Name and merge seeds; never split ` +
	`one, and use the ids exactly as written.

- concepts: merge the table seeds into the domain's concepts, each a thing the system's users would recognise. ` +
	`Every table seed goes in exactly one concept. If there are no table seeds, give none.
- areas: merge the component seeds into 6 to 12 areas by responsibility. One seed already holds the shared ` +
	`plumbing and some join parts, by rule; the seed says why. Every component seed goes in exactly one area. If there ` +
	`are no component seeds, give none.
- processes: merge the chains into the processes of the program, 5 to 15. A process is one thing a person, a ` +
	`schedule or another process sets off, followed end to end: what starts it, what happens, what it ends in. Small ` +
	`actions on the same thing are one process: "Albums: create, share, delete". Each chain is entry points archdoc ` +
	`joined by how data moves — what writes a table with what reads it, a route with the jobs only it queues, a page ` +
	`with the routes it calls — so merge chains that are one process, and put each in exactly one process or in ` +
	`supporting. Name a process for what its users do, in their words, never for where it runs or how it starts: not ` +
	`"web app", "API server" or "background jobs". For each, one plain line; what starts it — a person and where, a ` +
	`schedule, another process, or something outside the repository; and what it ends in — what is true or visible ` +
	`when it is done.
- supporting: the chains that are no process of the system's users — a health check, its version, metrics, the ` +
	`API's description, development tools, seeding — each with what it is and who uses it. Only those: a chain ` +
	`someone uses to get something done belongs in a process.

Below the seeds is what the repository's people wrote about it — its README and documents — the words its ` +
	`pages show and its tests' names, and for each chain what its code says it does and how it fails. Use them to ` +
	`name each process for what its users do with it, in their words.

Give each group a short name and one plain sentence.`

const writeSystem = `You are writing ` + audience + ` Explain it the way a software architect would explain it to a colleague.

Below are archdoc's facts about the repository, each with an id in square brackets and proven at a line, and ` +
	`archdoc's grouping of them into concepts, areas and features — each feature a process, end to end, most told ` +
	`in a request of their own. Write:

- thesis: two to four sentences: what the system is and how it is organised: its shape, its main path, what ` +
	`sets it apart. The point of view an architect opens with, not an inventory. Cite the facts that show it.
- review: 3 to 8 points an architect would raise about the code: risks, couplings, inconsistencies, decisions ` +
	`worth knowing. Kind "observation" when the facts show it, "question" when they cannot settle it. Cite what each ` +
	`rests on. The concepts, areas and features are archdoc's grouping, not the code's: use them to explain, never ` +
	`review them.
- notes: for each diagram listed, one or two sentences on what to notice in it: what a reader looking at it ` +
	`would miss or should look at first. Name the diagram exactly as listed and cite the facts the note rests on. ` +
	`Leave out a diagram with nothing worth saying.

Beside the facts is what the repository's people wrote — its README and documents [readme:N] [doc:N], its ` +
	`tests' names [test:N], the words its pages show [ui:N], its code's doc comments [code:N]. Use them to say what ` +
	`things are for and how a person meets them, and cite them; prefer them to guessing from a name. A feature told in its own request says how it fails: the ` +
	`review may name how a process fails.

Cite facts by their exact id, without the brackets — as svc:api, table:album, feature:2 or readme:3 are written — never a ` +
	`number alone. Write plainly. Leave out what the facts do not support.`

// The two answers' shapes, enforced by structured outputs. A model writes an answer's fields in the
// order its schema lists them, so the order is kept as written — the summary before the details, a
// sentence before what it cites — rather than the alphabetical one a Go map would send. Writing the
// thesis last, after twenty notes, left it empty in two runs of six (18 Nov).
const (
	strJSON = `{"type":"string"}`
	arrJSON = `{"type":"array","items":{"type":"string"}}`
)

func groupsJSON(field string) string {
	return `{"type":"array","items":{"type":"object","additionalProperties":false,"required":["name","` + field + `","seeds"],` +
		`"properties":{"name":` + strJSON + `,"` + field + `":` + strJSON + `,"seeds":` + arrJSON + `}}}`
}

// processesJSON is a process's shape: its name and line before what starts it and what it ends in, the
// chains it is made of last.
const processesJSON = `{"type":"array","items":{"type":"object","additionalProperties":false,"required":["name","line","starts","ends","chains"],` +
	`"properties":{"name":` + strJSON + `,"line":` + strJSON + `,` +
	`"starts":{"type":"string","description":"What starts it: a person and where, a schedule, another process"},` +
	`"ends":{"type":"string","description":"What is true or visible when it is done"},"chains":` + arrJSON + `}}}`

// supportingJSON is a supporting chain's shape: which, what it is, who uses it.
const supportingJSON = `{"type":"array","items":{"type":"object","additionalProperties":false,"required":["chain","what","who"],` +
	`"properties":{"chain":` + strJSON + `,"what":` + strJSON + `,"who":` + strJSON + `}}}`

func objectSchema(required []string, properties string) map[string]any {
	return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": json.RawMessage(properties)}
}

// GroupSchema and WriteSchema are the two answers' shapes.
var (
	GroupSchema = objectSchema([]string{"concepts", "areas", "processes", "supporting"},
		`{"concepts":`+groupsJSON("meaning")+`,"areas":`+groupsJSON("responsibility")+`,"processes":`+processesJSON+`,"supporting":`+supportingJSON+`}`)
	WriteSchema = objectSchema([]string{"thesis", "review", "notes"}, `{`+
		`"thesis":{"type":"object","additionalProperties":false,"required":["text","cites"],"properties":{"text":`+strJSON+`,"cites":`+arrJSON+`}},`+
		`"review":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["text","kind","cites"],"properties":{`+
		`"text":`+strJSON+`,"kind":{"type":"string","enum":["observation","question"]},"cites":`+arrJSON+`}}},`+
		`"notes":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["diagram","text","cites"],"properties":{`+
		`"diagram":`+strJSON+`,"text":`+strJSON+`,"cites":`+arrJSON+`}}}}`)
)

// Before sending, only a request's size is known. Measured on Immich: the ids and paths these
// requests are made of tokenise densely, about 2.4 characters a token. Stage 1 answers about fifty
// tokens per seed it names and merges (Immich: 187 seeds, about 10,000 tokens); stage 2 about 3,000.
//
// GroupCap bounds stage 1's answer with its reasoning, which counts against the same cap: on Immich,
// gpt-oss thought for about 12,500 tokens before an answer of 1,700, and Haiku and gpt-oss were both cut
// off at 16,000 (25 Nov). The cap is what a runaway may cost, not what an answer does: 32,000 tokens
// is 1.6¢ with Haiku. Stage 2 keeps 16,000.
const (
	charsPerToken     = 2.4
	writeAnswerTokens = 3000
	answerCap         = 16000
	GroupCap          = 32000
	WriteCap          = 16000
)

// Sized is one request Interpret would send: its stage — "group", "write", "feature", "scenario" or
// "check" — and the tokens its answer should come to.
type Sized struct {
	Planned
	Stage  string
	Answer int64
}

// maxProcesses is the most processes the grouping request asks for: what the requests after it are
// sized by, before it has answered.
const maxProcesses = 15

// InterpretPlans are the requests Interpret would send for m, without sending them, each with what its
// answer should come to. Those after the grouping depend on its answer, so they are sized with every
// seed a group of its own: the writing request an upper bound; a feature's for each of the largest
// chains worth telling, as many as the grouping is asked for at most; a scenario's for the first of
// those; and the check for each one's overview.
func InterpretPlans(m core.Model) []Sized {
	s := seed(m)
	u := s.ungrouped()
	seeds := len(s.tableIDs) + len(s.areaIDs) + len(s.seedIDs)
	out := []Sized{
		{Planned{Element: core.SystemID, System: groupSystem, Prompt: s.groupInput()}, "group", min(answerCap, int64(300+50*seeds))},
		{Planned{Element: core.SystemID, System: writeSystem, Prompt: s.summary(u, nil)}, "write", writeAnswerTokens},
	}
	tell := s.toTell(u)
	tell = tell[:min(maxProcesses, len(tell))]
	var cs []sentence
	for _, t := range tell {
		prompt, _ := s.featureInput(t.n, t.f, t.flow)
		out = append(out, Sized{Planned{Element: core.SystemID, System: featureSystem, Prompt: prompt}, "feature", featureAnswer})
		members := s.expand("processes", t.f.Seeds)
		cs = append(cs, sentence{what: "a feature", claim: &Claim{Text: t.f.Name, Cites: members[:min(4, len(members))]}})
	}
	for i, t := range tell[:min(examples, len(tell))] {
		prompt, _ := s.scenarioInput(i, t.n, t.f, nil, t.flow)
		out = append(out, Sized{Planned{Element: core.SystemID, System: scenarioSystem, Prompt: prompt}, "scenario", scenarioAnswer})
	}
	for i := range cs {
		cs[i].id = fmt.Sprintf("s%d", i+1)
	}
	facts := s.facts(nil)
	for i := 0; i < len(cs); i += checkBatch {
		batch := cs[i:min(i+checkBatch, len(cs))]
		out = append(out, Sized{Planned{Element: core.SystemID, System: checkSystem, Prompt: s.checkInput(batch, facts)}, "check", int64(checkedSentence * len(batch))})
	}
	return out
}

// Tokens estimates the tokens a request of Interpret sends.
func (p Planned) Tokens() int64 { return int64(float64(p.Bytes()) / charsPerToken) }

// ungrouped is every seed a group of its own: what stage 2 is sized by before stage 1 has answered.
func (s *seeding) ungrouped() grouping {
	var g grouping
	for _, id := range s.tableIDs {
		g.Concepts = append(g.Concepts, rawGroup{Name: s.tables[id].Key, Seeds: []string{id}})
	}
	for _, id := range s.areaIDs {
		g.Areas = append(g.Areas, rawGroup{Name: id, Seeds: []string{id}})
	}
	for _, id := range s.seedIDs {
		g.Processes = append(g.Processes, rawGroup{Name: s.seeds[id].Key, Seeds: []string{id}})
	}
	return g
}

// ErrNotUsable is an answer with nothing to show: no thesis twice over, or nothing left once its
// unresolved citations are dropped.
var ErrNotUsable = errors.New("the explanation cited nothing that resolves")

// Interpret sends the requests: group answers the grouping and write the writing, each on the model
// named beside it, which is what its cost is counted at; d's the rest, on the writing's model, those of
// one kind side by side as d allows. Whatever happened, the calls sent so far come back with their cost,
// so a failure is still accounted for.
func Interpret(ctx context.Context, group Completer, groupModel string, write Completer, writeModel string, d Depth, m core.Model) (*Interpretation, error) {
	s := seed(m)
	out := &Interpretation{CostKnown: true, Fixes: map[string]int{}}
	keepCall := func(r sent) {
		if r.ok {
			out.Calls = append(out.Calls, r.call)
			out.Cost += r.call.Cost
			out.CostKnown = out.CostKnown && r.call.CostKnown
		}
	}
	ask := func(ctx context.Context, stage, model string, complete Completer, system, prompt string, into any) sent {
		reply, err := complete(ctx, system, []Turn{{Role: "user", Text: prompt}})
		c := Call{Stage: stage, Model: model, Stop: reply.Stop, InputTokens: reply.InputTokens, OutputTokens: reply.OutputTokens}
		c.Cost, c.CostKnown = Cost(model, reply.InputTokens, reply.OutputTokens)
		r := sent{call: c, ok: err == nil || reply.InputTokens > 0}
		switch {
		case err != nil:
			r.err = err
		case reply.Refused:
			r.err = fmt.Errorf("%s: the model declined to answer", stage)
		case reply.Stop == "max_tokens":
			r.err = fmt.Errorf("%s: the answer was cut off at %d tokens", stage, reply.OutputTokens)
		default:
			if err := json.Unmarshal([]byte(reply.Text), into); err != nil {
				r.err = fmt.Errorf("%s: the answer is not the schema's: %w", stage, err)
			}
		}
		return r
	}
	call := func(stage, model string, complete Completer, system, prompt string, into any) error {
		r := ask(ctx, stage, model, complete, system, prompt, into)
		keepCall(r)
		return r.err
	}

	var a1 stage1Answer
	if err := call("group", groupModel, group, groupSystem, s.groupInput(), &a1); err != nil {
		return out, err
	}
	g, fixes := s.fixGroups(a1)
	merge(out.Fixes, fixes)
	out.Flags = s.drawnByContainer(g)
	out.Features, out.Concepts, out.Areas = s.features(g), s.concepts(g), s.areaGroups(g)
	out.Supporting = s.supporting(g)
	if len(out.Areas) > 0 {
		out.AreasOf = s.areaOf
	}
	ids := citable(m)
	names := s.groupNames(g, ids)

	// Each feature's process, told along the flow its page draws, in a request of its own.
	tell := s.toTell(g)
	procs := make([]*Process, len(out.Features))
	if d.Feature != nil && len(tell) > 0 {
		results, answers, given := make([]sent, len(tell)), make([]featureAnswerJSON, len(tell)), make([][]givenStep, len(tell))
		fanOut(ctx, len(tell), d.Parallel, func(ctx context.Context, i int) {
			prompt, steps := s.featureInput(tell[i].n, tell[i].f, tell[i].flow)
			given[i] = steps
			results[i] = ask(ctx, "feature", writeModel, d.Feature, featureSystem, prompt, &answers[i])
		})
		if err := ctx.Err(); err != nil {
			return out, err
		}
		for i, t := range tell {
			keepCall(results[i])
			if results[i].err != nil {
				out.Fixes["features: an answer not usable, its process left untold"]++
				continue
			}
			p := fixProcess(answers[i], t.flow, given[i], newCiter(ids, names, out.Fixes), out.Fixes)
			procs[t.n-1] = p
			out.Features[t.n-1].Process = p
		}
	}

	summary := s.summary(g, procs)
	var a2 stage2Answer
	if err := call("write", writeModel, write, writeSystem, summary, &a2); err != nil {
		return out, err
	}
	// An answer with no thesis has nothing to open with: it is asked for once more, and paid for.
	if strings.TrimSpace(a2.Thesis.Text) == "" {
		out.Fixes["write: sent again, the thesis was empty"]++
		a2 = stage2Answer{}
		if err := call("write", writeModel, write, writeSystem, summary, &a2); err != nil {
			return out, err
		}
		if strings.TrimSpace(a2.Thesis.Text) == "" {
			return out, ErrNotUsable
		}
	}
	out.Thesis, out.Review, out.Notes = fixWriting(a2, newCiter(ids, names, out.Fixes), diagramNames(m), out.Fixes)

	// The scenarios: one for each of the largest features told, along the same flow, each its own request.
	if d.Scenario != nil {
		picks := tell[:min(examples, len(tell))]
		results, answers, given := make([]sent, len(picks)), make([]scenarioAnswerJSON, len(picks)), make([][]givenStep, len(picks))
		fanOut(ctx, len(picks), d.Parallel, func(ctx context.Context, i int) {
			prompt, steps := s.scenarioInput(i, picks[i].n, picks[i].f, procs[picks[i].n-1], picks[i].flow)
			given[i] = steps
			results[i] = ask(ctx, "scenario", writeModel, d.Scenario, scenarioSystem, prompt, &answers[i])
		})
		if err := ctx.Err(); err != nil {
			return out, err
		}
		for i, t := range picks {
			keepCall(results[i])
			a := answers[i]
			switch {
			case results[i].err != nil:
				out.Fixes["scenarios: an answer not usable, left out"]++
				continue
			case strings.TrimSpace(a.Title) == "":
				out.Fixes["scenarios: dropped, no title"]++
				continue
			}
			steps, ok := walk(a.Steps, given[i], strings.HasPrefix(t.flow, "job:"), true, "scenarios", out.Fixes)
			if !ok {
				out.Fixes["scenarios: dropped, its step numbers do not rise from 1 within the flow"]++
				continue
			}
			out.Scenarios = append(out.Scenarios, Scenario{Title: strings.TrimSpace(a.Title), Moment: strings.TrimSpace(a.Moment),
				Feature: fmt.Sprintf("feature:%d", t.n), Flow: t.flow, Steps: steps, Mark: WrittenByAI})
		}
	}

	// The check: every sentence that cites, read against what it cites, in batches side by side.
	if d.Check != nil {
		cs := toCheck(out)
		facts := s.facts(groupLines(out))
		var batches [][]sentence
		for i := 0; i < len(cs); i += checkBatch {
			batches = append(batches, cs[i:min(i+checkBatch, len(cs))])
		}
		results, answers := make([]sent, len(batches)), make([]checkAnswerJSON, len(batches))
		fanOut(ctx, len(batches), d.Parallel, func(ctx context.Context, i int) {
			results[i] = ask(ctx, "check", writeModel, d.Check, checkSystem, s.checkInput(batches[i], facts), &answers[i])
		})
		if err := ctx.Err(); err != nil {
			return out, err
		}
		var all checkAnswerJSON
		for i := range batches {
			keepCall(results[i])
			if results[i].err != nil {
				out.Fixes["check: an answer not usable, its sentences kept as written"]++
				continue
			}
			all.Verdicts = append(all.Verdicts, answers[i].Verdicts...)
		}
		applyCheck(out, cs, all, out.Fixes)
	}

	if len(out.Fixes) == 0 {
		out.Fixes = nil
	}
	if len(out.Thesis.Cites) == 0 && len(out.Review) == 0 {
		return out, ErrNotUsable
	}
	// What it says is for reading: the facts' labels, which the model may have written in, go.
	out.Unlabel()
	return out, nil
}

// groupLines say what each group is, by its ID: what the check reads a sentence citing a group against.
func groupLines(out *Interpretation) map[string]string {
	lines := map[string]string{}
	for i, f := range out.Features {
		line := fmt.Sprintf("archdoc's feature %s: %s", f.Name, f.Says)
		if f.Starts != "" {
			line += " Starts: " + f.Starts + "."
		}
		if f.Ends != "" {
			line += " Ends: " + f.Ends + "."
		}
		lines[fmt.Sprintf("feature:%d", i+1)] = line
	}
	for i, c := range out.Concepts {
		lines[fmt.Sprintf("concept:%d", i+1)] = fmt.Sprintf("archdoc's concept %s: %s Tables: %s", c.Name, c.Says, strings.Join(c.Members, ", "))
	}
	for i, a := range out.Areas {
		lines[fmt.Sprintf("area:%d", i+1)] = fmt.Sprintf("archdoc's area %s: %s", a.Name, a.Says)
	}
	return lines
}

func merge(into, from map[string]int) {
	for k, v := range from {
		into[k] += v
	}
}

func mark(g rawGroup) string {
	if g.ByRule {
		return Proven
	}
	return WrittenByAI
}

// features are the processes in the order the summary numbered them, largest first, so feature:N in a
// citation is the Nth.
func (s *seeding) features(g grouping) []Group {
	var out []Group
	for _, f := range g.largestFirst(s) {
		members := s.expand("processes", f.Seeds)
		parts := map[string]bool{}
		for _, x := range members {
			if c := s.entries[x].Component; c != "" {
				parts[c] = true
			}
			if r := s.reach[x]; r != nil {
				for _, c := range r.components {
					parts[c] = true
				}
			}
		}
		var chains []string
		for _, sd := range f.Seeds {
			chains = append(chains, s.seeds[sd].Chain)
		}
		out = append(out, Group{Name: f.Name, Says: f.Says, Starts: f.Starts, Ends: f.Ends, Members: members, Chains: chains,
			Parts: sortedKeys(parts), Mark: mark(f)})
	}
	return out
}

// supporting are the chains the model named no process, in the order the chains are.
func (s *seeding) supporting(g grouping) []Support {
	var out []Support
	for _, x := range g.Supporting {
		sd := s.seeds[x.Seed]
		out = append(out, Support{Chain: sd.Chain, Members: sd.Members, What: x.What, Who: x.Who, Mark: WrittenByAI})
	}
	return out
}

func (s *seeding) concepts(g grouping) []Group {
	tableID := map[string]string{}
	for _, n := range s.m.Nodes {
		if n.Kind == core.Table {
			tableID[n.Name] = n.ID
		}
	}
	var out []Group
	for _, c := range g.Concepts {
		var members []string
		for _, t := range s.expand("concepts", c.Seeds) {
			members = append(members, tableID[t])
		}
		out = append(out, Group{Name: c.Name, Says: c.Says, Members: members, Mark: mark(c)})
	}
	return out
}

func (s *seeding) areaGroups(g grouping) []Group {
	var out []Group
	for _, a := range g.Areas {
		out = append(out, Group{Name: a.Name, Says: a.Says, Members: s.expand("areas", a.Seeds),
			Everywhere: contains(a.Seeds, "plumbing"), Mark: mark(a)})
	}
	return out
}
