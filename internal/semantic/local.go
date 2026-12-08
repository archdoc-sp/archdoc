package semantic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

// A local model answers in Claude's place when ARCHDOC_MODEL_URL names a server on this machine (or
// any machine) that speaks the OpenAI chat-completions API — Ollama, LM Studio, llama.cpp's server,
// vLLM — and ARCHDOC_MODEL names the model it should run:
//
//	ARCHDOC_MODEL_URL=http://localhost:11434/v1
//	ARCHDOC_MODEL=gpt-oss:20b
//
// Every request then goes there, whatever model a caller asked for: labels, explanations, the
// system's interpretation, Ask and the plan check. Nothing else changes. The same schema constrains
// the answer, the same validator and citation checks stand between it and the documentation, and
// the same Recorder writes down every byte sent, so What was sent to AI says where it went.
const (
	LocalURLVar   = "ARCHDOC_MODEL_URL"
	LocalModelVar = "ARCHDOC_MODEL"
)

// LocalModel is the local model requests go to, and its server's address; ok is false when AI runs
// online and requests go to the Anthropic API. The environment decides first, then the app's choice
// (Current).
func LocalModel() (model, url string, ok bool) {
	c := Current()
	if c.Where != ThisMachine {
		return "", "", false
	}
	return c.Model, c.URL, true
}

// Ready says whether a request could be sent at all: a local model is chosen, or AI runs online with a
// provider whose key is set.
func Ready() bool {
	if _, _, ok := LocalModel(); ok {
		return true
	}
	p, ok := ProviderOf(Current().Provider)
	return ok && p.HasKey()
}

// Answering is the model that answers a request made for model: the local one when one is set;
// online, the provider's (Provider.answering). A run reports, logs and prices what Answering returns,
// so a run log never says Claude wrote what another model did.
func Answering(model string) string {
	c := Current()
	if c.Where == ThisMachine {
		return c.Model
	}
	if p, ok := ProviderOf(c.Provider); ok {
		return p.answering(model, c.Model)
	}
	return model
}

// New is the client a request for model goes through: the local model when one is set; online, the
// provider's — Anthropic's SDK, or the chat-completions adapter for OpenAI and Gemini. effort is told to
// a provider; a local server is not told it.
func New(model string, schema map[string]any, maxTokens int64, effort string, rec *Recorder) Completer {
	c := Current()
	if c.Where == ThisMachine {
		return Local(c.URL, c.Model, schema, maxTokens, rec)
	}
	p, ok := ProviderOf(c.Provider)
	if !ok {
		err := unknownProvider(c.Provider)
		return func(context.Context, string, []Turn) (Reply, error) { return Reply{}, err }
	}
	model = p.answering(model, c.Model)
	if p.ID == Anthropic {
		return ClaudeWith(model, schema, maxTokens, effort, rec)
	}
	return Hosted(p, model, schema, maxTokens, effort, rec)
}

// Local returns a Completer backed by a local model's server at url (its /v1 root). Ollama is asked
// through its own API, which takes the context window a request needs; any other server through the
// OpenAI chat-completions API. Either way the answer is held to schema by the server's own
// constrained decoding — Ollama's format, or response_format json_schema, which LM Studio, llama.cpp
// and vLLM apply — and a server that ignores it still has its answer parsed and checked like any
// other, and turned back when it is not in the agreed shape.
func Local(url, model string, schema map[string]any, maxTokens int64, rec *Recorder) Completer {
	return chat(url, model, nil, schema, maxTokens, "", rec)
}

// Hosted returns a Completer backed by a provider's chat-completions API — OpenAI's, or Gemini's
// OpenAI-compatible one — on the key in the provider's variable, read when a request is sent and never
// kept. It is the local adapter, asked as a provider: no look at the server, the answer's cap as
// max_completion_tokens (OpenAI's newer models refuse max_tokens, and Gemini takes either), the effort
// as reasoning_effort, the schema held strictly, and errors in the provider's name.
func Hosted(p Provider, model string, schema map[string]any, maxTokens int64, effort string, rec *Recorder) Completer {
	return chat(p.URL, model, &p, schema, maxTokens, effort, rec)
}

