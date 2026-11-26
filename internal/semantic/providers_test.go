package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// seen is one request a fake provider received.
type seen struct {
	path, auth string
	body       []byte
}

// fakeProvider answers like a provider's chat-completions API — with status and body as given — and
// remembers every request it received, whatever its path.
func fakeProvider(t *testing.T, status int, answer any) (*httptest.Server, *[]seen) {
	t.Helper()
	var (
		mu       sync.Mutex
		received []seen
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		received = append(received, seen{path: r.URL.Path, auth: r.Header.Get("Authorization"), body: b})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(answer)
	}))
	t.Cleanup(srv.Close)
	return srv, &received
}

// chatAnswer is a chat-completions answer with content, the finish given and the usage.
func chatAnswer(content, finish string, prompt, completion, total int64) map[string]any {
	return map[string]any{
		"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": content}, "finish_reason": finish}},
		"usage":   map[string]any{"prompt_tokens": prompt, "completion_tokens": completion, "total_tokens": total},
	}
}

// pointAt sends the provider's requests to url for the test, and gives it back.
func pointAt(t *testing.T, id, url string) Provider {
	t.Helper()
	for i := range Providers {
		if Providers[i].ID == id {
			was := Providers[i].URL
			Providers[i].URL = url
			t.Cleanup(func() { Providers[i].URL = was })
			return Providers[i]
		}
	}
	t.Fatalf("no provider %q", id)
	return Provider{}
}

// chatBody is what a chat-completions request carries.
type chatBody struct {
	Model    string `json:"model"`
	Messages []struct {
		Role, Content string
	} `json:"messages"`
	MaxTokens           *int64   `json:"max_tokens"`
	MaxCompletionTokens int64    `json:"max_completion_tokens"`
	ReasoningEffort     string   `json:"reasoning_effort"`
	Temperature         *float64 `json:"temperature"`
	ResponseFormat      struct {
		Type       string `json:"type"`
		JSONSchema struct {
			Strict bool           `json:"strict"`
			Schema map[string]any `json:"schema"`
		} `json:"json_schema"`
	} `json:"response_format"`
}

// A labelling run through OpenAI: one request, to its chat completions and nowhere else — no look at
// the server — with the key from OPENAI_API_KEY as a bearer token, the cap as max_completion_tokens,
// the effort, and the schema held strictly and not repeated in the instructions, which OpenAI shows
// the model itself. The run log has the request and not the key.
func TestOpenAIIsAskedAsAProvider(t *testing.T) {
	ownSettings(t)
	t.Setenv("OPENAI_API_KEY", "sk-test-openai")
	srv, received := fakeProvider(t, http.StatusOK, chatAnswer(good().Text, "stop", 900, 42, 942))
	p := pointAt(t, OpenAI, srv.URL+"/v1")
	rec := &Recorder{}

	out, rep, err := Label(context.Background(), Hosted(p, "gpt-5.4-mini", Schema(), 16000, "medium", rec), "gpt-5.4-mini", fixture())
	if err != nil {
		t.Fatalf("label: %v", err)
	}
	if rep.InputTokens != 900 || rep.OutputTokens != 42 {
		t.Errorf("report: %+v", rep)
	}
	if api, _ := out.Node("svc:api"); api.Description != "Serves the public API" || api.DescProv.Note != "gpt-5.4-mini" {
		t.Errorf("the description is %q, written by %q", api.Description, api.DescProv.Note)
	}
	if len(*received) != 1 || (*received)[0].path != "/v1/chat/completions" {
		t.Fatalf("received %+v, want one request to /v1/chat/completions", *received)
	}
	got := (*received)[0]
	if got.auth != "Bearer sk-test-openai" {
		t.Errorf("authorization %q", got.auth)
	}
	var body chatBody
	if err := json.Unmarshal(got.body, &body); err != nil {
		t.Fatal(err)
	}
	// A provider keeps its own temperature: only a model on this machine is told one.
	if body.Model != "gpt-5.4-mini" || body.MaxTokens != nil || body.MaxCompletionTokens != 16000 || body.ReasoningEffort != "medium" || body.Temperature != nil {
		t.Errorf("model %q, max_tokens %v, max_completion_tokens %d, effort %q", body.Model, body.MaxTokens, body.MaxCompletionTokens, body.ReasoningEffort)
	}
	if body.ResponseFormat.Type != "json_schema" || !body.ResponseFormat.JSONSchema.Strict || body.ResponseFormat.JSONSchema.Schema["required"] == nil {
		t.Errorf("the answer is not held to the schema: %+v", body.ResponseFormat)
	}
	if len(body.Messages) != 2 || body.Messages[0].Content != system {
		t.Errorf("the instructions are not as written: %+v", body.Messages)
	}
	ex := rec.Exchanges()
	if len(ex) != 1 || !strings.HasSuffix(ex[0].URL, "/v1/chat/completions") || strings.Contains(string(ex[0].Body), "sk-test-openai") {
		t.Errorf("the run log: %+v", ex)
	}
}

