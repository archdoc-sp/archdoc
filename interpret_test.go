package archdoc_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/cruzambrociogl/archdoc"
)

// An interpretation sends nothing until its Consent agrees, says every request and their cost when it
// asks, and is never sent above its cap.
func TestInterpretAsksFirstAndKeepsToItsCap(t *testing.T) {
	m, err := archdoc.ReadModel(shop(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := archdoc.Interpret(context.Background(), m, archdoc.InterpretOptions{}); err == nil {
		t.Error("an interpretation with no Consent went ahead")
	}
	var asked archdoc.Request
	_, err = archdoc.Interpret(context.Background(), m, archdoc.InterpretOptions{DryRun: true,
		Consent: func(r archdoc.Request) error { asked = r; return nil }})
	if !errors.Is(err, archdoc.ErrStopped) {
		t.Fatalf("a dry run: %v", err)
	}
	// The grouping, the writing, then the shop's one feature, its scenario, and the check.
	if asked.What != "interpret" || len(asked.Plans) != 5 || !asked.EstimateKnown || asked.Estimate <= 0 ||
		asked.Model != archdoc.Haiku {
		t.Errorf("the Consent was asked %+v", asked)
	}
	var withSonnet archdoc.Request
	archdoc.Interpret(context.Background(), m, archdoc.InterpretOptions{DryRun: true, WriteModel: archdoc.Sonnet,
		Consent: func(r archdoc.Request) error { withSonnet = r; return nil }})
	if withSonnet.Model != archdoc.Haiku+", then "+archdoc.Sonnet || withSonnet.Estimate <= asked.Estimate {
		t.Errorf("writing on Sonnet: asked %q, about $%.4f against Haiku's $%.4f", withSonnet.Model, withSonnet.Estimate, asked.Estimate)
	}
	if strings.Contains(asked.Plans[0].Prompt+asked.Plans[1].Prompt, "return this.") {
		t.Error("a request carries code")
	}
	called := false
	_, err = archdoc.Interpret(context.Background(), m, archdoc.InterpretOptions{Cap: asked.Estimate / 2,
		Consent: func(archdoc.Request) error { called = true; return nil }})
	if !errors.Is(err, archdoc.ErrOverCap) || called {
		t.Errorf("over its cap: %v, asked %v", err, called)
	}
}

// fakeClaude answers the requests of an interpretation for the shop, and counts what arrived. A
// writing request is refused with a 400 while fail is set.
func fakeClaude(t *testing.T, fail *bool) *[]map[string]any {
	t.Helper()
	var mu sync.Mutex
	var got []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		got = append(got, body)
		mu.Unlock()
		b, _ := json.Marshal(body["system"])
		answer := `{"concepts":[],"areas":[],"systems":[]}`
		if strings.Contains(string(b), "You are writing") {
			if *fail {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"no"}}`))
				return
			}
			answer = `{"thesis":{"text":"A shop: an API in front of a database and a cache.","cites":["svc:api","svc:db"]},
				"scenarios":[],"review":[{"text":"The API is the only way in.","kind":"observation","cites":["svc:api"]}],
				"notes":[{"diagram":"container","text":"Everything goes through the API.","cites":["svc:api"]}]}`
		}
		if body["stream"] == true { // a request that may answer at length is streamed: the API's events
			w.Header().Set("Content-Type", "text/event-stream")
			event := func(name string, data map[string]any) {
				b, _ := json.Marshal(data)
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
			}
			event("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": "msg_test", "type": "message", "role": "assistant",
				"model": body["model"], "content": []any{}, "usage": map[string]any{"input_tokens": 2000, "output_tokens": 1}}})
			event("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
			event("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": answer}})
			event("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
			event("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "end_turn"}, "usage": map[string]any{"output_tokens": 400}})
			event("message_stop", map[string]any{"type": "message_stop"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": "msg_test", "type": "message", "role": "assistant", "model": body["model"],
			"stop_reason": "end_turn", "content": []map[string]any{{"type": "text", "text": answer}},
			"usage": map[string]any{"input_tokens": 2000, "output_tokens": 400}})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_WORKSPACE_ID", "")
	return &got
}

// A run with Interpret writes the documentation, then explains it, keeps the explanation beside the
// model, logs what it sent, and does not pay again for an architecture it has explained.
func TestGenerateExplainsOnceAndKeepsIt(t *testing.T) {
	fail := false
	sent := fakeClaude(t, &fail)
	root := shop(t)
	yes := func(archdoc.Request) error { return nil }
	run := func(again bool) (*archdoc.Generated, error) {
		return archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{History: true,
			Interpret: &archdoc.InterpretOptions{Consent: yes, Again: again}})
	}
	res, err := run(false)
	if err != nil {
		t.Fatal(err)
	}
	// The grouping, the shop's one feature, the writing, its scenario, the check.
	if len(*sent) != 5 || res.Interpretation == nil || res.Interpretation.Fingerprint == "" || len(res.Interpretation.Notes) != 1 {
		t.Fatalf("sent %d, interpretation %+v", len(*sent), res.Interpretation)
	}
	for _, body := range *sent {
		if body["model"] != archdoc.Haiku || body["fallbacks"] != nil {
			t.Errorf("a request to %v with fallbacks %v: Haiku, which has none", body["model"], body["fallbacks"])
		}
	}
	// The grouping request thinks at length before it answers, so it has room for that, and is streamed;
	// the writing request is not.
	var w map[string]any
	for _, body := range *sent {
		if b, _ := json.Marshal(body["system"]); strings.Contains(string(b), "You are writing") {
			w = body
		}
	}
	if g := (*sent)[0]; w == nil || g["max_tokens"] != float64(32000) || g["stream"] != true || w["max_tokens"] != float64(16000) || w["stream"] == true {
		t.Errorf("grouping cap %v, streamed %v; writing cap %v, streamed %v", g["max_tokens"], g["stream"], w["max_tokens"], w["stream"])
	}
	kept, err := archdoc.ReadInterpretation(root)
	if err != nil || kept.Thesis.Text != res.Interpretation.Thesis.Text {
		t.Fatalf("kept %+v, %v", kept, err)
	}
	h, _ := archdoc.OpenHistory(root)
	runs, _ := h.Runs(10)
	h.Close()
	if len(runs) != 1 || runs[0].Requests != 5 || !runs[0].CostKnown {
		t.Errorf("the run log holds %+v", runs)
	}

	// The documents carry it: the context opens with the thesis, and the risks chapter has a draft
	// beside it. A run that sends nothing writes them again, byte for byte.
	docsAt := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(root, "docs", "architecture", name))
		return string(b)
	}
	contextDoc, risks := docsAt("03-context-and-scope.generated.md"), docsAt("11-risks-and-technical-debt.draft.generated.md")
	if !strings.Contains(contextDoc, "A shop: an API in front of a database and a cache. — *rests on* `svc:api`, `svc:db`") ||
		!strings.Contains(risks, "The API is the only way in.") || !strings.Contains(docsAt("index.generated.md"), "[a draft by AI](11-risks-and-technical-debt.draft.generated.md)") {
		t.Errorf("the documents do not carry the explanation:\n%s\n---\n%s", contextDoc, risks)
	}
	if _, err := run(false); err != nil || len(*sent) != 5 {
		t.Errorf("the same architecture again: %v, %d requests in all — it was explained already", err, len(*sent))
	}
	if docsAt("03-context-and-scope.generated.md") != contextDoc || docsAt("11-risks-and-technical-debt.draft.generated.md") != risks {
		t.Error("a run that sent nothing wrote the documents differently")
	}
	if _, err := run(true); err != nil || len(*sent) != 10 {
		t.Errorf("--again: %v, %d requests in all", err, len(*sent))
	}

	// An explanation of another architecture is in no document: the drafts go, the sections lose it.
	kept2, _ := archdoc.ReadInterpretation(root)
	kept2.Fingerprint = "another architecture"
	stale, _ := json.Marshal(kept2)
	os.WriteFile(filepath.Join(root, archdoc.InterpretationFile), stale, 0o644)
	if _, err := archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{History: true}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(docsAt("03-context-and-scope.generated.md"), "Written by AI") || docsAt("11-risks-and-technical-debt.draft.generated.md") != "" {
		t.Error("the documents carry an explanation of another architecture")
	}

	// A failed explanation costs the documentation nothing, and keeps the last explanation.
	fail = true
	res, err = run(true)
	if err == nil || !strings.Contains(err.Error(), "documentation is written") || res == nil {
		t.Errorf("a failed explanation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "architecture", "index.generated.md")); err != nil {
		t.Error("the documentation was not written")
	}
	if again, _ := archdoc.ReadInterpretation(root); again == nil || again.Thesis.Text != kept.Thesis.Text {
		t.Error("a failed explanation replaced the last one")
	}
}
