package semantic

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeLocal answers like an OpenAI-compatible server — Ollama, LM Studio — with content as the
// message and the usage given, and remembers every body it received.
func fakeLocal(t *testing.T, content, finish string, promptTokens int64) (*httptest.Server, *[][]byte) {
	t.Helper()
	var (
		mu       sync.Mutex
		received [][]byte
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		received = append(received, b)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": content}, "finish_reason": finish}},
			"usage":   map[string]any{"prompt_tokens": promptTokens, "completion_tokens": 42},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, &received
}

// The whole labelling run, through a local model: the request carries the system prompt, the turns
// and the schema the answer is held to; the answer is validated and applied as Claude's is; and the
// recorder has every byte that arrived.
func TestALocalModelLabelsLikeClaude(t *testing.T) {
	srv, received := fakeLocal(t, good().Text, "stop", 900)
	rec := &Recorder{}
	complete := Local(srv.URL+"/v1", "qwen3:30b-a3b", Schema(), 16000, rec)

	out, rep, err := Label(context.Background(), complete, "qwen3:30b-a3b", fixture())
	if err != nil {
		t.Fatalf("label: %v", err)
	}
	if rep.Ops == 0 || rep.InputTokens != 900 || rep.OutputTokens != 42 {
		t.Errorf("report: %+v", rep)
	}
	if api, _ := out.Node("svc:api"); api.Description != "Serves the public API" || api.DescProv.Note != "qwen3:30b-a3b" {
		t.Errorf("the description is %q, written by %q", api.Description, api.DescProv.Note)
	}

	if len(*received) != 1 {
		t.Fatalf("server received %d requests, want 1", len(*received))
	}
	var req struct {
		Model    string `json:"model"`
		Messages []struct {
			Role, Content string
		} `json:"messages"`
		MaxTokens      int64 `json:"max_tokens"`
		ResponseFormat struct {
			Type       string `json:"type"`
			JSONSchema struct {
				Strict bool           `json:"strict"`
				Schema map[string]any `json:"schema"`
			} `json:"json_schema"`
		} `json:"response_format"`
	}
	if err := json.Unmarshal((*received)[0], &req); err != nil {
		t.Fatal(err)
	}
	if req.Model != "qwen3:30b-a3b" || req.MaxTokens != 16000 {
		t.Errorf("model %q, max tokens %d", req.Model, req.MaxTokens)
	}
	// The instructions, then the schema the answer is held to — which a local server never shows the model.
	if len(req.Messages) != 2 || req.Messages[0].Role != "system" || !strings.HasPrefix(req.Messages[0].Content, system) ||
		!strings.Contains(req.Messages[0].Content, `"operations"`) || req.Messages[1].Role != "user" {
		t.Errorf("messages: %+v", req.Messages)
	}
	if req.ResponseFormat.Type != "json_schema" || !req.ResponseFormat.JSONSchema.Strict || req.ResponseFormat.JSONSchema.Schema["required"] == nil {
		t.Errorf("the answer is not held to the schema: %+v", req.ResponseFormat)
	}

	got := rec.Exchanges()
	if len(got) != 1 || string(got[0].Body) != string((*received)[0]) || got[0].Status != 200 || len(got[0].Response) == 0 {
		t.Errorf("the recorder does not hold what arrived: %+v", got)
	}
	if !strings.HasPrefix(got[0].URL, srv.URL) {
		t.Errorf("the run log says it went to %s", got[0].URL)
	}
}

// A thinking model's reasoning, left in the content, is not the answer.
func TestThinkingIsNotTheAnswer(t *testing.T) {
	srv, _ := fakeLocal(t, "<think>\nThe user wants labels…\n</think>\n\n"+good().Text, "stop", 900)
	r, err := Local(srv.URL+"/v1", "qwen3", Schema(), 1000, nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}})
	if err != nil || r.Text != good().Text {
		t.Fatalf("got %q, %v", r.Text, err)
	}
	if withoutThinking("<think>never ends") != "" {
		t.Error("unfinished thinking passed as an answer")
	}
	if withoutThinking(`{"a":1}`) != `{"a":1}` {
		t.Error("an answer with no thinking was changed")
	}
}

