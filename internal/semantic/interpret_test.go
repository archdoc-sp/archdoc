package semantic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/model"
)

// photos is a small system with everything the seeds join on: an audit table, a container with
// enough components to need areas and a part they all use, routes for users and for administrators,
// a page that calls routes across the API, jobs that queue jobs, and a command — and its chains, as the
// model is derived with them.
func photos() core.Model {
	p := func(f string, l int) core.Provenance { return core.Provenance{File: f, Line: l} }
	m := core.Model{Name: "photos", Description: "Keeps your photos."}
	m.Nodes = []core.Node{
		{ID: "svc:server", Name: "server", Kind: core.Application, Technology: "NestJS"},
		{ID: "app:web", Name: "web", Kind: core.Application, Technology: "SvelteKit"},
		{ID: "svc:db", Name: "db", Kind: core.Datastore, Technology: "PostgreSQL"},
		{ID: "table:asset", Name: "asset", Kind: core.Table, Parent: "svc:db", Columns: []core.Column{{Name: "id", Primary: true}}},
		{ID: "table:asset_audit", Name: "asset_audit", Kind: core.Table, Parent: "svc:db", Columns: []core.Column{{Name: "asset_id", References: "table:asset"}}},
		{ID: "table:album", Name: "album", Kind: core.Table, Parent: "svc:db", Columns: []core.Column{{Name: "cover", References: "table:asset"}}},
		{ID: "cmp:web/routes", Name: "routes", Kind: core.Component, Parent: "app:web", Files: []string{"web/src/routes/albums/+page.svelte"}},
	}
	parts := []string{"asset", "album", "user", "face", "utils"}
	for i := 5; i < 20; i++ {
		parts = append(parts, fmt.Sprintf("part%02d", i))
	}
	for _, n := range parts {
		m.Nodes = append(m.Nodes, core.Node{ID: "cmp:server/" + n, Name: n, Kind: core.Component, Parent: "svc:server",
			Files: []string{"server/src/" + n + "/" + n + ".ts"}})
	}
	m.Edges = []core.Edge{
		{From: "app:web", To: "svc:server", Label: callsAPI},
		{From: "svc:server", To: "svc:db", Label: "reads from and writes to"},
	}
	for _, n := range parts {
		if n != "utils" {
			m.Edges = append(m.Edges, core.Edge{From: "cmp:server/" + n, To: "cmp:server/utils", Label: "uses", Weight: 2})
		}
	}
	route := func(method, path, comp, handler string) core.Entry {
		return core.Entry{ID: "route:server " + method + " " + path, Kind: "http", Method: method, Path: path, Handler: handler,
			Container: "svc:server", Component: "cmp:server/" + comp, Prov: p("server/src/"+comp+"/"+comp+".controller.ts", 3)}
	}
	m.Entries = []core.Entry{
		route("GET", "/api/assets", "asset", "AssetController.getAll"),
		route("POST", "/api/assets", "asset", "AssetController.upload"),
		route("GET", "/api/albums", "album", "AlbumController.getAll"),
		route("GET", "/api/users", "user", "UserController.me"),
		route("GET", "/api/admin/users", "user", "UserAdminController.list"),
		{ID: "job:server AssetThumbnail", Kind: "job", Path: "AssetThumbnail", Handler: "AssetService.thumbnail",
			Container: "svc:server", Component: "cmp:server/asset", Prov: p("server/src/asset/asset.service.ts", 40)},
		{ID: "job:server FaceDetect", Kind: "job", Path: "FaceDetect", Handler: "FaceService.detect",
			Container: "svc:server", Component: "cmp:server/face", Prov: p("server/src/face/face.service.ts", 12)},
		{ID: "page:web /albums", Kind: "page", Path: "/albums", Container: "app:web", Component: "cmp:web/routes",
			Prov: p("web/src/routes/albums/+page.svelte", 1)},
		{ID: "command:server grant-admin", Kind: "command", Path: "grant-admin", Container: "svc:server", Component: "cmp:server/part05",
			Prov: p("server/src/commands/grant-admin.ts", 5)},
	}
	m.Flows = []core.Flow{
		{Entry: "route:server POST /api/assets", Participants: []core.Participant{
			{ID: "AssetController", Name: "AssetController", Kind: "class", Component: "cmp:server/asset"},
			{ID: "AssetService", Name: "AssetService", Kind: "class", Component: "cmp:server/asset"},
			{ID: "table:asset", Name: "asset", Kind: "table", Element: "table:asset"},
			{ID: "job:AssetThumbnail", Name: "AssetThumbnail", Kind: "job", Element: "job:server AssetThumbnail"},
		}, Steps: []core.Step{
			{From: "AssetController", To: "AssetService", Call: "upload"},
			{From: "AssetService", To: "table:asset", Call: "writes", Depth: 1},
			{From: "AssetService", To: "job:AssetThumbnail", Call: "queues", Depth: 1},
		}},
		{Entry: "job:server AssetThumbnail", Participants: []core.Participant{
			{ID: "AssetService", Name: "AssetService", Kind: "class", Component: "cmp:server/asset"},
			{ID: "job:FaceDetect", Name: "FaceDetect", Kind: "job", Element: "job:server FaceDetect"},
		}, Steps: []core.Step{{From: "AssetService", To: "job:FaceDetect", Call: "queues"}}},
		{Entry: "page:web /albums", Participants: []core.Participant{
			{ID: "page", Name: "albums page", Kind: "module", Component: "cmp:web/routes"},
			{ID: "route", Name: "GET /api/albums", Kind: "route", Element: "route:server GET /api/albums"},
		}, Steps: []core.Step{{From: "page", To: "route", Call: "getAll"}}},
		{Entry: "command:server grant-admin", Participants: []core.Participant{
			{ID: "GrantAdmin", Name: "GrantAdmin", Kind: "class", Component: "cmp:server/part05"},
			{ID: "UserService", Name: "UserService", Kind: "class", Component: "cmp:server/user"},
		}, Steps: []core.Step{{From: "GrantAdmin", To: "UserService", Call: "update"}}},
	}
	m.Chains = model.Chains(m)
	return m
}