// Gemini, through its compatible endpoint: the schema is written into the instructions too, until it
// is checked that the endpoint shows it to the model; and the thinking its completion_tokens leaves
// out, but its total counts, is counted as output — what it is billed as.
func TestGeminiIsAskedAndItsThinkingCounted(t *testing.T) {
	ownSettings(t)
	t.Setenv("GEMINI_API_KEY", "gm-test")
	srv, received := fakeProvider(t, http.StatusOK, chatAnswer(good().Text, "stop", 900, 40, 1240))
	p := pointAt(t, Gemini, srv.URL+"/v1beta/openai")

	reply, err := Hosted(p, "gemini-3.5-flash-lite", Schema(), 16000, "low", nil)(context.Background(), system, []Turn{{Role: "user", Text: "u"}})
	if err != nil {
		t.Fatal(err)
	}
	if reply.InputTokens != 900 || reply.OutputTokens != 340 {
		t.Errorf("tokens in %d, out %d — want 900 and 340, the thinking with the answer", reply.InputTokens, reply.OutputTokens)
	}
	if len(*received) != 1 || (*received)[0].path != "/v1beta/openai/chat/completions" || (*received)[0].auth != "Bearer gm-test" {
		t.Fatalf("received %+v", *received)
	}
	var body chatBody
	if err := json.Unmarshal((*received)[0].body, &body); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(body.Messages[0].Content, system) || !strings.Contains(body.Messages[0].Content, `"operations"`) || body.ReasoningEffort != "low" {
		t.Errorf("instructions %q, effort %q", body.Messages[0].Content, body.ReasoningEffort)
	}
}

// A local server is asked as before: max_tokens, and no effort, which is a provider's.
func TestALocalServerIsNotToldAProvidersFields(t *testing.T) {
	srv, received := fakeLocal(t, good().Text, "stop", 900)
	if _, err := Local(srv.URL+"/v1", "qwen3:14b", Schema(), 16000, nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}}); err != nil {
		t.Fatal(err)
	}
	var body chatBody
	if err := json.Unmarshal((*received)[0], &body); err != nil {
		t.Fatal(err)
	}
	if body.MaxTokens == nil || *body.MaxTokens != 16000 || body.MaxCompletionTokens != 0 || body.ReasoningEffort != "" {
		t.Errorf("max_tokens %v, max_completion_tokens %d, effort %q", body.MaxTokens, body.MaxCompletionTokens, body.ReasoningEffort)
	}
}

// What a provider refuses is said in its name, with what to do. A refused key's own message is left
// out — OpenAI's repeats part of the key — and Gemini's 400 for a key it doesn't know is a refused
// key too. With no key set, nothing is sent at all.
func TestAProvidersRefusalIsSaidInItsName(t *testing.T) {
	ownSettings(t)
	t.Setenv("OPENAI_API_KEY", "sk-test-openai")
	t.Setenv("GEMINI_API_KEY", "gm-test")
	ask := func(p Provider) error {
		_, err := Hosted(p, p.Models[0].Name, Schema(), 1000, "low", nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}})
		return err
	}

	srv, _ := fakeProvider(t, http.StatusUnauthorized, map[string]any{"error": map[string]any{"message": "Incorrect API key provided: sk-test-****nai."}})
	err := ask(pointAt(t, OpenAI, srv.URL))
	if err == nil || !strings.Contains(err.Error(), "OpenAI refused the key") || !strings.Contains(err.Error(), "OPENAI_API_KEY") || strings.Contains(err.Error(), "sk-test") {
		t.Errorf("a refused OpenAI key: %v", err)
	}

	srv, _ = fakeProvider(t, http.StatusBadRequest, []map[string]any{{"error": map[string]any{"code": 400, "message": "API key not valid. Please pass a valid API key.", "status": "INVALID_ARGUMENT"}}})
	if err := ask(pointAt(t, Gemini, srv.URL)); err == nil || !strings.Contains(err.Error(), "Google refused the key") || !strings.Contains(err.Error(), "GEMINI_API_KEY") {
		t.Errorf("a refused Gemini key: %v", err)
	}

	srv, _ = fakeProvider(t, http.StatusTooManyRequests, []map[string]any{{"error": map[string]any{"message": "Resource has been exhausted"}}})
	if err := ask(pointAt(t, Gemini, srv.URL)); err == nil || !strings.Contains(err.Error(), "rate limited by Google") || !strings.Contains(err.Error(), "Resource has been exhausted") {
		t.Errorf("Gemini out of quota: %v", err)
	}

	srv, _ = fakeProvider(t, http.StatusNotFound, map[string]any{"error": map[string]any{"message": "The model `gpt-5.4-mini` does not exist"}})
	if err := ask(pointAt(t, OpenAI, srv.URL)); err == nil || !strings.Contains(err.Error(), `OpenAI has no model "gpt-5.4-mini"`) {
		t.Errorf("a model the key may not use: %v", err)
	}

	srv, received := fakeProvider(t, http.StatusOK, chatAnswer("{}", "stop", 1, 1, 2))
	t.Setenv("OPENAI_API_KEY", "")
	if err := ask(pointAt(t, OpenAI, srv.URL)); err == nil || !strings.Contains(err.Error(), "OPENAI_API_KEY isn’t set") || len(*received) != 0 {
		t.Errorf("with no key: %v, %d sent", err, len(*received))
	}
}

