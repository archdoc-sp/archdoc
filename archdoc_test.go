package archdoc_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/cruzambrociogl/archdoc"
	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// shop is a writable copy of the drift fixture, in a directory named shop: the model is named
// after its directory, so two readings compare only if they share it.
func shop(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "shop")
	from := filepath.Join("testdata", "drift", "base")
	err := filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dir, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// rename turns the shop's cache into a store — a rename, as a commit would.
func rename(t *testing.T, dir string) {
	t.Helper()
	p := filepath.Join(dir, "docker-compose.yml")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, r := range [][2]string{{"  cache:\n    image: redis:7", "  store:\n    image: redis:7"}, {"      - cache\n", "      - store\n"}, {"CACHE_HOST: cache", "CACHE_HOST: store"}} {
		if !strings.Contains(s, r[0]) {
			t.Fatalf("fixture changed: %q is gone", r[0])
		}
		s = strings.Replace(s, r[0], r[1], 1)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The platform's worker documents a throwaway clone and keeps history itself: without History,
// Generate writes the documentation, says nothing unless given a log, and leaves no history behind.
func TestGenerateWithoutHistoryRecordsNothing(t *testing.T) {
	dir := shop(t)
	g, err := archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(g.Root) || len(g.Model.Nodes) == 0 || g.Index == "" {
		t.Errorf("root %q, %d nodes, index %d bytes", g.Root, len(g.Model.Nodes), len(g.Index))
	}
	if !slices.Contains(g.Files, archdoc.ModelFile) {
		t.Errorf("files written do not include %s: %v", archdoc.ModelFile, g.Files)
	}
	if g.Version != 0 || g.Changed {
		t.Errorf("a version was reported without history: %d, %v", g.Version, g.Changed)
	}
	if _, err := os.Stat(filepath.Join(dir, ".archdoc", "history.db")); !os.IsNotExist(err) {
		t.Errorf("history.db exists without History: %v", err)
	}
	written, err := os.ReadFile(filepath.Join(dir, archdoc.ModelFile))
	if err != nil {
		t.Fatal(err)
	}
	if returned, err := g.Model.JSON(); err != nil || !bytes.Equal(written, returned) {
		t.Errorf("the model written is not the one returned (%v)", err)
	}
}

// With History, a version is recorded once: a second run over the same architecture records
// nothing (decisions, 2026-09-10).
func TestGenerateWithHistoryRecordsAVersionOnce(t *testing.T) {
	dir := shop(t)
	var log bytes.Buffer
	o := archdoc.GenerateOptions{Log: &log, History: true}
	first, err := archdoc.Generate(context.Background(), dir, o)
	if err != nil {
		t.Fatal(err)
	}
	second, err := archdoc.Generate(context.Background(), dir, o)
	if err != nil {
		t.Fatal(err)
	}
	if first.Version != 1 || !first.Changed || second.Version != 1 || second.Changed {
		t.Errorf("first %d %v, second %d %v", first.Version, first.Changed, second.Version, second.Changed)
	}
	if !strings.Contains(log.String(), "recorded version 1") || !strings.Contains(log.String(), "architecture unchanged since version 1") {
		t.Errorf("the log does not say so:\n%s", log.String())
	}
}

// A paid run goes ahead only if its Consent agrees, and is shown what it would send first. With no
// Consent, or one that stops, nothing is sent and nothing is written.
func TestPaidRunsNeedConsent(t *testing.T) {
	dir := shop(t)
	_, err := archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{Label: &archdoc.LabelOptions{Model: archdoc.LabelModel}})
	if err == nil {
		t.Fatal("a label run with no Consent went ahead")
	}

	var asked archdoc.Request
	stop := func(r archdoc.Request) error { asked = r; return archdoc.ErrStopped }
	_, err = archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{Label: &archdoc.LabelOptions{Model: archdoc.LabelModel, Consent: stop}})
	if !errors.Is(err, archdoc.ErrStopped) {
		t.Fatalf("a stop came back as %v", err)
	}
	if asked.What != "label" || len(asked.Plans) != 1 || asked.Bytes == 0 || asked.Sends == "" {
		t.Errorf("the consent was asked %+v", asked)
	}
	if _, err := os.Stat(filepath.Join(dir, archdoc.DocsDir)); !os.IsNotExist(err) {
		t.Error("a refused run wrote the documentation")
	}
}