// The entry-point seeds are the chains: the upload with the jobs only it sets off, the page with the
// route it calls; what joins nothing a seed of its own, named by its entry point.
func TestTheSeedsFollowTheRules(t *testing.T) {
	s := seed(photos())
	if got := s.tables["asset"].Members; strings.Join(got, ",") != "asset,asset_audit" {
		t.Errorf("asset's seed holds %v: a table and its audit table are one seed", got)
	}
	keyOf := map[string]string{}
	for _, id := range s.seedIDs {
		keyOf[id] = s.seeds[id].Key
	}
	seedOf := func(entry string) string { return s.seeds[s.seedOf[entry]].Key }
	if seedOf("job:server FaceDetect") != seedOf("route:server POST /api/assets") || seedOf("route:server POST /api/assets") != "POST /api/assets, and 2 jobs" {
		t.Errorf("an upload and the jobs only it sets off are one chain: %v", keyOf)
	}
	if seedOf("page:web /albums") != seedOf("route:server GET /api/albums") {
		t.Errorf("a page joins the routes it calls: %v", keyOf)
	}
	if seedOf("route:server GET /api/users") == seedOf("route:server GET /api/admin/users") || seedOf("command:server grant-admin") != "grant-admin" {
		t.Errorf("what joins nothing is a seed of its own, by its entry point: %v", keyOf)
	}
	if id := s.chainSeed["chain:route:server POST /api/assets"]; id != s.seedOf["route:server POST /api/assets"] {
		t.Errorf("a chain's ID finds its seed: %q", id)
	}
	// The part every other uses is plumbing, and so are the parts nothing uses: where a process starts.
	if pl := s.areas["plumbing"].Members; s.areaOf != "svc:server" || !contains(pl, "cmp:server/utils") || contains(pl, "cmp:server/asset") {
		t.Errorf("areas of %q; plumbing %v", s.areaOf, pl)
	}
	if got := s.chain["AssetThumbnail"]; len(got) != 1 || got[0] != "FaceDetect" {
		t.Errorf("the job chain: %v", s.chain)
	}
}

