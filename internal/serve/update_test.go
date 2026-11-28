package serve

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
	"github.com/cruzambrociogl/archdoc/internal/store"
)

// updatingServer is a repository's server updated through up, and a way to call it as its page does.
func updatingServer(t *testing.T, up Updater) (*Server, func(method, path, body string) *httptest.ResponseRecorder) {
	t.Helper()
	s, err := New(repo(t), up)
	if err != nil {
		t.Fatal(err)
	}
	return s, func(method, path, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = "localhost:7474"
		req.Header.Set("Origin", "http://localhost:7474")
		req.Header.Set(TokenHeader, s.token)
		s.ServeHTTP(rec, req)
		return rec
	}
}

type updatingJSON struct {
	Running bool
	Can     bool
	Mine    bool
	By      string
	Doing   string
	Last    *finished
}

func updatingNow(t *testing.T, do func(method, path, body string) *httptest.ResponseRecorder) updatingJSON {
	t.Helper()
	var got updatingJSON
	if err := json.Unmarshal(do("GET", "/api/updating", "").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

// The app sees a run updating the repository from the terminal, with what it is doing. Where the
// server was given no update to run — a published site's — updating is off, and nothing runs.
func TestUpdatingIsSeenAndOffWithoutAnUpdater(t *testing.T) {
	s, do := updatingServer(t, nil)
	if got := updatingNow(t, do); got.Running || got.Can {
		t.Fatalf("before anything runs, with no updater: %+v", got)
	}
	l, err := store.Take(context.Background(), s.root, "archdoc generate", nil)
	if err != nil {
		t.Fatal(err)
	}
	l.Report(core.Progress{Doing: "drawing the diagrams"})
	if got := updatingNow(t, do); !got.Running || got.By != "archdoc generate" || got.Doing != "drawing the diagrams" || got.Mine {
		t.Errorf("while the terminal updates: %+v", got)
	}
	l.Release()
	for _, path := range []string{"/api/update", "/api/update/preview"} {
		if rec := do("POST", path, `{"label":true}`); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "archdoc generate") {
			t.Errorf("%s with no updater: %d %s", path, rec.Code, rec.Body)
		}
	}
}

// Update from the app: it starts at once, one at a time — not while the terminal updates either —
// and the page is told how it ended.
func TestUpdateFromTheApp(t *testing.T) {
	release := make(chan struct{})
	var asked Run
	s, do := updatingServer(t, func(ctx context.Context, root string, r Run) (Outcome, error) {
		asked = r
		<-release
		r.Log.Write([]byte("recorded version 3\n"))
		return Outcome{Version: 3, Changed: true}, nil
	})
	if got := updatingNow(t, do); !got.Can {
		t.Fatal("the page isn't told it can update")
	}
	if rec := do("GET", "/api/update", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("a GET started an update: %d", rec.Code)
	}
	if rec := do("POST", "/api/update", ""); rec.Code != http.StatusAccepted {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	if got := updatingNow(t, do); !got.Running || !got.Mine || got.By != "the app" {
		t.Errorf("while it runs: %+v", got)
	}
	if rec := do("POST", "/api/update", ""); rec.Code != http.StatusConflict {
		t.Errorf("a second update at once: %d %s", rec.Code, rec.Body)
	}
	close(release)
	var got updatingJSON
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if got = updatingNow(t, do); !got.Running {
			break
		}
	}
	if got.Running || got.Last == nil || got.Last.Version != 3 || !got.Last.Changed || got.Last.Error != "" || got.Last.AI || !strings.Contains(got.Last.Log, "recorded version 3") {
		t.Errorf("after it ended: %+v %+v", got, got.Last)
	}
	if asked.Label || asked.Explain || asked.DryRun || asked.Docs {
		t.Errorf("a plain update asked for %+v", asked)
	}

	l, err := store.Take(context.Background(), s.root, "archdoc generate", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	if rec := do("POST", "/api/update", ""); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "archdoc generate") {
		t.Errorf("while the terminal updates: %d %s", rec.Code, rec.Body)
	}
}

// The Documents screen's button writes the documents into the repository: an update that says so.
func TestUpdateWritesTheDocumentsWhenAsked(t *testing.T) {
	asked := make(chan Run, 1)
	_, do := updatingServer(t, func(ctx context.Context, root string, r Run) (Outcome, error) {
		asked <- r
		return Outcome{}, nil
	})
	if rec := do("POST", "/api/update", `{"docs":true}`); rec.Code != http.StatusAccepted {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	select {
	case r := <-asked:
		if !r.Docs || r.Label || r.Explain {
			t.Errorf("asked to write the documents, the run was %+v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no run started")
	}
}

// Update with AI: the preview is a dry run, every paid run's requests and cost; the run needs the
// key, and sends only within what was agreed to.
func TestUpdateWithAIIsShownThenAgreed(t *testing.T) {
	label := Ask{What: "label", Model: "m", Requests: 1, Bytes: 900, USD: 0.01, Known: true}
	explain := Ask{What: "explain", Model: "m", Requests: 4, Bytes: 4000, USD: 0.04, Known: true}
	var sent []string
	done := make(chan error, 1)
	_, do := updatingServer(t, func(ctx context.Context, root string, r Run) (Outcome, error) {
		for _, a := range []Ask{label, explain} {
			if (a.What == "label" && !r.Label) || (a.What == "explain" && !r.Explain) {
				continue
			}
			if err := r.Agree(a); err != nil {
				if !r.DryRun {
					done <- err
				}
				return Outcome{}, err
			}
			if !r.DryRun {
				sent = append(sent, a.What)
			}
		}
		if r.DryRun {
			return Outcome{}, ErrStopped
		}
		done <- nil
		return Outcome{Version: 2, Changed: true}, nil
	})

	t.Setenv(keyVar, "")
	t.Setenv(semantic.LocalURLVar, "")
	rec := do("POST", "/api/update/preview", `{"label":true,"explain":true}`)
	var preview struct {
		Asks []Ask
		Key  bool
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil || rec.Code != 200 {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body)
	}
	if len(preview.Asks) != 2 || preview.Asks[0] != label || preview.Asks[1] != explain || preview.Key {
		t.Errorf("preview: %+v", preview)
	}
	if len(sent) > 0 {
		t.Fatalf("the preview sent %v", sent)
	}
	if rec := do("POST", "/api/update/preview", `{}`); rec.Code != http.StatusBadRequest {
		t.Errorf("a preview of nothing: %d", rec.Code)
	}
	if rec := do("POST", "/api/update", `{"label":true}`); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), keyVar) {
		t.Errorf("with no key: %d %s", rec.Code, rec.Body)
	}

	// A local model needs no key: the preview says AI can run, and where the requests would go.
	t.Setenv(semantic.LocalURLVar, "http://localhost:11434/v1")
	t.Setenv(semantic.LocalModelVar, "qwen3:30b-a3b")
	var local struct {
		Key bool
		To  string
	}
	if rec := do("POST", "/api/update/preview", `{"label":true}`); json.Unmarshal(rec.Body.Bytes(), &local) != nil || !local.Key ||
		!strings.Contains(local.To, "qwen3:30b-a3b at http://localhost:11434/v1") {
		t.Errorf("with a local model: %+v", local)
	}
	t.Setenv(semantic.LocalURLVar, "")

	t.Setenv(keyVar, "sk-test")
	wait := func() error {
		t.Helper()
		select {
		case err := <-done:
			for updatingNow(t, do).Running {
				time.Sleep(5 * time.Millisecond)
			}
			return err
		case <-time.After(5 * time.Second):
			t.Fatal("the run never asked")
			return nil
		}
	}
	// Agreed to labels only: explanations aren't sent.
	if rec := do("POST", "/api/update", `{"label":true,"explain":true,"agreed":{"label":{"what":"label","requests":1,"usd":0.01}}}`); rec.Code != http.StatusAccepted {
		t.Fatalf("update with AI: %d %s", rec.Code, rec.Body)
	}
	if err := wait(); err == nil || !strings.Contains(err.Error(), "explain wasn’t agreed to") || len(sent) != 1 {
		t.Errorf("explain unagreed: %v, sent %v", err, sent)
	}
	if last := updatingNow(t, do).Last; last == nil || !last.AI || last.Error == "" {
		t.Errorf("the page isn't told it stopped: %+v", last)
	}
	// Agreed to less than it would now cost: stopped before sending.
	sent = nil
	if rec := do("POST", "/api/update", `{"label":true,"agreed":{"label":{"what":"label","requests":1,"usd":0.005}}}`); rec.Code != http.StatusAccepted {
		t.Fatalf("update with AI: %d %s", rec.Code, rec.Body)
	}
	if err := wait(); err == nil || !strings.Contains(err.Error(), "more than") || len(sent) != 0 {
		t.Errorf("over the agreed cost: %v, sent %v", err, sent)
	}
	// Agreed to what it costs: sent.
	if rec := do("POST", "/api/update", `{"label":true,"explain":true,"agreed":{"label":{"what":"label","requests":1,"usd":0.01},"explain":{"what":"explain","requests":4,"usd":0.04}}}`); rec.Code != http.StatusAccepted {
		t.Fatalf("update with AI: %d %s", rec.Code, rec.Body)
	}
	if err := wait(); err != nil || len(sent) != 2 {
		t.Errorf("agreed: %v, sent %v", err, sent)
	}
}

// What was agreed to is a ceiling: no more requests, and the cost no more than a little over.
func TestWithinAgreed(t *testing.T) {
	agreed := Ask{What: "explain", Requests: 10, USD: 0.10, Known: true}
	cases := []struct {
		name string
		a    Ask
		ok   bool
	}{
		{"as shown", Ask{What: "explain", Requests: 10, USD: 0.10, Known: true}, true},
		{"fewer, a little dearer", Ask{What: "explain", Requests: 9, USD: 0.12, Known: true}, true},
		{"more requests", Ask{What: "explain", Requests: 11, USD: 0.10, Known: true}, false},
		{"much dearer", Ask{What: "explain", Requests: 10, USD: 0.20, Known: true}, false},
		{"another run", Ask{What: "label", Requests: 1, USD: 0.01, Known: true}, false},
	}
	for _, c := range cases {
		if err := withinAgreed(c.a, agreed); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if err := withinAgreed(Ask{What: "label"}, Ask{}); err == nil || errors.Is(err, ErrStopped) {
		t.Errorf("nothing agreed: %v", err)
	}
}

// Where AI runs, as the app reads and changes it: what is chosen and found, a choice remembered behind
// the session token, and refused when the terminal's environment decides.
func TestTheAppChoosesWhereAIRuns(t *testing.T) {
	path, was := filepath.Join(t.TempDir(), "settings.json"), semantic.SettingsFile
	semantic.SettingsFile = func() (string, error) { return path, nil }
	t.Cleanup(func() { semantic.SettingsFile = was })
	t.Setenv(semantic.LocalURLVar, "")
	t.Setenv(keyVar, "")
	wasO, wasL := semantic.OllamaURL, semantic.LMStudioURL
	semantic.OllamaURL, semantic.LMStudioURL = "http://127.0.0.1:1", "http://127.0.0.1:1"
	t.Cleanup(func() { semantic.OllamaURL, semantic.LMStudioURL = wasO, wasL })

	s, do := updatingServer(t, func(context.Context, string, Run) (Outcome, error) { return Outcome{}, nil })
	var got struct {
		Can    bool
		Ready  bool
		Choice semantic.Choice
		Found  semantic.Found
	}
	rec := do("GET", "/api/ai", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || !got.Can || got.Ready || got.Choice.Where != semantic.Online ||
		got.Choice.By != semantic.ByDefault || got.Found.Servers == nil || len(got.Found.Providers) != 3 || got.Choice.Provider != semantic.Anthropic {
		t.Fatalf("where AI runs: %d %s", rec.Code, rec.Body)
	}

	// An action like any other: without the session token it is refused, and nothing is remembered.
	req := httptest.NewRequest("POST", "/api/ai/where", strings.NewReader(`{"where":"local","url":"http://localhost:11434/v1","model":"gpt-oss:20b"}`))
	plain := httptest.NewRecorder()
	s.ServeHTTP(plain, req)
	if plain.Code == http.StatusOK || semantic.Current().Where != semantic.Online {
		t.Fatalf("a choice without the token: %d, now %+v", plain.Code, semantic.Current())
	}

	rec = do("POST", "/api/ai/where", `{"where":"local","url":"http://localhost:11434/v1","model":"gpt-oss:20b"}`)
	var chosen struct{ Ready bool }
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &chosen) != nil || !chosen.Ready {
		t.Fatalf("choosing this machine: %d %s", rec.Code, rec.Body)
	}
	if c := semantic.Current(); c.Where != semantic.ThisMachine || c.Model != "gpt-oss:20b" || c.By != semantic.BySettings {
		t.Errorf("remembered: %+v", c)
	}
	if rec := do("POST", "/api/ai/where", `{"where":"elsewhere"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("a choice that isn't one: %d %s", rec.Code, rec.Body)
	}

	// Online with OpenAI, its stronger model: remembered, not ready without its key, and an update
	// asking AI is refused naming the key it needs.
	rec = do("POST", "/api/ai/where", `{"where":"online","provider":"openai","model":"gpt-6.1-terra"}`)
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &chosen) != nil || chosen.Ready {
		t.Fatalf("choosing OpenAI: %d %s", rec.Code, rec.Body)
	}
	if c := semantic.Current(); c.Where != semantic.Online || c.Provider != semantic.OpenAI || c.Model != "gpt-6.1-terra" {
		t.Errorf("remembered: %+v", c)
	}
	if rec := do("POST", "/api/update", `{"label":true}`); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "OPENAI_API_KEY") {
		t.Errorf("an update with OpenAI's key missing: %d %s", rec.Code, rec.Body)
	}
	for _, bad := range []string{`{"where":"online","provider":"deepseek"}`, `{"where":"online","provider":"openai","model":"gpt-6.2-astra"}`} {
		if rec := do("POST", "/api/ai/where", bad); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", bad, rec.Code, rec.Body)
		}
	}

	t.Setenv(semantic.LocalURLVar, "http://localhost:1234/v1")
	if rec := do("POST", "/api/ai/where", `{"where":"online"}`); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), semantic.LocalURLVar) {
		t.Errorf("over the environment: %d %s", rec.Code, rec.Body)
	}
}

// Enhance again reaches the pipeline, and Stop stops the app's own run: the run's context ends, and
// the page is told it was stopped. With nothing started here, there is nothing to stop.
func TestEnhanceAgainAndStop(t *testing.T) {
	t.Setenv(semantic.LocalURLVar, "")
	t.Setenv(keyVar, "sk-test")
	runs := make(chan Run, 1)
	_, do := updatingServer(t, func(ctx context.Context, root string, r Run) (Outcome, error) {
		if r.DryRun {
			return Outcome{}, ErrStopped
		}
		runs <- r
		<-ctx.Done()
		return Outcome{}, ctx.Err()
	})
	if rec := do("POST", "/api/update/stop", ""); rec.Code != http.StatusConflict {
		t.Errorf("stopping nothing: %d %s", rec.Code, rec.Body)
	}
	if rec := do("POST", "/api/update", `{"explain":true,"again":true,"agreed":{"explain":{"what":"explain","requests":1,"usd":0.01}}}`); rec.Code != http.StatusAccepted {
		t.Fatalf("enhance again: %d %s", rec.Code, rec.Body)
	}
	select {
	case r := <-runs:
		if !r.Again || !r.Explain {
			t.Errorf("the run was given %+v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the run never started")
	}
	if rec := do("POST", "/api/update/stop", ""); rec.Code != http.StatusOK {
		t.Fatalf("stop: %d %s", rec.Code, rec.Body)
	}
	deadline := time.Now().Add(5 * time.Second)
	for updatingNow(t, do).Running {
		if time.Now().After(deadline) {
			t.Fatal("the run didn't stop")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if last := updatingNow(t, do).Last; last == nil || !last.Stopped || !last.AI {
		t.Errorf("the page isn't told it was stopped: %+v", last)
	}
}

// Behind (local-version §15.2): what the page polls says the commit checked out and the one the latest
// version documents, so a commit shows as it lands; the same commit is not behind.
func TestTheAppSeesACommitLand(t *testing.T) {
	s, do := updatingServer(t, func(context.Context, string, Run) (Outcome, error) { return Outcome{}, nil })
	var got struct {
		Head, Documented string
		Latest           int64
	}
	read := func() {
		t.Helper()
		if err := json.Unmarshal(do("GET", "/api/updating", "").Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
	}
	read()
	if got.Documented != "def456" || got.Latest != 2 || got.Head != "" {
		t.Fatalf("with no git: %+v", got)
	}

	git := filepath.Join(s.root, ".git")
	if err := os.MkdirAll(git, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(git, "HEAD"), []byte("9c3e7d1aa0b1c2d3e4f5a6b7c8d9e0f1a2b3c4d5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	read()
	if got.Head != "9c3e7d1aa0b1" || got.Documented != "def456" {
		t.Errorf("a commit landed: %+v", got)
	}

	h, err := s.open()
	if err != nil {
		t.Fatal(err)
	}
	v, _ := h.Latest()
	if _, _, err := h.Save(v.Model, nil, "9c3e7d1aa0b1", "test"); err != nil {
		t.Fatal(err)
	}
	h.Close()
	read()
	if got.Head != got.Documented || got.Latest != 2 {
		t.Errorf("updated, the same architecture: %+v", got)
	}
}

// Remove the AI's work: what models wrote goes — the descriptions, what each part does, the whole
// system, the record of each enhancement, the remembered answers — and a plain update runs after it,
// asking no AI. The facts stay, and What was sent to AI keeps its record. Not while an update runs.
func TestRemoveTheAIsWork(t *testing.T) {
	release := make(chan struct{})
	ran := make(chan Run, 2)
	s, do := updatingServer(t, func(ctx context.Context, root string, r Run) (Outcome, error) {
		ran <- r
		<-release
		return Outcome{Version: 3, Changed: true}, nil
	})
	state := filepath.Join(s.root, ".archdoc")
	for _, name := range append(aiFiles, "model.json", "rules.yaml") {
		if err := os.WriteFile(filepath.Join(state, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h, err := s.open()
	if err != nil {
		t.Fatal(err)
	}
	h.Keep("ask", "what touches the users table", []byte(`{"answer":"…"}`))
	h.Keep("plan", "plans.md", []byte(`{}`))
	runID, err := h.SaveRun(store.Run{Status: "ok", EgressMode: "structure-only", Model: "claude-haiku-5-5"})
	logged, _ := h.Runs(100)
	h.Close()
	if err != nil || runID == 0 {
		t.Fatalf("a run to keep: %d %v", runID, err)
	}

	rec := do("POST", "/api/ai/forget", "")
	var said struct {
		Removed  []string
		Answers  int
		Updating bool
	}
	json.Unmarshal(rec.Body.Bytes(), &said)
	if rec.Code != http.StatusAccepted || len(said.Removed) != len(aiFiles) || said.Answers != 2 || !said.Updating {
		t.Fatalf("removing the AI's work: %d %s", rec.Code, rec.Body)
	}
	for _, name := range aiFiles {
		if _, err := os.Stat(filepath.Join(state, name)); !os.IsNotExist(err) {
			t.Errorf("%s is still there", name)
		}
	}
	for _, name := range []string{"model.json", "rules.yaml"} {
		if _, err := os.Stat(filepath.Join(state, name)); err != nil {
			t.Errorf("%s went, and is not the AI's", name)
		}
	}
	h, _ = s.open()
	if b, _, _ := h.Recall("ask", "what touches the users table"); b != nil {
		t.Error("an answer to Ask is still remembered")
	}
	if runs, _ := h.Runs(100); len(runs) != len(logged) {
		t.Errorf("What was sent to AI lost its record: %d runs, were %d", len(runs), len(logged))
	}
	h.Close()

	select {
	case r := <-ran:
		if r.Label || r.Explain || r.Interpret || r.Again {
			t.Errorf("the update after it asked for AI: %+v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no update ran after the AI's work went")
	}
	if rec := do("POST", "/api/ai/forget", ""); rec.Code != http.StatusConflict {
		t.Errorf("while the update runs: %d %s", rec.Code, rec.Body)
	}
	close(release)
}
