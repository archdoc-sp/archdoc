package semantic

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// Online, AI runs on a provider's API, on the person's own key (the platform's docs/local-version.md
// §18): Anthropic's, through its SDK, or OpenAI's or Google's Gemini, through the same
// chat-completions adapter a local model's server is asked through (local.go). The key stays in the
// environment of the terminal archdoc started from, as ANTHROPIC_API_KEY always has: archdoc never
// asks for one, stores one or shows one, and reads none from a file — not its own, and never the
// documented repository's .env, whose keys are the project's own.

// ProviderVar names the provider in the environment — for CI and scripts — and decides over the
// app's choice, as ARCHDOC_MODEL_URL decides a local model.
const ProviderVar = "ARCHDOC_PROVIDER"

// The providers, by the id settings and ARCHDOC_PROVIDER use.
const (
	Anthropic = "anthropic"
	OpenAI    = "openai"
	Gemini    = "gemini"
)

// Provider is an API AI can run on, online.
type Provider struct {
	ID string `json:"id"`
	// Name is the choice's name in the app: "Online — Claude".
	Name string `json:"name"`
	// Company is whose API it is, where a request goes: "Sends … to OpenAI, on your key".
	Company string `json:"company"`
	// KeyVar is the variable its key is read from.
	KeyVar string `json:"key_var"`
	// URL is its chat-completions root; empty for Anthropic, asked through its SDK. A variable's
	// field, so a test points it at its own server.
	URL string `json:"-"`
	// Models are what archdoc asks it: the default first — what a request for Haiku goes to — then the
	// stronger one, the setting a request for Sonnet goes to. Never a provider's largest.
	Models []FoundModel `json:"models"`
	// ShowsSchema is true when the provider shows the model the schema it holds the answer to, so the
	// instructions need not repeat it. OpenAI's strict structured outputs do; whether Gemini's
	// compatible endpoint does is not yet checked, so the instructions carry the schema there, as for a
	// local model.
	ShowsSchema bool `json:"-"`
}

// notMeasured is the note on a model archdoc has not measured on its test set.
const notMeasured = "not yet measured"

// Providers are the three, in the order a key is looked for when nothing is chosen: Claude, measured
// and recommended, first. The models are the providers' current ones read from their model lists on
// 26 Nov 2026, the cheaper of each pair the default until the measurement chooses (§18.5).
var Providers = []Provider{
	{ID: Anthropic, Name: "Claude", Company: "Anthropic", KeyVar: "ANTHROPIC_API_KEY",
		Models: []FoundModel{{Name: Haiku, Note: "recommended"}, {Name: Sonnet}}},
	{ID: OpenAI, Name: "OpenAI", Company: "OpenAI", KeyVar: "OPENAI_API_KEY", URL: "https://api.openai.com/v1",
		Models: []FoundModel{{Name: "gpt-5.4-mini", Note: notMeasured}, {Name: "gpt-6.1-terra", Note: notMeasured}}, ShowsSchema: true},
	// Not GOOGLE_API_KEY: it often holds a key for other Google services, never meant for AI.
	{ID: Gemini, Name: "Gemini", Company: "Google", KeyVar: "GEMINI_API_KEY", URL: "https://generativelanguage.googleapis.com/v1beta/openai",
		Models: []FoundModel{{Name: "gemini-3.5-flash-lite", Note: notMeasured}, {Name: "gemini-3.8-flash", Note: notMeasured}}},
}

// ProviderOf is the provider with id.
func ProviderOf(id string) (Provider, bool) {
	for _, p := range Providers {
		if p.ID == id {
			return p, true
		}
	}
	return Provider{}, false
}

// HasKey says whether p's key is set in this environment. Its value is never read further here.
func (p Provider) HasKey() bool { return strings.TrimSpace(os.Getenv(p.KeyVar)) != "" }

// Keyed are the providers whose key is set in this environment, in the order of Providers.
func Keyed() []Provider {
	var out []Provider
	for _, p := range Providers {
		if p.HasKey() {
			out = append(out, p)
		}
	}
	return out
}

// firstKeyed is the provider used when none is chosen: the first whose key is set, Anthropic when none
// is — which then says its key is missing.
func firstKeyed() string {
	if k := Keyed(); len(k) > 0 {
		return k[0].ID
	}
	return Anthropic
}

// has says whether model is one archdoc asks p.
func (p Provider) has(model string) bool {
	return slices.ContainsFunc(p.Models, func(m FoundModel) bool { return m.Name == model })
}

// answering is the model p answers a request made for model with: chosen, when a model was chosen
// for it; the model itself, when it is already one of p's; otherwise by its tier — Sonnet, the
// setting, to p's stronger model, anything else to its default. Asked twice it gives the same: a
// caller may pass on what Answering already returned.
func (p Provider) answering(model, chosen string) string {
	switch {
	case chosen != "":
		return chosen
	case p.has(model):
		return model
	case p.ID == Anthropic:
		return model // Claude's own models, as the caller asked
	case model == Sonnet && len(p.Models) > 1:
		return p.Models[1].Name
	default:
		return p.Models[0].Name
	}
}

// AnsweredBy is who answers now, as a run records it: a provider's id, or "local" for a model on this
// machine.
func AnsweredBy() string {
	c := Current()
	if c.Where == ThisMachine {
		return ThisMachine
	}
	return c.Provider
}

// NotReady says why a request can't be sent now, in words a person can act on; empty when one can.
func NotReady() string {
	if Ready() {
		return ""
	}
	c := Current()
	p, ok := ProviderOf(c.Provider)
	if !ok {
		return unknownProvider(c.Provider).Error()
	}
	return fmt.Sprintf("%s isn’t set where archdoc was started, and no local model is (%s) — set one in a terminal, then run archdoc restart there",
		p.KeyVar, LocalURLVar)
}

func unknownProvider(id string) error {
	return fmt.Errorf("%s is %q: archdoc asks %s — set it to one of them, or unset it, then run archdoc restart", ProviderVar, id, providerIDs())
}