func TestTheRulesReadKeysAsAReaderWould(t *testing.T) {
	for in, want := range map[string]string{"/api/assets/{id}": "assets", "/api/admin/users/:id": "admin/users", "/": "/", "/api": "/", "/admin": "admin"} {
		if got := pathSegment(in); got != want {
			t.Errorf("pathSegment(%q) = %q, want %q", in, got, want)
		}
	}
}

// answers is a Completer per stage, answering what the test wrote and recording every request.
type answers struct {
	group, write string
	sent         []string
}

func (a *answers) completer(stage string) Completer {
	return func(_ context.Context, system string, turns []Turn) (Reply, error) {
		a.sent = append(a.sent, system+"\n=====\n"+turns[0].Text)
		if stage == "group" {
			return Reply{Text: a.group, Stop: "end_turn", InputTokens: 3000, OutputTokens: 800}, nil
		}
		return Reply{Text: a.write, Stop: "end_turn", InputTokens: 5000, OutputTokens: 1200}, nil
	}
}

// canned answers both stages for photos: a grouping with an id normalised, one unknown, a table and
// an area left out, a chain called supporting by its chain's ID and one called supporting that is in a
// process too; and a write-up with a bare job name, a citation that resolves nowhere, a review point that
// cites only that, and a scenario whose steps go backwards.
func canned(t *testing.T) *answers {
	s := seed(photos())
	var areas []string
	for _, id := range s.areaIDs[1:] { // the first area seed is left out
		areas = append(areas, `"cmp:server/`+id+`"`)
	}
	users := s.seedOf["route:server GET /api/users"]
	var chains []string
	for _, id := range s.seedIDs {
		if id != users {
			chains = append(chains, `"`+id+`"`)
		}
	}
	group := `{"concepts":[{"name":"Photos","meaning":"The pictures kept.","seeds":["table:asset (with asset_audit)"]}],
		"areas":[{"name":"Everything","responsibility":"All of it.","seeds":[` + strings.Join(areas, ",") + `]}],
		"processes":[{"name":"Library","line":"Keeping and finding photos.","starts":"Someone uploads a photo, on the web","ends":"The photo in their library, its faces found","chains":[` + strings.Join(chains, ",") + `,"c99"]}],
		"supporting":[{"chain":"chain:route:server GET /api/users","what":"Who is signed in","who":"The web app, on every page"},
			{"chain":` + chains[0] + `,"what":"Not this one","who":"nobody"}]}`
	write := `{"thesis":{"text":"A NestJS server keeps photos in PostgreSQL and hands thumbnails to jobs.","cites":["svc:server","AssetThumbnail","svc:nowhere"]},
		"scenarios":[
			{"title":"Maya uploads a photo","moment":"Saturday evening, on the web","flow":"route:server POST /api/assets, then background jobs","steps":[{"text":"The upload arrives.","from":1},{"text":"It is written.","from":1},{"text":"Thumbnails, then faces, in the background.","from":4}]},
			{"title":"Backwards","flow":"route:server POST /api/assets","steps":[{"text":"b","from":2},{"text":"a","from":1}]}],
		"review":[{"text":"Upload queues the thumbnail job.","kind":"observation","cites":["route:server POST /api/assets","job:server AssetThumbnail"]},
			{"text":"Unfounded.","kind":"question","cites":["nothing:here"]},
			{"text":"Shortened.","kind":"observation","cites":["route:POST /api/assets","job:FaceDetect","server/asset","web>server","area:library"]},
			{"text":"On the groups.","kind":"observation","cites":["system:1","Library","area:Everything","concept:Photos","component:svc:server"]}],
		"notes":[{"diagram":"container","text":"The web app reaches the database only through the server.","cites":["app:web>svc:server"]},
			{"diagram":"container","text":"Twice.","cites":["svc:server"]},
			{"diagram":"[context]","text":"Nothing to cite.","cites":["area:x"]},
			{"diagram":"the big picture","text":"No such diagram.","cites":["svc:server"]},
			{"diagram":"System Context","text":"By its title.","cites":["svc:server"]}]}`
	if !json.Valid([]byte(group)) || !json.Valid([]byte(write)) {
		t.Fatal("the canned answers are not JSON")
	}
	return &answers{group: group, write: write}
}

