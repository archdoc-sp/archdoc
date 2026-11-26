package semantic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Where AI runs (the platform's docs/local-version.md §14.4, §18): online — Claude, OpenAI or Gemini,
// on the person's key — or on this machine, a local model. The key stays in the environment, as
// always; archdoc never asks for it or stores it. Which provider, and a local model, need no secret, so
// they are chosen in the app and remembered here, for the machine, beside the Projects list.
// ARCHDOC_MODEL_URL and ARCHDOC_MODEL, then ARCHDOC_PROVIDER, when set, decide instead, and the app
// says so.

// SettingsFile is where the choice is remembered. A variable, so a test keeps it out of the user's
// own folder.
var SettingsFile = func() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "archdoc", "settings.json"), nil
}

// Where AI runs, and who decided.
const (
	Online      = "online"
	ThisMachine = "local"

	ByDefault     = "default"     // nothing chosen: online
	BySettings    = "settings"    // chosen in the app
	ByEnvironment = "environment" // ARCHDOC_MODEL_URL or ARCHDOC_PROVIDER, in the terminal archdoc started from
)

// Choice is where AI runs now.
type Choice struct {
	Where string `json:"where"` // Online or ThisMachine
	// Provider is whose API answers online: Anthropic, OpenAI or Gemini.
	Provider string `json:"provider,omitempty"`
	// URL and Model are the local model's server and name, on this machine. Online, Model is the model
	// chosen for the provider, or empty for archdoc's own choice of its models.
	URL   string `json:"url,omitempty"`
	Model string `json:"model,omitempty"`
	// By is who decided: ByDefault, BySettings or ByEnvironment. The environment's choice can't be
	// changed in the app; Var names the variable that made it.
	By  string `json:"by"`
	Var string `json:"var,omitempty"`
}

type settings struct {
	AI struct {
		Where    string `json:"where,omitempty"`
		Provider string `json:"provider,omitempty"`
		URL      string `json:"url,omitempty"`
		Model    string `json:"model,omitempty"`
	} `json:"ai"`
}

var settingsMu sync.Mutex

func readSettings() settings {
	var s settings
	path, err := SettingsFile()
	if err != nil {
		return s
	}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &s) // a damaged file is the same as none: online
	}
	return s
}

// Current is where AI runs now: the environment first — a local model, then a provider — then what
// was chosen in the app, then online with the first provider whose key is set. A provider chosen in
// the app stays chosen when its key goes: Ready says so, rather than sending to another.
func Current() Choice {
	if url := strings.TrimRight(strings.TrimSpace(os.Getenv(LocalURLVar)), "/"); url != "" {
		return Choice{Where: ThisMachine, URL: url, Model: strings.TrimSpace(os.Getenv(LocalModelVar)), By: ByEnvironment, Var: LocalURLVar}
	}
	if id := strings.ToLower(strings.TrimSpace(os.Getenv(ProviderVar))); id != "" {
		return Choice{Where: Online, Provider: id, By: ByEnvironment, Var: ProviderVar}
	}
	settingsMu.Lock()
	s := readSettings()
	settingsMu.Unlock()
	if s.AI.Where == ThisMachine && s.AI.URL != "" {
		return Choice{Where: ThisMachine, URL: strings.TrimRight(s.AI.URL, "/"), Model: s.AI.Model, By: BySettings}
	}
	if s.AI.Where == Online {
		if p, ok := ProviderOf(s.AI.Provider); ok {
			c := Choice{Where: Online, Provider: p.ID, By: BySettings}
			if p.has(s.AI.Model) {
				c.Model = s.AI.Model
			}
			return c
		}
		return Choice{Where: Online, Provider: firstKeyed(), By: BySettings}
	}
	return Choice{Where: Online, Provider: firstKeyed(), By: ByDefault}
}

// ErrSetByEnvironment is a choice the environment has already made.
var ErrSetByEnvironment = errors.New(LocalURLVar + " is set in the terminal archdoc started from, and decides where AI runs — unset it there, then run archdoc restart")

// setBy is ErrSetByEnvironment, naming the variable that decided.
type setBy string

func (v setBy) Error() string {
	return string(v) + " is set in the terminal archdoc started from, and decides where AI runs — unset it there, then run archdoc restart"
}

func (v setBy) Is(target error) bool { return target == ErrSetByEnvironment }