// A local model stopped by its token limit says so in the words the rest of the package reads.
func TestALocalModelsStopIsReadLikeClaudes(t *testing.T) {
	srv, _ := fakeLocal(t, `{"operations":[`, "length", 900)
	r, err := Local(srv.URL+"/v1", "qwen3", Schema(), 1000, nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}})
	if err != nil || r.Stop != "max_tokens" {
		t.Fatalf("stop %q, %v", r.Stop, err)
	}
}

// Ollama cuts a prompt longer than its context window and answers anyway. archdoc does not take
// that answer: a prompt read as far fewer tokens than it can hold was not read whole.
func TestAPromptCutByTheContextWindowIsRefused(t *testing.T) {
	prompt := strings.Repeat(`{"id":"api","name":"API","kind":"container"},`, 2000) // ~90 KB
	srv, _ := fakeLocal(t, good().Text, "stop", 2048)
	_, err := Local(srv.URL+"/v1", "qwen3", Schema(), 1000, nil)(context.Background(), "s", []Turn{{Role: "user", Text: prompt}})
	if err == nil || !strings.Contains(err.Error(), "context window") || !strings.Contains(err.Error(), "LM Studio") {
		t.Fatalf("a cut prompt was taken: %v", err)
	}
}

// Nothing listening, a model not downloaded: each says what to do.
func TestALocalModelsFailuresSayWhatToDo(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := "http://" + ln.Addr().String() + "/v1"
	ln.Close()
	_, err = Local(closed, "qwen3", Schema(), 1000, nil)(context.Background(), "s", nil)
	if err == nil || !strings.Contains(err.Error(), "ollama serve") {
		t.Errorf("nothing listening: %v", err)
	}

	missing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":{"message":"model \"qwen9\" not found, try pulling it first","type":"api_error"}}`))
	}))
	defer missing.Close()
	_, err = Local(missing.URL+"/v1", "qwen9", Schema(), 1000, nil)(context.Background(), "s", nil)
	if err == nil || !strings.Contains(err.Error(), "ollama pull qwen9") {
		t.Errorf("a missing model: %v", err)
	}

	_, err = Local(missing.URL+"/v1", "", Schema(), 1000, nil)(context.Background(), "s", nil)
	if err == nil || !strings.Contains(err.Error(), LocalModelVar) {
		t.Errorf("no model named: %v", err)
	}
}

// With ARCHDOC_MODEL_URL set, every request goes to the local model whatever model was asked for,
// is reported under its name, costs nothing, and the person is told where it goes.
func TestTheEnvironmentChoosesTheLocalModel(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv(LocalURLVar, "")
	t.Setenv(LocalModelVar, "")
	if Ready() || Answering(Haiku) != Haiku || Destination() != "Anthropic, on your key" {
		t.Fatalf("with nothing set: ready %v, answering %s, to %s", Ready(), Answering(Haiku), Destination())
	}

	srv, received := fakeLocal(t, good().Text, "stop", 900)
	t.Setenv(LocalURLVar, srv.URL+"/v1/")
	t.Setenv(LocalModelVar, "qwen3:14b")
	if !Ready() || Answering(Haiku) != "qwen3:14b" || Answering(Sonnet) != "qwen3:14b" {
		t.Errorf("ready %v, answering %s", Ready(), Answering(Haiku))
	}
	if !strings.Contains(Destination(), "qwen3:14b") || !strings.Contains(Destination(), srv.URL) {
		t.Errorf("to %s", Destination())
	}
	if usd, known := Cost("qwen3:14b", 1e6, 1e6); usd != 0 || !known {
		t.Errorf("the local model costs %v (known %v)", usd, known)
	}
	if _, known := Cost("llama3", 1e6, 1e6); known {
		t.Error("a model that is neither Claude nor the local one has a price")
	}

	if _, err := New(Haiku, Schema(), 1000, "low", nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}}); err != nil {
		t.Fatal(err)
	}
	var req struct{ Model string }
	if len(*received) != 1 || json.Unmarshal((*received)[0], &req) != nil || req.Model != "qwen3:14b" {
		t.Errorf("a request for Haiku went to %+v", req)
	}
}

// fakeOllama answers like Ollama's own API — its version, a model's context length, and a chat —
// and remembers every chat body it received.
func fakeOllama(t *testing.T, contextLength int64, content string, promptTokens int64) (*httptest.Server, *[][]byte) {
	t.Helper()
	var (
		mu    sync.Mutex
		chats [][]byte
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/version":
			w.Write([]byte(`{"version":"0.40.17"}`))
		case "/api/show":
			json.NewEncoder(w).Encode(map[string]any{"model_info": map[string]any{
				"qwen3.context_length": contextLength, "qwen3.rope.scaling.original_context_length": 4096}})
		case "/api/chat":
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			chats = append(chats, b)
			mu.Unlock()
			json.NewEncoder(w).Encode(map[string]any{
				"message":     map[string]any{"role": "assistant", "content": content, "thinking": "Let me label these…"},
				"done_reason": "stop", "prompt_eval_count": promptTokens, "eval_count": 42})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &chats
}

// Ollama is asked through its own API, told the context window the request needs — so nobody has to
// start it with a larger one — held to the schema by its format, and its reasoning is not the answer.
// Only the chat is in the run log: looking at the server carries nothing from the repository.
func TestOllamaIsToldTheContextWindowItNeeds(t *testing.T) {
	srv, chats := fakeOllama(t, 40960, good().Text, 900)
	rec := &Recorder{}
	complete := Local(srv.URL+"/v1", "qwen3:14b", Schema(), 16000, rec)

	out, rep, err := Label(context.Background(), complete, "qwen3:14b", fixture())
	if err != nil {
		t.Fatalf("label: %v", err)
	}
	if api, _ := out.Node("svc:api"); api.Description != "Serves the public API" || rep.InputTokens != 900 || rep.OutputTokens != 42 {
		t.Errorf("description %q, tokens %d in %d out", api.Description, rep.InputTokens, rep.OutputTokens)
	}
	if len(*chats) != 1 {
		t.Fatalf("Ollama received %d chats, want 1", len(*chats))
	}
	var req struct {
		Model    string         `json:"model"`
		Stream   bool           `json:"stream"`
		Format   map[string]any `json:"format"`
		Messages []struct{ Role, Content string }
		Options  struct {
			NumCtx      int64    `json:"num_ctx"`
			NumPredict  int64    `json:"num_predict"`
			Temperature *float64 `json:"temperature"`
		} `json:"options"`
	}
	if err := json.Unmarshal((*chats)[0], &req); err != nil {
		t.Fatal(err)
	}
	// A small prompt and 16,000 tokens of answer: 32,768, under qwen3's 40,960.
	// Asked at a lower temperature than the server's default, for steadier answers.
	if req.Model != "qwen3:14b" || req.Stream || req.Format["required"] == nil || req.Options.NumCtx != 32768 || req.Options.NumPredict != 16000 ||
		req.Options.Temperature == nil || *req.Options.Temperature != localTemperature {
		t.Errorf("request: %+v", req)
	}
	if len(req.Messages) != 2 || req.Messages[0].Role != "system" {
		t.Errorf("messages: %+v", req.Messages)
	}
	got := rec.Exchanges()
	if len(got) != 1 || !strings.HasSuffix(got[0].URL, "/api/chat") || string(got[0].Body) != string((*chats)[0]) {
		t.Errorf("the run log holds %d exchanges, the first to %v", len(got), got)
	}
}

// The window is a power of two from 8,192, so a run's requests mostly share one and Ollama does not
// reload the model between them — and never more than the model holds.
func TestTheContextWindowIsSizedAndCapped(t *testing.T) {
	for _, c := range []struct{ bytes, answer, max, want int64 }{
		{3000, 3000, 0, 8192},
		{30000, 3000, 131072, 16384},
		{60000, 16000, 131072, 65536},
		{60000, 16000, 40960, 40960},
	} {
		if got := contextWindow(c.bytes, c.answer, c.max); got != c.want {
			t.Errorf("contextWindow(%d, %d, %d) = %d, want %d", c.bytes, c.answer, c.max, got, c.want)
		}
	}
}

// A request longer than the model can hold is refused, and says to choose another model: archdoc
// already gave Ollama the largest window that model has.
func TestARequestLongerThanTheModelHoldsIsRefused(t *testing.T) {
	prompt := strings.Repeat(`{"id":"api","name":"API","kind":"container"},`, 2000) // ~90 KB
	srv, _ := fakeOllama(t, 8192, good().Text, 2048)
	_, err := Local(srv.URL+"/v1", "qwen3:4b", Schema(), 1000, nil)(context.Background(), "s", []Turn{{Role: "user", Text: prompt}})
	if err == nil || !strings.Contains(err.Error(), "larger context window") || !strings.Contains(err.Error(), "8192") {
		t.Fatalf("a cut prompt was taken: %v", err)
	}
}