func TestInterpretChecksEveryClaimAndPlacesEverySeed(t *testing.T) {
	a := canned(t)
	got, err := Interpret(context.Background(), a.completer("group"), GroupModel, a.completer("write"), Sonnet, photos())
	if err != nil {
		t.Fatal(err)
	}
	if cites := strings.Join(got.Thesis.Cites, ","); cites != "svc:server,job:server AssetThumbnail" {
		t.Errorf("thesis cites %s: the bare job name made its id, the unknown dropped", cites)
	}
	if len(got.Review) != 3 {
		t.Fatalf("%d review points: the one citing nothing that resolves is dropped", len(got.Review))
	}
	if cites := strings.Join(got.Review[2].Cites, ","); cites != "feature:1,area:1,concept:1,svc:server" {
		t.Errorf("groups cited by ID and by name, a diagram by its name: %s", cites)
	}
	if cites := strings.Join(got.Review[1].Cites, ","); cites != "route:server POST /api/assets,job:server FaceDetect,cmp:server/asset,app:web>svc:server" {
		t.Errorf("shortened IDs made whole, an area's name dropped: %s", cites)
	}
	if len(got.Scenarios) != 1 {
		t.Fatalf("%d scenarios: the one going backwards is dropped", len(got.Scenarios))
	}
	steps := got.Scenarios[0].Steps
	if steps[0].From != 1 || steps[0].To != 3 || steps[0].Background || !steps[1].Background || steps[1].To != 4 {
		t.Errorf("scenario steps %+v: three steps of its own, then one in the background", steps)
	}
	if steps[0].Text != "The upload arrives. It is written." {
		t.Errorf("two sentences starting at one step are merged: %q", steps[0].Text)
	}
	if !contains(steps[1].Crosses, "job:server FaceDetect") {
		t.Errorf("the background step crosses %v", steps[1].Crosses)
	}
	var other, album *Group
	for i := range got.Areas {
		if got.Areas[i].Name == "Other" {
			other = &got.Areas[i]
		}
	}
	for i := range got.Concepts {
		if got.Concepts[i].Members[0] == "table:album" {
			album = &got.Concepts[i]
		}
	}
	if other == nil || other.Mark != Proven || album == nil || album.Mark != Proven {
		t.Errorf("what the model left out is placed by the rule, and proven: areas %+v, concepts %+v", got.Areas, got.Concepts)
	}
	if f := got.Features[0]; f.Mark != WrittenByAI || !contains(f.Parts, "cmp:server/asset") || f.Starts != "Someone uploads a photo, on the web" ||
		f.Ends == "" || len(f.Chains) == 0 || contains(f.Members, "route:server GET /api/users") {
		t.Errorf("feature %+v: a process, what starts it and what it ends in, its chains; what is supporting is in none", f)
	}
	if len(got.Supporting) != 1 || got.Supporting[0].Chain != "chain:route:server GET /api/users" || got.Supporting[0].Who == "" || got.Supporting[0].Mark != WrittenByAI {
		t.Errorf("supporting %+v: the one named by its chain, not the one in a process", got.Supporting)
	}
	if sc := got.Scenarios[0]; sc.Moment != "Saturday evening, on the web" || sc.Feature != "feature:1" {
		t.Errorf("scenario %+v: its moment, and the feature it is an example of", sc)
	}
	everywhere := false
	for _, ar := range got.Areas {
		everywhere = everywhere || ar.Everywhere
	}
	if !everywhere {
		t.Error("no area is used everywhere: the plumbing's area is")
	}
	for _, want := range []string{"processes: unknown id dropped", "supporting: in a process too, the process kept", "concepts: id normalised", "areas: left out, placed by the rule",
		"thesis: a job's bare name made its ID", "thesis: unresolved citation dropped", "review: a shortened ID made whole", "review: a group's name made its ID", "review: point dropped, nothing it cites resolves",
		"scenarios: dropped, its step numbers do not rise from 1 within the flow", "scenarios: steps starting at the same flow step merged",
		"notes: a second for one diagram dropped", "notes: a diagram's title made its name", "scenarios: words after the flow's ID set aside", "notes: dropped, nothing it cites resolves", "notes: dropped, no such diagram"} {
		if got.Fixes[want] == 0 {
			t.Errorf("fixes %v lack %q", got.Fixes, want)
		}
	}
	if len(got.Notes) != 2 || got.Notes[0].Diagram != "container" || got.Notes[1].Diagram != "context" || got.Notes[0].Mark != WrittenByAI {
		t.Errorf("notes %+v: one per diagram the app draws, each citing what resolves", got.Notes)
	}
	if len(got.Calls) != 2 || got.Calls[0].Model != GroupModel || got.Calls[1].Model != Sonnet || !got.CostKnown {
		t.Errorf("calls %+v", got.Calls)
	}
	if want := (3000*0.10 + 800*0.50 + 5000*2.0 + 1200*10.0) / 1e6; got.Cost < want-1e-12 || got.Cost > want+1e-12 {
		t.Errorf("cost %f, want %f", got.Cost, want)
	}
}

