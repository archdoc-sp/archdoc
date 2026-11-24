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
// the same Recorder writes down every byte sent, so What left this machine says where it went.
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

// Ready says whether a request could be sent at all: a local model is chosen, or AI runs online and
// an Anthropic key is set.
func Ready() bool {
	if _, _, ok := LocalModel(); ok {
		return true
	}
	return strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")) != ""
}

// Answering is the model that answers a request made for model: the local one when one is set. A
// run reports, logs and prices what Answering returns, so a run log never says Claude wrote what a
// local model did.
func Answering(model string) string {
	if local, _, ok := LocalModel(); ok {
		return local
	}
	return model
}

// New is the client a request for model goes through: the local model when one is set, the
// Anthropic API otherwise. effort is Claude's alone; a local server is not told it.
func New(model string, schema map[string]any, maxTokens int64, effort string, rec *Recorder) Completer {
	if local, url, ok := LocalModel(); ok {
		return Local(url, local, schema, maxTokens, rec)
	}
	return ClaudeWith(model, schema, maxTokens, effort, rec)
}

// Local returns a Completer backed by a local model's server at url (its /v1 root). Ollama is asked
// through its own API, which takes the context window a request needs; any other server through the
// OpenAI chat-completions API. Either way the answer is held to schema by the server's own
// constrained decoding — Ollama's format, or response_format json_schema, which LM Studio, llama.cpp
// and vLLM apply — and a server that ignores it still has its answer parsed and checked like any
// other, and turned back when it is not in the agreed shape.
func Local(url, model string, schema map[string]any, maxTokens int64, rec *Recorder) Completer {
	var transport http.RoundTripper = http.DefaultTransport
	if rec != nil {
		transport = rec.Transport(transport)
	}
	// No timeout of its own: a local model on a laptop can take minutes over a large prompt, and
	// the caller's context is what stops a run.
	client := &http.Client{Transport: transport}
	srv := &server{url: url, root: strings.TrimSuffix(url, "/v1")}

	return func(ctx context.Context, system string, turns []Turn) (Reply, error) {
		if model == "" {
			return Reply{}, fmt.Errorf("%s is set but %s isn't — name the model to run, e.g. %s=gpt-oss:20b",
				LocalURLVar, LocalModelVar, LocalModelVar)
		}
		srv.look(ctx, model)

		// A local server holds the answer to the schema but does not show it to the model, which then
		// cannot tell one string field from another: what each field is for is said in the instructions.
		msgs := []chatMessage{{Role: "system", Content: withSchema(system, schema)}}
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
		if srv.ollama {
			endpoint = srv.root + "/api/chat"
			window = contextWindow(int64(sent), maxTokens, srv.max)
			body = ollamaRequest{Model: model, Messages: msgs, Stream: false, Format: schema,
				Options: ollamaOptions{NumCtx: window, NumPredict: maxTokens}}
		} else {
			body = chatRequest{Model: model, Messages: msgs, MaxTokens: maxTokens,
				ResponseFormat: responseFormat{Type: "json_schema", JSONSchema: namedSchema{Name: "answer", Strict: true, Schema: schema}}}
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
		// LM Studio and Ollama need no key; a server behind one (vLLM, a proxy) reads it from here.
		if key := strings.TrimSpace(os.Getenv("ARCHDOC_MODEL_KEY")); key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}

		resp, err := client.Do(req)
		if err != nil {
			if errors.Is(err, syscall.ECONNREFUSED) {
				return Reply{}, fmt.Errorf("nothing answered at %s — start the local model's server (ollama serve, or LM Studio's server) and try again", url)
			}
			return Reply{}, fmt.Errorf("could not reach the local model at %s: %w", url, err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return Reply{}, fmt.Errorf("the local model's answer was cut off: %w", err)
		}
		if resp.StatusCode != http.StatusOK {
			return Reply{}, localError(resp.StatusCode, raw, url, model)
		}

		var a localAnswer
		if srv.ollama {
			a, err = readOllama(raw)
		} else {
			a, err = readOpenAI(raw)
		}
		if err != nil {
			return Reply{}, fmt.Errorf("the server at %s did not answer as expected: %w", url, err)
		}

		// A server whose context window is smaller than the prompt cuts it and answers anyway —
		// Ollama does, with no error. A token is a few bytes of this JSON at most: a prompt that was
		// read as far fewer tokens than that was not read whole, and its answer is not one.
		if a.in > 0 && int64(sent)/a.in > maxBytesPerToken {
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
	if len(r.Choices) > 0 {
		c := r.Choices[0]
		a.text, a.stop, a.refused = c.Message.Content, c.FinishReason, c.Message.Refusal != ""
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
	NumCtx     int64 `json:"num_ctx"`
	NumPredict int64 `json:"num_predict"`
}

// maxBytesPerToken is more bytes than any tokenizer packs into one token of a JSON prompt; real ones
// average three or four.
const maxBytesPerToken = 10

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	MaxTokens      int64          `json:"max_tokens"`
	ResponseFormat responseFormat `json:"response_format"`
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
	var e struct {
		Error any `json:"error"`
	}
	msg := strings.TrimSpace(string(raw))
	if json.Unmarshal(raw, &e) == nil && e.Error != nil {
		switch v := e.Error.(type) {
		case string:
			msg = v
		case map[string]any:
			if m, ok := v["message"].(string); ok {
				msg = m
			}
		}
	}
	if len(msg) > 300 {
		msg = msg[:300] + "…"
	}
	if status == http.StatusNotFound && strings.Contains(strings.ToLower(msg), "model") {
		return fmt.Errorf("the server at %s has no model %q — download it first (Ollama: ollama pull %s), or set %s to one it has",
			url, model, model, LocalModelVar)
	}
	return fmt.Errorf("the local model at %s answered %d: %s", url, status, msg)
}

// Destination says, in words a person reads before agreeing, where a request goes and on whose
// account: what the app's "Sends … to" sentence ends with.
func Destination() string {
	if model, url, ok := LocalModel(); ok {
		return fmt.Sprintf("the local model %s at %s", model, url)
	}
	return "Anthropic, on your key"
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
