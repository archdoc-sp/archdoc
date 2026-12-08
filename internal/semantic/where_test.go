package semantic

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
)

// ownSettings gives a test its own settings file, and a terminal with nothing set.
func ownSettings(t *testing.T) string {
	t.Helper()
	path, was := filepath.Join(t.TempDir(), "settings.json"), SettingsFile
	SettingsFile = func() (string, error) { return path, nil }
	t.Cleanup(func() { SettingsFile = was })
	t.Setenv(LocalURLVar, "")
	t.Setenv(LocalModelVar, "")
	t.Setenv(ProviderVar, "")
	for _, p := range Providers {
		t.Setenv(p.KeyVar, "")
	}
	return path
}

// Online until something is chosen; a model on this machine, once chosen in the app, answers every
// request and is remembered; online again when chosen.
func TestWhereAIRunsIsChosenAndRemembered(t *testing.T) {
	path := ownSettings(t)
	if c := Current(); c.Where != Online || c.By != ByDefault || Ready() {
		t.Fatalf("with nothing chosen: %+v, ready %v", c, Ready())
	}

	srv, received := fakeLocal(t, good().Text, "stop", 900)
	if err := Choose(Choice{Where: ThisMachine, URL: srv.URL + "/v1/", Model: "qwen3:14b"}); err != nil {
		t.Fatal(err)
	}
	c := Current()
	if c.Where != ThisMachine || c.By != BySettings || c.URL != srv.URL+"/v1" || c.Model != "qwen3:14b" || !Ready() || Answering(Haiku) != "qwen3:14b" {
		t.Errorf("after choosing this machine: %+v, ready %v, answering %s", c, Ready(), Answering(Haiku))
	}
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), `"model": "qwen3:14b"`) {
		t.Errorf("the choice is not remembered: %s %v", b, err)
	}
	if _, err := New(Haiku, Schema(), 1000, "low", nil)(context.Background(), "s", []Turn{{Role: "user", Text: "u"}}); err != nil || len(*received) != 1 {
		t.Errorf("a request did not go to the model chosen: %v, %d received", err, len(*received))
	}

	if err := Choose(Choice{Where: Online}); err != nil {
		t.Fatal(err)
	}
	if c := Current(); c.Where != Online || c.By != BySettings || Ready() {
		t.Errorf("after choosing online with no key: %+v, ready %v", c, Ready())
	}
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	if !Ready() {
		t.Error("online, with a key, is not ready")
	}
}

// The terminal's ARCHDOC_MODEL_URL decides, over the app's choice, and the app can't change it.
func TestTheEnvironmentDecidesOverTheApp(t *testing.T) {
	ownSettings(t)
	if err := Choose(Choice{Where: ThisMachine, URL: "http://localhost:1234/v1", Model: "qwen3:14b"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv(LocalURLVar, "http://localhost:11434/v1")
	t.Setenv(LocalModelVar, "gpt-oss:20b")
	if c := Current(); c.By != ByEnvironment || c.Model != "gpt-oss:20b" || c.URL != "http://localhost:11434/v1" {
		t.Errorf("with the environment set: %+v", c)
	}
	if err := Choose(Choice{Where: Online}); !errors.Is(err, ErrSetByEnvironment) {
		t.Errorf("the app changed what the environment decides: %v", err)
	}
}

// A choice that can't be one is refused, and a damaged file is the same as none.
func TestAChoiceMustBeOne(t *testing.T) {
	path := ownSettings(t)
	for _, c := range []Choice{{Where: "cloud"}, {Where: ThisMachine, Model: "qwen3:14b"}, {Where: ThisMachine, URL: "http://localhost:11434/v1"},
		{Where: Online, Provider: "deepseek"}, {Where: Online, Provider: OpenAI, Model: "gpt-6.2-astra"}, {Where: Online, Provider: Anthropic, Model: "claude-opus-5-5"}} {
		if err := Choose(c); err == nil {
			t.Errorf("Choose(%+v) was accepted", c)
		}
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c := Current(); c.Where != Online || c.By != ByDefault {
		t.Errorf("a damaged settings file: %+v", c)
	}
}

// Look finds Ollama and LM Studio on their ports, with their models — the ones archdoc measured
// first, with their notes — and whether a key is set. Nothing answering is nothing found.
func TestLookFindsTheLocalServersAndTheirModels(t *testing.T) {
	ownSettings(t)
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{
			{"name": "llama3.2:latest", "size": 2_000_000_000},
			{"name": "qwen3:14b", "size": 9_300_000_000},
			{"name": "gpt-oss:20b", "size": 13_000_000_000},
		}})
	}))
	defer ollama.Close()
	lmstudio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "qwen3-14b-mlx"}}})
	}))
	defer lmstudio.Close()
	wasO, wasL := OllamaURL, LMStudioURL
	OllamaURL, LMStudioURL = ollama.URL, lmstudio.URL
	t.Cleanup(func() { OllamaURL, LMStudioURL = wasO, wasL })
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")

	f := Look(context.Background())
	if !f.Key || len(f.Servers) != 2 {
		t.Fatalf("found: %+v", f)
	}
	o := f.Servers[0]
	if o.Kind != "ollama" || o.URL != ollama.URL+"/v1" || len(o.Models) != 3 {
		t.Fatalf("Ollama: %+v", o)
	}
	if o.Models[0].Name != "gpt-oss:20b" || o.Models[0].Note != "recommended" || o.Models[0].Bytes != 13_000_000_000 ||
		o.Models[1].Name != "qwen3:14b" || o.Models[1].Note != "for less memory" || o.Models[2].Note != "" {
		t.Errorf("Ollama's models: %+v", o.Models)
	}
	if l := f.Servers[1]; l.Kind != "lmstudio" || l.Name != "LM Studio" || len(l.Models) != 1 || l.Models[0].Name != "qwen3-14b-mlx" {
		t.Errorf("LM Studio: %+v", l)
	}

	ollama.Close()
	lmstudio.Close()
	t.Setenv("ANTHROPIC_API_KEY", "")
	if f := Look(context.Background()); f.Key || len(f.Servers) != 0 {
		t.Errorf("with nothing running: %+v", f)
	}
}