// The same answers make the same interpretation, byte for byte; and what was planned is what was sent.
func TestInterpretIsDeterministicAndSendsWhatItPlanned(t *testing.T) {
	run := func() ([]byte, []string) {
		a := canned(t)
		got, err := Interpret(context.Background(), a.completer("group"), GroupModel, a.completer("write"), Sonnet, photos())
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(got)
		return b, a.sent
	}
	first, sent := run()
	for range 5 {
		if again, _ := run(); string(again) != string(first) {
			t.Fatal("two runs on the same answers differ")
		}
	}
	group, _, _, _ := InterpretPlans(photos())
	if sent[0] != group.System+"\n=====\n"+group.Prompt {
		t.Error("stage 1 sent something other than its plan")
	}
	for _, src := range []string{"server/src/asset/asset.controller.ts:3", "return "} {
		if strings.Contains(strings.Join(sent, "\n"), src) {
			t.Errorf("a request carries %q: no line numbers, no code", src)
		}
	}
}

func TestAFailedRequestIsStillAccountedFor(t *testing.T) {
	a := canned(t)
	refuse := func(context.Context, string, []Turn) (Reply, error) {
		return Reply{Refused: true, InputTokens: 5000, OutputTokens: 10}, nil
	}
	got, err := Interpret(context.Background(), a.completer("group"), GroupModel, refuse, WriteModel, photos())
	if err == nil || !strings.Contains(err.Error(), "declined") {
		t.Errorf("a refusal: %v", err)
	}
	if got == nil || len(got.Calls) != 2 || got.Cost == 0 {
		t.Errorf("a failed run still says what it spent: %+v", got)
	}
	cut := func(context.Context, string, []Turn) (Reply, error) {
		return Reply{Text: `{"concepts":[`, Stop: "max_tokens", InputTokens: 3000, OutputTokens: 16000}, nil
	}
	if _, err := Interpret(context.Background(), cut, GroupModel, a.completer("write"), WriteModel, photos()); err == nil || !strings.Contains(err.Error(), "cut off") {
		t.Errorf("an answer cut off: %v", err)
	}
}

func TestHaikuCostsMoreForALongPrompt(t *testing.T) {
	short, _ := Cost(GroupModel, 100_000, 1000)
	long, _ := Cost(GroupModel, 100_001, 1000)
	if short != (100_000*0.10+1000*0.50)/1e6 || long != (100_001*0.50+1000*2.50)/1e6 {
		t.Errorf("haiku: %f up to 100K tokens, %f beyond", short, long)
	}
}

// The answers' fields go to the model in the order written — the thesis first, a sentence before what
// it cites — which a Go map would sort away.
func TestTheSchemasKeepTheirOrder(t *testing.T) {
	b, err := json.Marshal(WriteSchema)
	if err != nil || !json.Valid(b) {
		t.Fatal(err)
	}
	w := string(b)
	if strings.Index(w, `"thesis"`) > strings.Index(w, `"scenarios"`) || strings.Index(w, `"scenarios"`) > strings.Index(w, `"notes"`) ||
		strings.Index(w, `"text":{"type":"string"},"kind"`) < 0 {
		t.Errorf("the writing schema's order: %s", w)
	}
	g, _ := json.Marshal(GroupSchema)
	if gs := string(g); strings.Index(gs, `"concepts"`) > strings.Index(gs, `"areas"`) || strings.Index(gs, `"name":{"type":"string"},"meaning"`) < 0 {
		t.Errorf("the grouping schema's order: %s", gs)
	}
}