// Choose remembers where AI runs, for this machine. Online, Provider is whose API answers — empty for
// the first whose key is set — and Model one of its models, or empty for archdoc's own choice; on this
// machine, URL and Model are the local model's, and needed.
func Choose(c Choice) error {
	if now := Current(); now.By == ByEnvironment {
		return setBy(now.Var)
	}
	var s settings
	switch c.Where {
	case Online:
		s.AI.Where = Online
		if c.Provider != "" {
			p, ok := ProviderOf(c.Provider)
			if !ok {
				return fmt.Errorf("AI runs online with %s, not %q", providerIDs(), c.Provider)
			}
			model := strings.TrimSpace(c.Model)
			if model != "" && !p.has(model) {
				return fmt.Errorf("archdoc asks %s %s, not %q", p.Name, modelNames(p), model)
			}
			s.AI.Provider, s.AI.Model = p.ID, model
		}
	case ThisMachine:
		url, model := strings.TrimRight(strings.TrimSpace(c.URL), "/"), strings.TrimSpace(c.Model)
		if url == "" || model == "" {
			return errors.New("a model on this machine needs its server's address and its name")
		}
		s.AI.Where, s.AI.URL, s.AI.Model = ThisMachine, url, model
	default:
		return fmt.Errorf("AI runs %q or %q, not %q", Online, ThisMachine, c.Where)
	}
	path, err := SettingsFile()
	if err != nil {
		return err
	}
	settingsMu.Lock()
	defer settingsMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func providerIDs() string {
	ids := make([]string, len(Providers))
	for i, p := range Providers {
		ids[i] = p.ID
	}
	return strings.Join(ids, ", ")
}

func modelNames(p Provider) string {
	names := make([]string, len(p.Models))
	for i, m := range p.Models {
		names[i] = m.Name
	}
	return strings.Join(names, " or ")
}

// Found is what this machine has for AI: each provider, with whether its key is set where archdoc
// started — never the key — and the local model servers answering on their usual ports, with their
// models.
type Found struct {
	// Key is whether Anthropic's key is set: what the app read before there were providers.
	Key       bool            `json:"key"`
	Providers []FoundProvider `json:"providers"`
	Servers   []FoundServer   `json:"servers"`
}

// FoundProvider is a provider as this machine has it.
type FoundProvider struct {
	Provider
	Key bool `json:"key"` // its key is set where archdoc started
}

// FoundServer is one local model server and the models it has.
type FoundServer struct {
	Kind   string       `json:"kind"` // "ollama" or "lmstudio"
	Name   string       `json:"name"` // "Ollama", "LM Studio"
	URL    string       `json:"url"`  // what a Choice's URL is set to
	Models []FoundModel `json:"models"`
}

// FoundModel is one model a server has, with its size where the server says it, and what archdoc
// knows about it.
type FoundModel struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes,omitempty"`
	// Note is archdoc's own word on it, from what was measured: "recommended", "for less memory".
	Note string `json:"note,omitempty"`
}

// Recommended are the local models archdoc measured (the platform's
// docs/experiments/2026-11-24-local-models/), in the order to suggest them.
var Recommended = []FoundModel{
	{Name: "gpt-oss:20b", Note: "recommended"},
	{Name: "qwen3:14b", Note: "for less memory"},
}

// Where a look goes: the usual addresses of Ollama and LM Studio. Variables, so a test points them at
// its own servers.
var (
	OllamaURL   = "http://localhost:11434"
	LMStudioURL = "http://localhost:1234"
)

// Look finds what this machine has for AI. It reads which keys are set, and asks only the two servers
// on this machine which models they have: it carries nothing from any repository and asks no
// provider anything, so it is not a run and the run log does not hold it. Each server has a second to
// answer.
func Look(ctx context.Context) Found {
	f := Found{Providers: []FoundProvider{}}
	for _, p := range Providers {
		f.Providers = append(f.Providers, FoundProvider{Provider: p, Key: p.HasKey()})
		if p.ID == Anthropic {
			f.Key = p.HasKey()
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	var (
		wg      sync.WaitGroup
		ollama  *FoundServer
		lmstudo *FoundServer
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		var tags struct {
			Models []struct {
				Name string `json:"name"`
				Size int64  `json:"size"`
			} `json:"models"`
		}
		if getJSON(ctx, "GET", OllamaURL+"/api/tags", nil, &tags) != nil {
			return
		}
		s := FoundServer{Kind: "ollama", Name: "Ollama", URL: OllamaURL + "/v1", Models: []FoundModel{}}
		for _, m := range tags.Models {
			s.Models = append(s.Models, FoundModel{Name: m.Name, Bytes: m.Size})
		}
		ollama = &s
	}()
	go func() {
		defer wg.Done()
		var list struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if getJSON(ctx, "GET", LMStudioURL+"/v1/models", nil, &list) != nil {
			return
		}
		s := FoundServer{Kind: "lmstudio", Name: "LM Studio", URL: LMStudioURL + "/v1", Models: []FoundModel{}}
		for _, m := range list.Data {
			s.Models = append(s.Models, FoundModel{Name: m.ID})
		}
		lmstudo = &s
	}()
	wg.Wait()

	for _, s := range []*FoundServer{ollama, lmstudo} {
		if s == nil {
			continue
		}
		s.Models = ranked(s.Models)
		f.Servers = append(f.Servers, *s)
	}
	if f.Servers == nil {
		f.Servers = []FoundServer{}
	}
	return f
}

// ranked puts the models archdoc recommends first, in their order, each with its note; the rest
// follow by name. A model's name matches with or without Ollama's ":latest".
func ranked(models []FoundModel) []FoundModel {
	rank := func(name string) int {
		name = strings.TrimSuffix(name, ":latest")
		for i, r := range Recommended {
			if name == r.Name {
				return i
			}
		}
		return len(Recommended)
	}
	for i := range models {
		if r := rank(models[i].Name); r < len(Recommended) {
			models[i].Note = Recommended[r].Note
		}
	}
	sort.SliceStable(models, func(i, j int) bool {
		ri, rj := rank(models[i].Name), rank(models[j].Name)
		if ri != rj {
			return ri < rj
		}
		return models[i].Name < models[j].Name
	})
	return models
}