// A provider's content filter is a refusal, reported as one.
func TestAContentFilterIsARefusal(t *testing.T) {
	ownSettings(t)
	t.Setenv("OPENAI_API_KEY", "sk-test")
	srv, _ := fakeProvider(t, http.StatusOK, chatAnswer("", "content_filter", 100, 0, 100))
	reply, err := Hosted(pointAt(t, OpenAI, srv.URL), "gpt-5.4-mini", Schema(), 1000, "low", nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}})
	if err != nil || !reply.Refused {
		t.Errorf("reply %+v, %v — want a refusal", reply, err)
	}
}

// With nothing chosen, the first provider whose key is set answers, Claude first; a request for Haiku
// goes to its default model and one for Sonnet to its stronger, the same however often asked. A
// provider chosen in the app stays chosen when its key goes — not ready, rather than another sending.
func TestTheProviderIsChosen(t *testing.T) {
	path := ownSettings(t)
	if c := Current(); c.Provider != Anthropic || c.By != ByDefault || Ready() || !strings.Contains(NotReady(), "ANTHROPIC_API_KEY") {
		t.Errorf("no key at all: %+v, ready %v, %q", c, Ready(), NotReady())
	}

	t.Setenv("GEMINI_API_KEY", "gm-test")
	if c := Current(); c.Provider != Gemini || !Ready() || NotReady() != "" || AnsweredBy() != Gemini || Destination() != "Google, on your key" {
		t.Errorf("Gemini's key alone: %+v, ready %v, by %q, to %q", c, Ready(), AnsweredBy(), Destination())
	}
	if a, s := Answering(Haiku), Answering(Sonnet); a != "gemini-3.5-flash-lite" || s != "gemini-3.8-flash" || Answering(s) != s || Answering(a) != a {
		t.Errorf("Haiku answered by %q, Sonnet by %q", a, s)
	}
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	if c := Current(); c.Provider != Anthropic || Answering(Sonnet) != Sonnet || Destination() != "Anthropic, on your key" {
		t.Errorf("with Anthropic's key too: %+v, Sonnet by %q", c, Answering(Sonnet))
	}

	if err := Choose(Choice{Where: Online, Provider: OpenAI, Model: "gpt-6.1-terra"}); err != nil {
		t.Fatal(err)
	}
	c := Current()
	if c.Provider != OpenAI || c.By != BySettings || c.Model != "gpt-6.1-terra" || Ready() || !strings.Contains(NotReady(), "OPENAI_API_KEY") {
		t.Errorf("OpenAI chosen, with no key of its own: %+v, ready %v", c, Ready())
	}
	if Answering(Haiku) != "gpt-6.1-terra" || Answering(Sonnet) != "gpt-6.1-terra" {
		t.Errorf("the model chosen does not answer: %q, %q", Answering(Haiku), Answering(Sonnet))
	}

	// New sends to the provider chosen, as the model chosen.
	t.Setenv("OPENAI_API_KEY", "sk-test")
	srv, received := fakeProvider(t, http.StatusOK, chatAnswer(good().Text, "stop", 10, 10, 20))
	pointAt(t, OpenAI, srv.URL+"/v1")
	if _, err := New(Haiku, Schema(), 1000, "low", nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}}); err != nil || len(*received) != 1 {
		t.Fatalf("a request did not go to OpenAI: %v, %d received", err, len(*received))
	}
	var body chatBody
	_ = json.Unmarshal((*received)[0].body, &body)
	if body.Model != "gpt-6.1-terra" {
		t.Errorf("asked as %q", body.Model)
	}

	// An older settings file, online with no provider, is online with the first key's.
	if err := Choose(Choice{Where: Online}); err != nil {
		t.Fatal(err)
	}
	if c := Current(); c.Provider != Anthropic || c.By != BySettings || c.Model != "" {
		t.Errorf("online, no provider chosen: %+v (settings %s)", c, path)
	}
}