// An empty thesis is asked for once more; twice empty, the run has nothing to show.
func TestAnEmptyThesisIsAskedForAgain(t *testing.T) {
	a := canned(t)
	empty := strings.Replace(a.write, `"text":"A NestJS server keeps photos in PostgreSQL and hands thumbnails to jobs."`, `"text":""`, 1)
	writes := 0
	write := func(_ context.Context, _ string, _ []Turn) (Reply, error) {
		writes++
		if writes == 1 {
			return Reply{Text: empty, Stop: "end_turn", InputTokens: 5000, OutputTokens: 900}, nil
		}
		return Reply{Text: a.write, Stop: "end_turn", InputTokens: 5000, OutputTokens: 1200}, nil
	}
	got, err := Interpret(context.Background(), a.completer("group"), GroupModel, write, WriteModel, photos())
	if err != nil || got.Thesis.Text == "" || len(got.Calls) != 3 || got.Fixes["write: sent again, the thesis was empty"] != 1 {
		t.Errorf("after an empty thesis: %v, %d calls, fixes %v", err, len(got.Calls), got.Fixes)
	}
	never := func(_ context.Context, _ string, _ []Turn) (Reply, error) {
		return Reply{Text: empty, Stop: "end_turn", InputTokens: 5000, OutputTokens: 900}, nil
	}
	if _, err := Interpret(context.Background(), a.completer("group"), GroupModel, never, WriteModel, photos()); err != ErrNotUsable {
		t.Errorf("twice empty: %v", err)
	}
}

// A job's story happens in the background, every step of it: no one waits for a job, whatever the
// answer's steps were numbered as. A route's own steps stay while you wait.
func TestAJobsScenarioIsInTheBackground(t *testing.T) {
	var a stage2Answer
	if err := json.Unmarshal([]byte(`{"thesis": {"text": "x", "cites": ["svc:worker"]}, "scenarios": [
		{"title": "A build", "flow": "job:worker build", "steps": [{"text": "It reads the run.", "from": 1}, {"text": "It stores the site.", "from": 2}]},
		{"title": "An upload", "flow": "route:api POST /runs", "steps": [{"text": "It takes the run.", "from": 1}]}]}`), &a); err != nil {
		t.Fatal(err)
	}
	given := map[string][]givenStep{
		"job:worker build":     {{elements: []string{"cmp:worker/build"}}, {elements: []string{"cmp:worker/sites"}}},
		"route:api POST /runs": {{elements: []string{"cmp:api/runs"}}},
	}
	ids := map[string]bool{"svc:worker": true, "job:worker build": true, "route:api POST /runs": true}
	_, scenarios, _, _, _ := fixWriting(a, ids, given, nil, nil, nil)
	if len(scenarios) != 2 {
		t.Fatalf("scenarios %+v", scenarios)
	}
	for _, st := range scenarios[0].Steps {
		if !st.Background {
			t.Errorf("a job's step while you wait: %+v", st)
		}
	}
	if scenarios[1].Steps[0].Background {
		t.Errorf("a route's own step in the background: %+v", scenarios[1].Steps[0])
	}
}

// A scenario that names the feature it is an example of where its flow belongs is that feature's flow,
// the feature's name after it or not; a feature no flow was given for drops it, as before.
func TestAScenarioNamingItsFeatureIsThatFeaturesFlow(t *testing.T) {
	var a stage2Answer
	if err := json.Unmarshal([]byte(`{"thesis": {"text": "x", "cites": ["svc:api"]}, "scenarios": [
		{"title": "Maya uploads a run", "flow": "feature:1", "steps": [{"text": "She sends the run.", "from": 1}]},
		{"title": "Tom builds a site", "flow": "[feature:2] Build the site", "steps": [{"text": "It builds.", "from": 1}]},
		{"title": "Ana signs in", "flow": "feature:3", "steps": [{"text": "She signs in.", "from": 1}]}]}`), &a); err != nil {
		t.Fatal(err)
	}
	given := map[string][]givenStep{
		"route:api POST /runs": {{elements: []string{"cmp:api/runs"}}},
		"job:worker build":     {{elements: []string{"cmp:worker/build"}}},
	}
	example := map[string]string{"feature:1": "route:api POST /runs", "feature:2": "job:worker build"}
	ids := map[string]bool{"svc:api": true}
	_, scenarios, _, _, fixes := fixWriting(a, ids, given, example, nil, nil)
	if len(scenarios) != 2 || scenarios[0].Flow != "route:api POST /runs" || scenarios[1].Flow != "job:worker build" {
		t.Fatalf("scenarios %+v", scenarios)
	}
	if fixes["scenarios: the feature's ID made its flow's"] != 2 || fixes["scenarios: dropped, its flow was not given"] != 1 {
		t.Errorf("fixes %v", fixes)
	}
}