// chat is the chat-completions client: a server of the person's own when p is nil — Ollama, LM
// Studio, any other — or p's API.
func chat(url, model string, p *Provider, schema map[string]any, maxTokens int64, effort string, rec *Recorder) Completer {
	var transport http.RoundTripper = http.DefaultTransport
	if rec != nil {
		transport = rec.Transport(transport)
	}
	// No timeout of its own: a local model on a laptop can take minutes over a large prompt, and
	// the caller's context is what stops a run.
	client := &http.Client{Transport: transport}
	srv := &server{url: url, root: strings.TrimSuffix(url, "/v1")}

	return func(ctx context.Context, system string, turns []Turn) (Reply, error) {
		var key string
		if p != nil {
			// Read now, from where archdoc started: a key is never kept, and one that is missing is said
			// before anything is sent.
			if key = strings.TrimSpace(os.Getenv(p.KeyVar)); key == "" {
				return Reply{}, fmt.Errorf("%s isn’t set where archdoc was started — set it in a terminal, then run archdoc restart there. Nothing was sent", p.KeyVar)
			}
		} else {
			if model == "" {
				return Reply{}, fmt.Errorf("%s is set but %s isn't — name the model to run, e.g. %s=gpt-oss:20b",
					LocalURLVar, LocalModelVar, LocalModelVar)
			}
			// A provider is never looked at: the look would be a request outside any run's log.
			srv.look(ctx, model)
			// LM Studio and Ollama need no key; a server behind one (vLLM, a proxy) reads it from here.
			key = strings.TrimSpace(os.Getenv("ARCHDOC_MODEL_KEY"))
		}

		// A local server holds the answer to the schema but does not show it to the model, which then
		// cannot tell one string field from another: what each field is for is said in the instructions —
		// for a provider too, unless it shows the model the schema itself.
		instructions := system
		if p == nil || !p.ShowsSchema {
			instructions = withSchema(system, schema)
		}
		msgs := []chatMessage{{Role: "system", Content: instructions}}
		sent := len(system)
		for _, t := range turns {
			msgs = append(msgs, chatMessage{Role: t.Role, Content: t.Text})
			sent += len(t.Text)
		}

		// Ollama is told the context window each request needs, so nobody has to start it with a
		// larger one: its default on a laptop is a few thousand tokens, and it cuts a longer prompt
		// without a word. Any other server is asked in the OpenAI way, and keeps its own window.
		var body any
		endpoint := url + "/chat/completions"
		window := int64(0)
		held := responseFormat{Type: "json_schema", JSONSchema: namedSchema{Name: "answer", Strict: true, Schema: schema}}
		switch {
		case p != nil:
			body = chatRequest{Model: model, Messages: msgs, MaxCompletionTokens: maxTokens, ReasoningEffort: effort, ResponseFormat: held}
		case srv.ollama:
			endpoint = srv.root + "/api/chat"
			window = contextWindow(int64(sent), maxTokens, srv.max)
			body = ollamaRequest{Model: model, Messages: msgs, Stream: false, Format: schema,
				Options: ollamaOptions{NumCtx: window, NumPredict: maxTokens, Temperature: localTemperature}}
		default:
			t := localTemperature
			body = chatRequest{Model: model, Messages: msgs, MaxTokens: maxTokens, Temperature: &t, ResponseFormat: held}
		}
		b, err := json.Marshal(body)
		if err != nil {
			return Reply{}, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
		if err != nil {
			return Reply{}, fmt.Errorf("%s is not an address: %w", LocalURLVar, err)
		}
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}

		resp, err := client.Do(req)
		if err != nil {
			if p != nil {
				return Reply{}, fmt.Errorf("could not reach %s at %s: %w", p.Company, url, err)
			}
			if errors.Is(err, syscall.ECONNREFUSED) {
				return Reply{}, fmt.Errorf("nothing answered at %s — start the local model's server (ollama serve, or LM Studio's server) and try again", url)
			}
			return Reply{}, fmt.Errorf("could not reach the local model at %s: %w", url, err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return Reply{}, fmt.Errorf("the answer from %s was cut off: %w", who(p, url), err)
		}
		if resp.StatusCode != http.StatusOK {
			if p != nil {
				return Reply{}, providerError(resp.StatusCode, raw, *p, model)
			}
			return Reply{}, localError(resp.StatusCode, raw, url, model)
		}

		var a localAnswer
		if srv.ollama {
			a, err = readOllama(raw)
		} else {
			a, err = readOpenAI(raw)
		}
		if err != nil {
			return Reply{}, fmt.Errorf("%s did not answer as expected: %w", who(p, url), err)
		}

		// A server whose context window is smaller than the prompt cuts it and answers anyway —
		// Ollama does, with no error. A token is a few bytes of this JSON at most: a prompt that was
		// read as far fewer tokens than that was not read whole, and its answer is not one. A provider
		// refuses a prompt longer than its window instead.
		if p == nil && a.in > 0 && int64(sent)/a.in > maxBytesPerToken {
			if srv.ollama {
				return Reply{}, fmt.Errorf("the local model read %d tokens of a request of about %d: the request is longer "+
					"than %s can hold (%d tokens). Choose a model with a larger context window", a.in, int64(sent)/3, model, window)
			}
			return Reply{}, fmt.Errorf("the local model read %d tokens of a request of about %d: its context window cut "+
				"the request. Give it a larger one (LM Studio: the model's context length) and try again", a.in, int64(sent)/3)
		}
		if a.refused {
			return Reply{Refused: true, InputTokens: a.in, OutputTokens: a.out}, nil
		}
		return Reply{Text: withoutThinking(a.text), Stop: stopReason(a.stop), InputTokens: a.in, OutputTokens: a.out}, nil
	}
}

// who is where an answer came from, in an error: the provider, or the server's address.
func who(p *Provider, url string) string {
	if p != nil {
		return p.Company
	}
	return "the server at " + url
}

// server is what one local server turned out to be, looked at once, on the first request.
type server struct {
	url, root string
	once      sync.Once
	ollama    bool
	max       int64 // the model's own context length, when Ollama says it; 0 when unknown
}

// look asks the server, once, whether it is Ollama, and how much the model can hold. The look carries
// nothing from the repository; it is not a run, and the run log does not hold it.
func (s *server) look(ctx context.Context, model string) {
	s.once.Do(func() {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		var v struct {
			Version string `json:"version"`
		}
		if getJSON(ctx, http.MethodGet, s.root+"/api/version", nil, &v) != nil || v.Version == "" {
			return
		}
		s.ollama = true
		var show struct {
			ModelInfo map[string]any `json:"model_info"`
		}
		if getJSON(ctx, http.MethodPost, s.root+"/api/show", map[string]string{"model": model}, &show) == nil {
			for k, val := range show.ModelInfo {
				if n, ok := val.(float64); ok && strings.HasSuffix(k, ".context_length") && !strings.Contains(k, "original") {
					s.max = int64(n)
				}
			}
		}
	})
}

// getJSON sends one small request outside any run's log and decodes its answer.
func getJSON(ctx context.Context, method, url string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// contextWindow is the window a request needs — its prompt at about three bytes a token, and its
// answer — rounded up to a power of two from 8,192, so that a run's requests mostly share one size
// and Ollama does not reload the model between them; never more than the model holds.
func contextWindow(promptBytes, answerTokens, max int64) int64 {
	need := promptBytes/3 + answerTokens
	w := int64(8192)
	for w < need {
		w *= 2
	}
	if max > 0 && w > max {
		w = max
	}
	return w
}

// localAnswer is one answer, whichever API it came back in.
type localAnswer struct {
	text, stop string
	refused    bool
	in, out    int64
}

func readOpenAI(raw []byte) (localAnswer, error) {
	var r chatResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return localAnswer{}, err
	}
	a := localAnswer{in: r.Usage.PromptTokens, out: r.Usage.CompletionTokens}
	// Gemini's compatible endpoint leaves its thinking out of completion_tokens, counts it in
	// total_tokens, and bills it as output: what the total holds beyond the prompt is what was written.
	// OpenAI's total is the two added, its completion already holding the reasoning.
	if t := r.Usage.TotalTokens - r.Usage.PromptTokens; t > a.out {
		a.out = t
	}
	if len(r.Choices) > 0 {
		c := r.Choices[0]
		a.text, a.stop = c.Message.Content, c.FinishReason
		a.refused = c.Message.Refusal != "" || c.FinishReason == "content_filter"
	}
	return a, nil
}

func readOllama(raw []byte) (localAnswer, error) {
	var r struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		DoneReason      string `json:"done_reason"`
		PromptEvalCount int64  `json:"prompt_eval_count"`
		EvalCount       int64  `json:"eval_count"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return localAnswer{}, err
	}
	// Ollama keeps a thinking model's reasoning in message.thinking, apart from the answer.
	return localAnswer{text: r.Message.Content, stop: r.DoneReason, in: r.PromptEvalCount, out: r.EvalCount}, nil
}

type ollamaRequest struct {
	Model    string         `json:"model"`
	Messages []chatMessage  `json:"messages"`
	Stream   bool           `json:"stream"`
	Format   map[string]any `json:"format"`
	Options  ollamaOptions  `json:"options"`
}

type ollamaOptions struct {
	NumCtx      int64   `json:"num_ctx"`
	NumPredict  int64   `json:"num_predict"`
	Temperature float64 `json:"temperature"`
}

// localTemperature is what a model on this machine is asked to sample at: lower than the servers'
// usual default of about 0.8, for steadier answers — gpt-oss's groupings of one repository varied
// from 17 to 44 features between runs. A provider is not told one: it keeps its own.
const localTemperature = 0.3

// maxBytesPerToken is more bytes than any tokenizer packs into one token of a JSON prompt; real ones
// average three or four.
const maxBytesPerToken = 10

type chatRequest struct {
	Model               string         `json:"model"`
	Messages            []chatMessage  `json:"messages"`
	MaxTokens           int64          `json:"max_tokens,omitempty"`
	MaxCompletionTokens int64          `json:"max_completion_tokens,omitempty"`
	Temperature         *float64       `json:"temperature,omitempty"`
	ReasoningEffort     string         `json:"reasoning_effort,omitempty"`
	ResponseFormat      responseFormat `json:"response_format"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type       string      `json:"type"`
	JSONSchema namedSchema `json:"json_schema"`
}

type namedSchema struct {
	Name   string         `json:"name"`
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
			Refusal string `json:"refusal"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
		TotalTokens      int64 `json:"total_tokens"`
	} `json:"usage"`
}

// stopReason says why a local model stopped in the words the rest of the package reads Claude's in.
func stopReason(finish string) string {
	switch finish {
	case "stop":
		return "end_turn"
	case "length":
		return "max_tokens"
	}
	return finish
}

// withoutThinking drops the reasoning a thinking model (Qwen3, DeepSeek R1) may write before its
// answer, in <think> tags, where a server leaves it in the content.
func withoutThinking(text string) string {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "<think>") {
		return text
	}
	if end := strings.Index(t, "</think>"); end >= 0 {
		return strings.TrimSpace(t[end+len("</think>"):])
	}
	return "" // thinking that never ended: no answer came
}

// localError turns a server's refusal into something a person can act on.
func localError(status int, raw []byte, url, model string) error {
	msg := errorMessage(raw)
	if status == http.StatusNotFound && strings.Contains(strings.ToLower(msg), "model") {
		return fmt.Errorf("the server at %s has no model %q — download it first (Ollama: ollama pull %s), or set %s to one it has",
			url, model, model, LocalModelVar)
	}
	return fmt.Errorf("the local model at %s answered %d: %s", url, status, msg)
}

// providerError turns a provider's refusal into something a person can act on, in its name. A refused
// key's own message is left out: OpenAI's repeats part of the key.
func providerError(status int, raw []byte, p Provider, model string) error {
	msg := errorMessage(raw)
	lower := strings.ToLower(msg)
	switch {
	// Gemini answers a key it does not know with 400, "API key not valid".
	case status == http.StatusUnauthorized || status == http.StatusForbidden || (status == http.StatusBadRequest && strings.Contains(lower, "api key")):
		return fmt.Errorf("%s refused the key — check %s, then run archdoc restart in the terminal where it is set. This try cost nothing", p.Company, p.KeyVar)
	case status == http.StatusNotFound && strings.Contains(lower, "model"):
		return fmt.Errorf("%s has no model %q this key may use: %s", p.Company, model, msg)
	case status == http.StatusTooManyRequests:
		return fmt.Errorf("rate limited by %s, or this key is out of quota — try again shortly: %s", p.Company, msg)
	}
	return fmt.Errorf("%s answered %d: %s", p.Company, status, msg)
}

// errorMessage is what a server said went wrong: an OpenAI-style error's message, the first of a list
// of them — Gemini's compatible endpoint sends a list — or the body itself, cut short.
func errorMessage(raw []byte) string {
	type wrapped struct {
		Error any `json:"error"`
	}
	msg := strings.TrimSpace(string(raw))
	var one wrapped
	var list []wrapped
	switch {
	case json.Unmarshal(raw, &one) == nil && one.Error != nil:
		msg = messageOf(one.Error, msg)
	case json.Unmarshal(raw, &list) == nil && len(list) > 0 && list[0].Error != nil:
		msg = messageOf(list[0].Error, msg)
	}
	if len(msg) > 300 {
		msg = msg[:300] + "…"
	}
	return msg
}

func messageOf(e any, otherwise string) string {
	switch v := e.(type) {
	case string:
		return v
	case map[string]any:
		if m, ok := v["message"].(string); ok {
			return m
		}
	}
	return otherwise
}

// Destination says, in words a person reads before agreeing, where a request goes and on whose
// account: what the app's "Sends … to" sentence ends with.
func Destination() string {
	c := Current()
	if c.Where == ThisMachine {
		return fmt.Sprintf("the local model %s at %s", c.Model, c.URL)
	}
	if p, ok := ProviderOf(c.Provider); ok {
		return p.Company + ", on your key"
	}
	return "nowhere: " + unknownProvider(c.Provider).Error()
}

// withSchema adds the answer's JSON schema to the instructions a local model reads, with what each field
// is for: Ollama's and the OpenAI-style servers' structured outputs constrain the answer to the schema,
// but the model never sees it.
func withSchema(system string, schema map[string]any) string {
	b, err := json.Marshal(schema)
	if err != nil || len(schema) == 0 {
		return system
	}
	return system + "\n\nAnswer with JSON only, matching this schema — each field's description says what goes in it:\n" + string(b)
}
