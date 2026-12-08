package semantic

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
)

// deep answers every request of a run for photos: the canned grouping and writing, a feature's account
// with a step out of order and no failure, a scenario, and a check that rewrites, drops, and tries to
// drop the thesis. It keeps what each stage was sent.
type deep struct {
	*answers
	feature, scenario, check string
	mu                       sync.Mutex
	by                       map[string][]string
}

func newDeep(t *testing.T) *deep {
	d := &deep{answers: canned(t), by: map[string][]string{}}
	d.feature = `{"overview":{"text":"An upload is kept, then its thumbnails and faces are made later.","cites":["route:server POST /api/assets","AssetThumbnail","svc:nowhere"]},
		"steps":[{"text":"The server takes the upload.","from":1},{"text":"It keeps the photo and hands its thumbnail on.","from":2},{"text":"Back again.","from":1},{"text":"Faces are found later.","from":4}],
		"fails":{"text":"None.","cites":[]},
		"background":{"text":"Thumbnails, then faces.","cites":["job:server AssetThumbnail","job:server FaceDetect"]}}`
	d.scenario = `{"title":"Maya backs up a photo","moment":"Saturday evening, on the web",
		"steps":[{"text":"Step 1: Maya uploads a photo.","from":1},{"text":"It is kept.","from":2},{"text":"Its faces are found later.","from":4}]}`
	d.check = `{"verdicts":[{"id":"s1","verdict":"drop","text":""},{"id":"s2","verdict":"rewrite","text":"An upload is kept, and its thumbnails are made later."},
		{"id":"s4","verdict":"drop","text":""},{"id":"s99","verdict":"keep","text":""}]}`
	for _, x := range []string{d.feature, d.scenario, d.check} {
		if !json.Valid([]byte(x)) {
			t.Fatal("a canned answer is not JSON")
		}
	}
	return d
}

func (d *deep) stage(stage, text string) Completer {
	return func(_ context.Context, system string, turns []Turn) (Reply, error) {
		d.mu.Lock()
		d.by[stage] = append(d.by[stage], turns[0].Text)
		d.mu.Unlock()
		return Reply{Text: text, Stop: "end_turn", InputTokens: 2000, OutputTokens: 400}, nil
	}
}