// A dry run shows every paid run's requests — label's and explain's, from one reading — and stops:
// nothing sent, nothing written, and the repository not held, so it can be asked while another run
// updates it.
func TestADryRunAsksEveryConsentAndWritesNothing(t *testing.T) {
	dir := shop(t)
	var asked []archdoc.Request
	agree := func(r archdoc.Request) error { asked = append(asked, r); return nil }
	_, err := archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{DryRun: true, History: true,
		Label:   &archdoc.LabelOptions{Model: archdoc.LabelModel, Consent: agree},
		Explain: &archdoc.ExplainOptions{Consent: agree}})
	if !errors.Is(err, archdoc.ErrStopped) {
		t.Fatalf("a dry run came back as %v", err)
	}
	if len(asked) != 2 || asked[0].What != "label" || asked[1].What != "explain" || len(asked[1].Plans) == 0 {
		t.Fatalf("asked %d time(s): %+v", len(asked), asked)
	}
	for _, p := range []string{archdoc.DocsDir, ".archdoc"} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Errorf("a dry run wrote %s", p)
		}
	}

	// Documented, and held by another run: a dry run still answers, and leaves the hold alone.
	if _, err := archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{History: true}); err != nil {
		t.Fatal(err)
	}
	busy := filepath.Join(dir, ".archdoc", "updating.json")
	if err := os.WriteFile(busy, []byte(`{"pid":`+strconv.Itoa(os.Getpid())+`,"by":"archdoc generate"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	asked = nil
	if _, err := archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{DryRun: true, Label: &archdoc.LabelOptions{Model: archdoc.LabelModel, Consent: agree}}); !errors.Is(err, archdoc.ErrStopped) || len(asked) != 1 {
		t.Errorf("held elsewhere: %v, asked %d", err, len(asked))
	}
	if _, err := os.Stat(busy); err != nil {
		t.Error("a dry run released another run's hold")
	}
}

// The plan's step 1: comparing two models given directly — as the platform holds them, with no
// clone — equals comparing the commits they came from.
func TestComparingStoredModelsEqualsDiffingTheirCommits(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	ctx := context.Background()

	repo := shop(t)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "-m", "first")
	rename(t, repo)
	git("commit", "-q", "-am", "second")
	viaGit, err := archdoc.Diff(ctx, repo, "HEAD~1", "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	// The same two states documented separately, as the worker would at each commit, and only
	// their models kept.
	stored := func(edit func(*testing.T, string)) archdoc.Model {
		dir := shop(t)
		if edit != nil {
			edit(t, dir)
		}
		g, err := archdoc.Generate(ctx, dir, archdoc.GenerateOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return g.Model
	}
	direct := archdoc.Compare(stored(nil), stored(rename))

	if len(viaGit.Drift) == 0 {
		t.Fatal("the rename was not seen between the commits")
	}
	if !reflect.DeepEqual(direct.Drift, viaGit.Drift) {
		t.Errorf("models compared directly:\n  %+v\ncommits compared:\n  %+v", direct.Drift, viaGit.Drift)
	}
	if !reflect.DeepEqual(direct.Summary(), viaGit.Summary()) {
		t.Errorf("summaries differ:\n  %+v\n  %+v", direct.Summary(), viaGit.Summary())
	}
}

// A caller keeping models elsewhere versions them as history does: a line moved above every
// citation is the same version; a renamed service is a new one.
func TestFingerprintIsTheVersion(t *testing.T) {
	dir := shop(t)
	fingerprint := func() (string, []byte) {
		t.Helper()
		m, err := archdoc.ReadModel(dir)
		if err != nil {
			t.Fatal(err)
		}
		fp, err := archdoc.Fingerprint(m)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := m.JSON()
		if err != nil {
			t.Fatal(err)
		}
		return fp, encoded
	}
	before, bytesBefore := fingerprint()

	p := filepath.Join(dir, "docker-compose.yml")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, append([]byte("# moved down a line\n"), b...), 0o644); err != nil {
		t.Fatal(err)
	}
	moved, bytesMoved := fingerprint()
	if bytes.Equal(bytesMoved, bytesBefore) {
		t.Fatal("the moved line changed nothing in the model; the test proves nothing")
	}
	if moved != before {
		t.Errorf("a moved line changed the fingerprint: %s, was %s", moved, before)
	}

	rename(t, dir)
	if renamed, _ := fingerprint(); renamed == before {
		t.Error("a renamed service kept the fingerprint")
	}
}

// A run says what it is doing as it goes: each application as its code is read, then the services,
// then the diagrams and the documents — each step with what has been found so far.
func TestGenerateSaysWhatItIsDoing(t *testing.T) {
	var steps []archdoc.Progress
	if _, err := archdoc.Generate(context.Background(), shop(t), archdoc.GenerateOptions{Progress: func(p archdoc.Progress) { steps = append(steps, p) }}); err != nil {
		t.Fatal(err)
	}
	var doing []string
	for _, p := range steps {
		doing = append(doing, p.Doing)
	}
	got := strings.Join(doing, " · ")
	if !strings.HasPrefix(got, "reading ") || !strings.Contains(got, "following the calls between them") || !strings.HasSuffix(got, "drawing the diagrams · writing the documents") {
		t.Errorf("steps: %s", got)
	}
	if last := steps[len(steps)-1]; len(last.Found) == 0 || !strings.Contains(last.Found[0], "apps and services") {
		t.Errorf("what the last step had found: %v", last.Found)
	}
}

// Online with OpenAI, the whole explanation runs as with Claude: every request goes to OpenAI on its
// key, as its default model; the enhancement says online and OpenAI, and what it cost, known from
// OpenAI's price; and the run log says who answered, and has the requests without the key.
func TestExplainOnlineWithOpenAI(t *testing.T) {
	var mu sync.Mutex
	paths, auths := map[string]int{}, map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths[r.URL.Path]++
		auths[r.Header.Get("Authorization")]++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant",
				"content": `{"sentences":[{"text":"It answers the shop's requests.","cites":["F1"]}]}`}, "finish_reason": "stop"}},
			"usage": map[string]any{"prompt_tokens": 300, "completion_tokens": 20, "total_tokens": 320}})
	}))
	defer srv.Close()
	for i := range semantic.Providers {
		if semantic.Providers[i].ID == semantic.OpenAI {
			was := semantic.Providers[i].URL
			semantic.Providers[i].URL = srv.URL + "/v1"
			t.Cleanup(func() { semantic.Providers[i].URL = was })
		}
	}
	t.Setenv(semantic.LocalURLVar, "")
	t.Setenv(semantic.ProviderVar, "openai")
	t.Setenv("OPENAI_API_KEY", "sk-test-openai")

	root := shop(t)
	var asked archdoc.Request
	yes := func(r archdoc.Request) error { asked = r; return nil }
	if _, err := archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{Explain: &archdoc.ExplainOptions{Consent: yes}}); err != nil {
		t.Fatal(err)
	}
	if asked.Model != "gpt-5.4-mini" || !asked.EstimateKnown {
		t.Errorf("asked to send to %q, estimate known %v", asked.Model, asked.EstimateKnown)
	}
	mu.Lock()
	if len(paths) != 1 || paths["/v1/chat/completions"] == 0 || len(auths) != 1 || auths["Bearer sk-test-openai"] == 0 {
		t.Errorf("requests %v, authorization %v", paths, auths)
	}
	mu.Unlock()

	list, err := archdoc.ReadEnhancements(root)
	if err != nil || len(list) != 1 {
		t.Fatalf("enhancements: %+v, %v", list, err)
	}
	if e := list[0]; e.Where != "online" || e.Provider != "openai" || !slices.Equal(e.Models, []string{"gpt-5.4-mini"}) || !e.CostKnown || e.Cost <= 0 {
		t.Errorf("enhancement: %+v", e)
	}
	h, err := archdoc.OpenHistory(root)
	if err != nil {
		t.Fatal(err)
	}
	runs, err := h.Runs(10)
	if err != nil || len(runs) == 0 || runs[0].Provider != "openai" || runs[0].Model != "gpt-5.4-mini" {
		t.Fatalf("the run log: %+v, %v", runs, err)
	}
}

// Enhance again: a part explained before is asked anew — with another model, say — where a plain
// run asks nothing it has a remembered answer for.
func TestExplainAgainAsksEveryPartAnew(t *testing.T) {
	var mu sync.Mutex
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		asked++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant",
				"content": `{"sentences":[{"text":"It answers the shop's requests.","cites":["F1"]}]}`}, "finish_reason": "stop"}},
			"usage": map[string]any{"prompt_tokens": 300, "completion_tokens": 20}})
	}))
	defer srv.Close()
	t.Setenv(semantic.LocalURLVar, srv.URL+"/v1")
	t.Setenv(semantic.LocalModelVar, "fake-local")

	root := shop(t)
	yes := func(archdoc.Request) error { return nil }
	run := func(again bool) int {
		t.Helper()
		mu.Lock()
		asked = 0
		mu.Unlock()
		if _, err := archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{
			Explain: &archdoc.ExplainOptions{Consent: yes, Again: again}}); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		defer mu.Unlock()
		return asked
	}
	first := run(false)
	if first == 0 {
		t.Fatal("nothing was asked the first time")
	}
	if n := run(false); n != 0 {
		t.Errorf("a plain run asked %d part(s) it had answers for", n)
	}
	if n := run(true); n != first {
		t.Errorf("enhance again asked %d part(s), want every one of the %d", n, first)
	}

	// Each run that asked is one enhancement, newest first; the plain run between them is none. A
	// model on this machine costs nothing, and that is known.
	list, err := archdoc.ReadEnhancements(root)
	if err != nil || len(list) != 2 {
		t.Fatalf("enhancements: %+v, %v", list, err)
	}
	for _, e := range list {
		if e.Where != "local" || e.Provider != "" || !slices.Equal(e.Models, []string{"fake-local"}) || e.Cost != 0 || !e.CostKnown || e.Parts != first || e.At.IsZero() {
			t.Errorf("enhancement: %+v", e)
		}
	}
	if !list[0].At.After(list[1].At) && !list[0].At.Equal(list[1].At) {
		t.Errorf("not newest first: %v, then %v", list[0].At, list[1].At)
	}
}

// EnhanceModel: descriptions and what each part does on a model alone, as the platform's worker runs
// it. What it answered comes back as a memory: given again with the same model, it is applied with no
// request. A value from rules.yaml is never written over.
func TestEnhanceModelWritesOnAModelAlone(t *testing.T) {
	root := shop(t)
	if _, err := archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{}); err != nil {
		t.Fatal(err)
	}
	m, ok, err := archdoc.CommittedModel(root)
	if err != nil || !ok {
		t.Fatal("no model", err)
	}
	var app, ruled string
	for i, n := range m.Nodes {
		if n.Kind == core.Application && app == "" {
			app = n.ID
		} else if n.Kind != archdoc.Component && ruled == "" && n.ID != app {
			ruled = n.ID
			m.Nodes[i].Description, m.Nodes[i].DescProv = "Set by a person.", archdoc.Provenance{Origin: "rules", File: ".archdoc/rules.yaml", Line: 3}
		}
	}

	var mu sync.Mutex
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		var body struct{ Messages []struct{ Content string } }
		json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		asked++
		mu.Unlock()
		answer := `{"sentences":[{"text":"It answers the shop's requests.","cites":["F1"]}]}`
		if strings.HasPrefix(body.Messages[0].Content, "You label") {
			answer = `{"operations":[{"kind":"set_description","target":"` + app + `","to":"","value":"Serves the shop."},` +
				`{"kind":"set_description","target":"` + ruled + `","to":"","value":"A model's guess."}]}`
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": answer}, "finish_reason": "stop"}},
			"usage":   map[string]any{"prompt_tokens": 300, "completion_tokens": 20}})
	}))
	defer srv.Close()
	t.Setenv(semantic.LocalURLVar, srv.URL+"/v1")
	t.Setenv(semantic.LocalModelVar, "fake-local")
	yes := func(archdoc.Request) error { return nil }
	desc := func(m archdoc.Model, id string) (string, string) {
		for _, n := range m.Nodes {
			if n.ID == id {
				return n.Description, string(n.DescProv.Origin)
			}
		}
		return "", ""
	}

	out, mem, e, err := archdoc.EnhanceModel(context.Background(), m, archdoc.EnhanceOptions{
		Label: &archdoc.LabelOptions{Consent: yes}, Explain: &archdoc.ExplainOptions{Consent: yes}})
	if err != nil {
		t.Fatal(err)
	}
	if d, o := desc(out, app); d != "Serves the shop." || o != "model" {
		t.Errorf("the description: %q from %q", d, o)
	}
	if d, o := desc(out, ruled); d != "Set by a person." || o != "rules" {
		t.Errorf("a person's correction was written over: %q from %q", d, o)
	}
	if len(out.Explanations) == 0 || len(mem.Labels) == 0 || len(mem.Parts) == 0 {
		t.Fatalf("explanations %d, memory %d + %d bytes", len(out.Explanations), len(mem.Labels), len(mem.Parts))
	}
	if e.Where != "local" || e.Descriptions != 1 || e.Parts != len(out.Explanations) || e.Cost != 0 || !e.CostKnown || e.At.IsZero() {
		t.Errorf("the enhancement: %+v", e)
	}
	first := asked

	// The next version, the same architecture: everything remembered, nothing asked.
	mu.Lock()
	asked = 0
	mu.Unlock()
	again, _, e2, err := archdoc.EnhanceModel(context.Background(), m, archdoc.EnhanceOptions{
		Explain: &archdoc.ExplainOptions{Consent: yes}, Memory: mem})
	if err != nil || asked != 0 || first == 0 {
		t.Fatalf("asked %d (first %d), %v", asked, first, err)
	}
	if d, _ := desc(again, app); d != "Serves the shop." || len(again.Explanations) != len(out.Explanations) || e2.Parts != 0 {
		t.Errorf("remembered: %q, %d explanations, %+v", d, len(again.Explanations), e2)
	}

	if _, _, _, err := archdoc.EnhanceModel(context.Background(), m, archdoc.EnhanceOptions{}); !errors.Is(err, archdoc.ErrNothingToEnhance) {
		t.Errorf("asked for nothing: %v", err)
	}
}

// When its Consent answers ErrStopped — the platform's allowance said no — EnhanceModel sends nothing,
// and still applies what was remembered: the version reads as the last one written did, and is the
// same model.
func TestEnhanceModelStoppedStillRecalls(t *testing.T) {
	root := shop(t)
	if _, err := archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{}); err != nil {
		t.Fatal(err)
	}
	m, _, _ := archdoc.CommittedModel(root)
	t.Setenv(semantic.LocalModelVar, "fake-local")
	var app string
	for _, n := range m.Nodes {
		if n.Kind == core.Application {
			app = n.ID
			break
		}
	}
	// A memory from a run that wrote the app's description, made by EnhanceModel itself against a fake.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Messages []struct{ Content string } }
		json.NewDecoder(r.Body).Decode(&body)
		answer := `{"sentences":[{"text":"It answers the shop's requests.","cites":["F1"]}]}`
		if strings.HasPrefix(body.Messages[0].Content, "You label") {
			answer = `{"operations":[{"kind":"set_description","target":"` + app + `","to":"","value":"Serves the shop."}]}`
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]any{"content": answer}, "finish_reason": "stop"}},
			"usage": map[string]any{"prompt_tokens": 300, "completion_tokens": 20}})
	}))
	defer srv.Close()
	t.Setenv(semantic.LocalURLVar, srv.URL+"/v1")
	yes := func(archdoc.Request) error { return nil }
	written, mem, _, err := archdoc.EnhanceModel(context.Background(), m, archdoc.EnhanceOptions{
		Label: &archdoc.LabelOptions{Consent: yes}, Explain: &archdoc.ExplainOptions{Consent: yes}})
	if err != nil {
		t.Fatal(err)
	}
	srv.Close() // from here a request would fail

	no := func(archdoc.Request) error { return archdoc.ErrStopped }
	again, _, e, err := archdoc.EnhanceModel(context.Background(), m, archdoc.EnhanceOptions{
		Label: &archdoc.LabelOptions{Consent: no}, Explain: &archdoc.ExplainOptions{Consent: no}, Memory: mem})
	if err != nil || e.Cost != 0 || len(e.Models) != 0 {
		t.Fatalf("stopped: %+v, %v", e, err)
	}
	a, _ := archdoc.Fingerprint(again)
	b, _ := archdoc.Fingerprint(written)
	if a != b || len(again.Explanations) != len(written.Explanations) {
		t.Errorf("recalled model differs: fingerprint %s against %s, %d explanations against %d", a, b, len(again.Explanations), len(written.Explanations))
	}
}
