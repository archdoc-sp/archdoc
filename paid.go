package archdoc

import (
	"errors"

	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// The runs that send anything anywhere — label, explain and interpret. Each says what it will send and
// what that should cost before sending, through the caller's Consent, built by the same functions
// the real requests are, so what is shown is what would go.

// Consent decides whether a paid run goes ahead. It is given what would be sent and what that
// should cost; it returns nil to send, ErrStopped to stop with nothing sent or written, or any
// other error to fail. The command asks at a terminal, or takes --yes; a caller with no one to ask
// should refuse. A nil Consent refuses.
type Consent func(Request) error

// Request is what a paid run is about to send.
type Request struct {
	// What is the run: "label" or "explain".
	What string
	// Model is the model the requests go to.
	Model string
	// Sends says, in words, what the requests carry.
	Sends string
	// Plans are the requests, as they would be sent.
	Plans []Plan
	// Bytes is their size in all.
	Bytes int
	// Estimate is what they should cost in US dollars, from their size; EstimateKnown is false when
	// this model's price is unknown.
	Estimate      float64
	EstimateKnown bool
}

// errNoConsent is a paid run with no Consent to ask.
var errNoConsent = errors.New("not sent: nothing agreed to sending")

const (
	labelSends   = "names, kinds, technologies and relationships of the containers — no path, no code"
	explainSends = "each component's name, file paths, counts and the code's own route summaries — no code"
)

// What a request costs is its tokens; before it is sent, only its size is known. Measured on
// Immich's eleven runs: a request carries about 2.5 bytes per input token (run 11: 270,139 bytes,
// 107,916 tokens); an explanation's answer is about 250 tokens (22,358 over 91 requests); a label
// run answers about one token for every five bytes it was sent (run 10: 1,290 for 7,055).
const (
	bytesPerToken = 2.5
	explainAnswer = 250
)

func labelAnswer(p semantic.Planned) int64 { return int64(p.Bytes()) / 5 }

// LabelModel is the model a label run asks unless told otherwise.
const LabelModel = semantic.Model

// ask puts a run's requests to the Consent.
func (c Consent) ask(what, model, sends string, plans []Plan, answerTokens int64) error {
	bytes := 0
	for _, p := range plans {
		bytes += p.Bytes()
	}
	usd, known := estimate(model, plans, answerTokens)
	if c == nil {
		return errNoConsent
	}
	return c(Request{What: what, Model: model, Sends: sends, Plans: plans, Bytes: bytes, Estimate: usd, EstimateKnown: known})
}

// CanAsk says whether a paid run could send anything from this environment: the key of the provider
// AI runs on is set — Anthropic's, OpenAI's or Gemini's — or a local model is (LocalModel).
func CanAsk() bool { return semantic.Ready() }

// AIKey is a provider's key as this environment has it: whose, and the variable it is read from —
// never its value.
type AIKey struct {
	Provider string // its name: "Claude", "OpenAI", "Gemini"
	Var      string // "ANTHROPIC_API_KEY"
}

// AIKeys are the providers whose key is set in this environment, in archdoc's order: Claude, OpenAI,
// Gemini. archdoc reads a key from the terminal it started in, never from a file.
func AIKeys() []AIKey {
	var out []AIKey
	for _, p := range semantic.Keyed() {
		out = append(out, AIKey{Provider: p.Name, Var: p.KeyVar})
	}
	return out
}

// LocalModel is the model that answers every request in Claude's place, and its server's address,
// when ARCHDOC_MODEL_URL and ARCHDOC_MODEL name one: Ollama, LM Studio or any server speaking the
// OpenAI chat-completions API. A local model's runs cost nothing, and its requests are logged like
// any other.
func LocalModel() (model, url string, ok bool) { return semantic.LocalModel() }

// estimate prices each planned request on its own, its share of the answer with it: a model whose
// price changes past a long prompt charges by the request, never by the run's total.
func estimate(model string, plans []Plan, answerTokens int64) (float64, bool) {
	if len(plans) == 0 {
		return 0, true
	}
	total, known := 0.0, true
	for _, p := range plans {
		usd, k := semantic.Cost(model, int64(float64(p.Bytes())/bytesPerToken), answerTokens/int64(len(plans)))
		total += usd
		known = known && k
	}
	return total, known
}