// A chain the model left out joins the process it shares the most with — a table both touch that few
// others do — and stays a feature of its own when it shares nothing, shares only what nearly everything
// touches, or shares as much with two.
func TestALeftOutChainJoinsTheProcessItSharesMostWith(t *testing.T) {
	m := core.Model{Name: "shop"}
	flow := func(entry string, steps ...[2]string) {
		f := core.Flow{Entry: entry, Participants: []core.Participant{{ID: "H", Name: "Handler", Kind: "class"}}}
		for i, st := range steps {
			id := fmt.Sprintf("p%d", i)
			p := core.Participant{ID: id, Name: st[1], Kind: "table", Element: "table:" + st[1]}
			call := st[0]
			if call == "queues" {
				p = core.Participant{ID: id, Name: st[1], Kind: "job", Element: "job:shop " + st[1]}
			}
			f.Participants = append(f.Participants, p)
			f.Steps = append(f.Steps, core.Step{From: "H", To: id, Call: call})
		}
		m.Flows = append(m.Flows, f)
	}
	route := func(method, path string) string {
		id := "route:shop " + method + " " + path
		m.Entries = append(m.Entries, core.Entry{ID: id, Kind: "http", Method: method, Path: path, Container: "svc:shop"})
		return id
	}
	users := [2]string{"reads", "users"}
	orders, refunds := route("POST", "/orders"), route("POST", "/refunds")
	reports, coupons, me := route("POST", "/reports"), route("POST", "/coupons"), route("GET", "/me")
	m.Entries = append(m.Entries, core.Entry{ID: "job:shop receipt", Kind: "job", Path: "receipt", Container: "svc:shop"})
	flow(orders, users, [2]string{"writes", "orders"}, [2]string{"queues", "receipt"})
	flow(refunds, users, [2]string{"writes", "refunds"}, [2]string{"queues", "receipt"})
	flow(reports, users, [2]string{"writes", "reports"}, [2]string{"reads", "orders"})
	flow(coupons, users, [2]string{"writes", "coupons"})
	flow(me, users)
	m.Chains = model.Chains(m)
	s := seed(m)
	seedOf := func(entry string) string { return s.seedOf[entry] }
	var a stage1Answer
	json.Unmarshal([]byte(`{"processes":[
		{"name":"Ordering","line":"Placing an order.","starts":"A customer","ends":"An order","chains":["`+seedOf(orders)+`"]},
		{"name":"Refunds","line":"Giving money back.","starts":"A clerk","ends":"A refund","chains":["`+seedOf(refunds)+`"]}]}`), &a)
	g, fixes := s.fixGroups(a)
	in := map[string]string{}
	for _, p := range g.Processes {
		for _, sd := range p.Seeds {
			in[sd] = p.Name
		}
	}
	if in[seedOf(reports)] != "Ordering" {
		t.Errorf("the report, which reads the orders that only ordering writes, is in %q", in[seedOf(reports)])
	}
	for _, x := range []string{coupons, me, "job:shop receipt"} {
		if p := in[seedOf(x)]; p == "Ordering" || p == "Refunds" {
			t.Errorf("%s joined %q: it shares nothing, only users, or as much with both", x, p)
		}
	}
	if fixes["processes: left out, joined to the process it shares most with"] != 1 || fixes["processes: left out, placed by the rule"] != 3 {
		t.Errorf("fixes %v", fixes)
	}
}