func (d *deep) run(t *testing.T, parallel int) *Interpretation {
	t.Helper()
	got, err := Interpret(context.Background(), d.completer("group"), GroupModel, d.completer("write"), Haiku,
		Depth{Feature: d.stage("feature", d.feature), Scenario: d.stage("scenario", d.scenario), Check: d.stage("check", d.check), Parallel: parallel},
		photos())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Each feature's process is told in its own request along the flow its page draws, before the writing,
// which is given it; the scenario is told along the same flow, the model never naming it; the check
// rewrites and drops what its facts do not support, but never the thesis.
func TestDepthTellsEachFeatureThenItsScenarioThenChecks(t *testing.T) {
	d := newDeep(t)
	got := d.run(t, 1)

	var stages []string
	for _, c := range got.Calls {
		stages = append(stages, c.Stage)
	}
	if strings.Join(stages, ",") != "group,feature,write,scenario,check" {
		t.Errorf("the requests went %v", stages)
	}
	p := got.Features[0].Process
	if p == nil || p.Flow != "route:server POST /api/assets" {
		t.Fatalf("the feature's process %+v: told along its largest chain's flow", p)
	}
	if len(p.Steps) != 3 || p.Steps[0].To != 1 || p.Steps[1].From != 2 || p.Steps[1].To != 3 || !p.Steps[2].Background || p.Steps[2].Background == p.Steps[1].Background {
		t.Errorf("the process's steps %+v: the one out of order dropped, the last in the background", p.Steps)
	}
	if p.Fails != nil || p.Background == nil || len(p.Background.Cites) != 2 {
		t.Errorf("a failure saying none is none; what it sets off cites both jobs: %+v, %+v", p.Fails, p.Background)
	}
	if !strings.Contains(d.by["feature"][0], "What its flows touch, to cite: [svc:server], [cmp:server/asset], [table:asset]") {
		t.Errorf("a feature's request does not list what it may cite:\n%s", d.by["feature"][0])
	}
	if cites := strings.Join(p.Overview.Cites, ","); cites != "route:server POST /api/assets,job:server AssetThumbnail" {
		t.Errorf("the overview cites %s: a job's bare name made its ID, the unknown dropped", cites)
	}
	if p.Overview.Text != "An upload is kept, and its thumbnails are made later." {
		t.Errorf("the check's rewrite: %q", p.Overview.Text)
	}
	if !strings.Contains(d.by["feature"][0], "## Its main flow, step by step") || !strings.Contains(d.by["feature"][0], "1. AssetController -> AssetService: upload") {
		t.Errorf("a feature's request:\n%s", d.by["feature"][0])
	}
	if !strings.Contains(d.sent[1], "As its own request told it: An upload is kept, then its thumbnails and faces are made later.") {
		t.Errorf("the writing request is not given the process as told:\n%s", d.sent[1])
	}

	if len(got.Scenarios) != 1 {
		t.Fatalf("scenarios %+v", got.Scenarios)
	}
	sc := got.Scenarios[0]
	if sc.Flow != p.Flow || sc.Feature != "feature:1" || sc.Moment == "" || len(sc.Steps) != 3 || !sc.Steps[2].Background || sc.Steps[0].Text != "Maya uploads a photo." {
		t.Errorf("the scenario %+v: along its feature's flow, its moment, its later steps in the background", sc)
	}
	if !strings.Contains(d.by["scenario"][0], "## The flow to walk along") || !strings.Contains(d.by["scenario"][0], "An upload is kept, then") ||
		!strings.Contains(d.by["scenario"][0], "The person: Maya") {
		t.Errorf("a scenario's request:\n%s", d.by["scenario"][0])
	}

	if got.Thesis.Text == "" || len(got.Review) != 2 {
		t.Errorf("the thesis kept, one review point dropped: %q, %d points", got.Thesis.Text, len(got.Review))
	}
	// What the check took out is kept, said as a reader would: what it was, its words, why.
	var drops, narrowed []LeftOut
	for _, x := range got.LeftOut {
		if x.Now == "" {
			drops = append(drops, x)
		} else {
			narrowed = append(narrowed, x)
		}
	}
	if len(drops) != 1 || drops[0].About != "a point of the review" || drops[0].Text == "" || drops[0].Why != "its facts don't support it" {
		t.Errorf("what was taken out: %+v — want the dropped review point, its words and why", drops)
	}
	if len(narrowed) != 1 || narrowed[0].Now != "An upload is kept, and its thumbnails are made later." || narrowed[0].Text == narrowed[0].Now || !strings.HasPrefix(narrowed[0].About, "what the feature") {
		t.Errorf("what was narrowed: %+v — want the overview, as written and as rewritten", narrowed)
	}
	check := d.by["check"][0]
	if strings.Contains(check, "what it sets off") || strings.Contains(check, "how it fails") {
		t.Errorf("the check reads what is told from the flow:\n%s", check)
	}
	if !strings.Contains(check, "## s1 — the thesis") || !strings.Contains(check, "- [svc:server] application server (NestJS)") ||
		!strings.Contains(check, "- [route:server POST /api/assets] POST /api/assets; handled by AssetController.upload; its flow: tables asset(w)") {
		t.Errorf("the check's request does not show each sentence with what it cites:\n%s", check)
	}
	for _, want := range []string{"check: rewritten", "check: dropped", "check: the thesis kept, never dropped", "check: a verdict for no sentence",
		"features: a job's bare name made its ID", "features: unresolved citation dropped", "features: a step out of order or beyond the flow dropped",
		"features: a sentence saying none made none", "scenarios: a step's label set aside"} {
		if got.Fixes[want] == 0 {
			t.Errorf("fixes %v lack %q", got.Fixes, want)
		}
	}
}

// Requests side by side change nothing: what comes back is in the order asked.
func TestDepthSideBySideIsTheSame(t *testing.T) {
	first, _ := json.Marshal(newDeep(t).run(t, 1))
	for range 5 {
		if again, _ := json.Marshal(newDeep(t).run(t, 4)); string(again) != string(first) {
			t.Fatal("four at once differs from one at a time")
		}
	}
}

// A feature's answer that cannot be used leaves its process untold and the run goes on, paid for.
func TestAFeatureAnswerCutOffLeavesItUntold(t *testing.T) {
	d := newDeep(t)
	cut := func(context.Context, string, []Turn) (Reply, error) {
		return Reply{Text: `{"overview":`, Stop: "max_tokens", InputTokens: 2000, OutputTokens: 16000}, nil
	}
	got, err := Interpret(context.Background(), d.completer("group"), GroupModel, d.completer("write"), Haiku,
		Depth{Feature: cut, Scenario: d.stage("scenario", d.scenario)}, photos())
	if err != nil {
		t.Fatal(err)
	}
	if got.Features[0].Process != nil || got.Fixes["features: an answer not usable, its process left untold"] != 1 || len(got.Calls) != 4 {
		t.Errorf("process %+v, fixes %v, %d calls", got.Features[0].Process, got.Fixes, len(got.Calls))
	}
	if len(got.Scenarios) != 1 {
		t.Errorf("the scenario is still told: %+v", got.Scenarios)
	}
}

// Before anything is sent, every request is planned: the grouping, the writing, a feature's for each of
// the largest chains worth telling, a scenario's for the first of them, the check.
func TestEveryRequestIsPlanned(t *testing.T) {
	kinds := map[string]int{}
	for _, p := range InterpretPlans(photos()) {
		kinds[p.Stage]++
		if p.Answer <= 0 || p.Prompt == "" {
			t.Errorf("plan %s: answer %d, prompt %d bytes", p.Stage, p.Answer, len(p.Prompt))
		}
	}
	if kinds["group"] != 1 || kinds["write"] != 1 || kinds["feature"] == 0 || kinds["scenario"] == 0 || kinds["scenario"] > kinds["feature"] || kinds["check"] == 0 {
		t.Errorf("planned %v", kinds)
	}
}

// A step's own label is set aside, a number that begins its sentence is not; an answer saying none in
// words is no sentence.
func TestAStepsLabelAndASentenceSayingNone(t *testing.T) {
	for in, want := range map[string]string{"Step 2: It is kept.": "It is kept.", "step 3 It ships.": "It ships.", "4. Done.": "Done.",
		"404 – not found is answered.": "404 – not found is answered.", "3 photos are kept.": "3 photos are kept."} {
		got := in
		if m := stepLabel.FindString(in); m != "" {
			got = in[len(m):]
		}
		if got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	for _, x := range []string{"None", "None.", "n/a", " nothing ", "—"} {
		if !saysNothing(x) {
			t.Errorf("%q says something", x)
		}
	}
	if saysNothing("None of its steps fails.") {
		t.Error("a sentence beginning with None says nothing")
	}
}

// Steps numbered as their own sentences over a long flow would each sit on the wrong step: set aside.
// One sentence a step, a short flow is numbered 1, 2, 3 rightly.
func TestStepsNumberedAsSentencesAreSetAside(t *testing.T) {
	long := make([]givenStep, 32)
	short := make([]givenStep, 4)
	own := []rawStep{{"a", 1}, {"b", 2}, {"c", 3}, {"d", 4}}
	fixes := map[string]int{}
	if p := fixProcess(featureAnswerJSON{Overview: rawClaim{Text: "It checks the plan."}, Steps: own}, "route:x", long, newCiter(map[string]bool{}, nil, fixes), fixes); p == nil || p.Steps != nil || p.Overview.Text == "" {
		t.Errorf("a long flow numbered as sentences: %+v", p)
	}
	if fixes["features: steps numbered as sentences, not as the flow's, set aside"] != 1 {
		t.Errorf("fixes %v", fixes)
	}
	if p := fixProcess(featureAnswerJSON{Steps: own}, "route:x", short, newCiter(map[string]bool{}, nil, fixes), fixes); p == nil || len(p.Steps) != 4 {
		t.Errorf("a short flow told a sentence a step: %+v", p)
	}
	spread := []rawStep{{"a", 1}, {"b", 9}, {"c", 20}, {"d", 30}}
	if p := fixProcess(featureAnswerJSON{Steps: spread}, "route:x", long, newCiter(map[string]bool{}, nil, fixes), fixes); p == nil || len(p.Steps) != 4 {
		t.Errorf("a long flow numbered as the flow's: %+v", p)
	}
}

// A chain named by one of its entry points, or by its seed's ID with its line after it, is that chain:
// normalised, not dropped as unknown.
func TestAChainNamedByItsEntryOrItsLineIsThatChain(t *testing.T) {
	s := seed(photos())
	upload := s.seedOf["route:server POST /api/assets"]
	page := s.seedOf["page:web /albums"]
	var a stage1Answer
	if err := json.Unmarshal([]byte(`{"processes":[{"name":"Library","line":"Photos.","starts":"x","ends":"y",
		"chains":["route:server POST /api/assets","`+page+` — the albums page, and 1 route"]}]}`), &a); err != nil {
		t.Fatal(err)
	}
	g, fixes := s.fixGroups(a)
	if len(g.Processes) == 0 || !contains(g.Processes[0].Seeds, upload) || !contains(g.Processes[0].Seeds, page) ||
		fixes["processes: unknown id dropped"] != 0 || fixes["processes: id normalised"] != 2 {
		t.Errorf("processes %+v, fixes %v", g.Processes, fixes)
	}
}

// A rewrite keeps no fact's label in its words: the check was shown "[code:19] …" and wrote
// "(code:19)" into the sentence, which a reader can't use. Only a group of the sentence's own cites
// goes; anything else in brackets stays.
func TestRewritesKeepNoLabels(t *testing.T) {
	cites := []string{"code:19", "code:26", "svc:api", "table:orders"}
	for in, want := range map[string]string{
		"An organiser creates an event as a draft (code:19), and the event is put on sale.": "An organiser creates an event as a draft, and the event is put on sale.",
		"The API [svc:api, table:orders] keeps orders.":                                     "The API keeps orders.",
		"It keeps the hold for 10 minutes (by default).":                                    "It keeps the hold for 10 minutes (by default).",
		"A refund (code:26) is recorded (code:19).":                                         "A refund is recorded.",
		"A buyer asks for a refund (code:99).":                                              "A buyer asks for a refund (code:99).",
	} {
		if got := withoutLabels(in, cites); got != want {
			t.Errorf("%q:\n got %q\nwant %q", in, got, want)
		}
	}
}