// ARCHDOC_PROVIDER decides over the app, which says by which variable and can't change it;
// ARCHDOC_MODEL_URL decides over both. A provider archdoc doesn't know is not ready, says so, and sends
// nothing.
func TestTheEnvironmentNamesTheProvider(t *testing.T) {
	ownSettings(t)
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	t.Setenv(ProviderVar, "OpenAI")
	if c := Current(); c.Provider != OpenAI || c.By != ByEnvironment || c.Var != ProviderVar || !Ready() {
		t.Errorf("ARCHDOC_PROVIDER=OpenAI: %+v", c)
	}
	err := Choose(Choice{Where: Online, Provider: Anthropic})
	if !errors.Is(err, ErrSetByEnvironment) || !strings.Contains(err.Error(), ProviderVar) {
		t.Errorf("the app changed what the environment decides: %v", err)
	}

	t.Setenv(LocalURLVar, "http://localhost:11434/v1")
	t.Setenv(LocalModelVar, "gpt-oss:20b")
	if c := Current(); c.Where != ThisMachine || c.Var != LocalURLVar || AnsweredBy() != ThisMachine {
		t.Errorf("with a local model set too: %+v", c)
	}
	t.Setenv(LocalURLVar, "")

	t.Setenv(ProviderVar, "deepseek")
	srv, received := fakeProvider(t, http.StatusOK, chatAnswer("{}", "stop", 1, 1, 2))
	pointAt(t, OpenAI, srv.URL)
	_, err = New(Haiku, Schema(), 1000, "low", nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}})
	if Ready() || !strings.Contains(NotReady(), `"deepseek"`) || err == nil || !strings.Contains(err.Error(), "anthropic, openai, gemini") || len(*received) != 0 {
		t.Errorf("an unknown provider: ready %v, %q, %v, %d sent", Ready(), NotReady(), err, len(*received))
	}
}

// Look lists every provider with whether its key is set, and never a key; Key stays Anthropic's.
func TestLookSaysWhichKeysAreSet(t *testing.T) {
	ownSettings(t)
	was, wasL := OllamaURL, LMStudioURL
	OllamaURL, LMStudioURL = "http://127.0.0.1:1", "http://127.0.0.1:1"
	t.Cleanup(func() { OllamaURL, LMStudioURL = was, wasL })
	t.Setenv("OPENAI_API_KEY", "sk-secret-value")

	f := Look(context.Background())
	if f.Key || len(f.Providers) != 3 {
		t.Fatalf("found %+v", f)
	}
	keys := map[string]bool{}
	for _, p := range f.Providers {
		keys[p.ID] = p.Key
	}
	if keys[Anthropic] || !keys[OpenAI] || keys[Gemini] {
		t.Errorf("keys found: %v", keys)
	}
	b, _ := json.Marshal(f)
	if strings.Contains(string(b), "sk-secret-value") || !strings.Contains(string(b), `"key_var":"OPENAI_API_KEY"`) || strings.Contains(string(b), "api.openai.com") {
		t.Errorf("what the app is sent: %s", b)
	}
}

// The new models are priced from their providers' rates; Gemini 3.8 Flash at its introductory price
// until the year's end, then at its own.
func TestTheProvidersModelsArePriced(t *testing.T) {
	ownSettings(t)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if usd, ok := Cost("gpt-5.4-mini", 1_000_000, 1_000_000); !ok || !near(usd, 5.25) {
		t.Errorf("gpt-5.4-mini: %v %v", usd, ok)
	}
	if usd, ok := Cost("gemini-3.5-flash-lite", 1_000_000, 1_000_000); !ok || !near(usd, 2.80) {
		t.Errorf("gemini-3.5-flash-lite: %v %v", usd, ok)
	}
	was := pricedAt
	t.Cleanup(func() { pricedAt = was })
	pricedAt = func() time.Time { return time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC) }
	if usd, _ := Cost("gemini-3.8-flash", 1_000_000, 1_000_000); !near(usd, 4.50) {
		t.Errorf("gemini-3.8-flash in December: %v", usd)
	}
	pricedAt = func() time.Time { return time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC) }
	if usd, _ := Cost("gemini-3.8-flash", 1_000_000, 1_000_000); !near(usd, 9.00) {
		t.Errorf("gemini-3.8-flash from January: %v", usd)
	}
	for _, p := range Providers {
		for _, m := range p.Models {
			if _, ok := Cost(m.Name, 1, 1); !ok {
				t.Errorf("%s's model %s has no price", p.Name, m.Name)
			}
		}
	}
}
