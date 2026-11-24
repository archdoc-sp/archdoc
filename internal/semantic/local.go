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
	"syscall"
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

// LocalModel is the local model requests go to, and its server's address; ok is false when no
// local model is set and requests go to the Anthropic API.
func LocalModel() (model, url string, ok bool) {
	url = strings.TrimRight(strings.TrimSpace(os.Getenv(LocalURLVar)), "/")
	if url == "" {
		return "", "", false
	}
	return strings.TrimSpace(os.Getenv(LocalModelVar)), url, true
}

// Ready says whether a request could be sent at all: a local model is set, or an Anthropic key is.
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

// Local returns a Completer backed by an OpenAI-compatible server at url (its /v1 root). The answer
// is held to schema by the server's own constrained decoding (response_format json_schema), which
// Ollama, LM Studio, llama.cpp and vLLM all apply; a server that ignores it still has its answer
// parsed and checked like any other, and turned back when it is not in the agreed shape.
func Local(url, model string, schema map[string]any, maxTokens int64, rec *Recorder) Completer {
	var transport http.RoundTripper = http.DefaultTransport
	if rec != nil {
		transport = rec.Transport(transport)
	}
	// No timeout of its own: a local model on a laptop can take minutes over a large prompt, and
	// the caller's context is what stops a run.
	client := &http.Client{Transport: transport}
	endpoint := url + "/chat/completions"

	return func(ctx context.Context, system string, turns []Turn) (Reply, error) {
		if model == "" {
			return Reply{}, fmt.Errorf("%s is set but %s isn't — name the model to run, e.g. %s=gpt-oss:20b",
				LocalURLVar, LocalModelVar, LocalModelVar)
		}

		msgs := []chatMessage{{Role: "system", Content: system}}
		sent := len(system)
		for _, t := range turns {
			msgs = append(msgs, chatMessage{Role: t.Role, Content: t.Text})
			sent += len(t.Text)
		}
		body, err := json.Marshal(chatRequest{
			Model:     model,
			Messages:  msgs,
			MaxTokens: maxTokens,
			ResponseFormat: responseFormat{
				Type:       "json_schema",
				JSONSchema: namedSchema{Name: "answer", Strict: true, Schema: schema},
			},
		})
		if err != nil {
			return Reply{}, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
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

		var r chatResponse
		if err := json.Unmarshal(raw, &r); err != nil {
			return Reply{}, fmt.Errorf("the server at %s did not answer as an OpenAI-compatible API: %w", url, err)
		}
		in, out := r.Usage.PromptTokens, r.Usage.CompletionTokens

		// A server whose context window is smaller than the prompt cuts it and answers anyway —
		// Ollama does, with no error. A token is a few bytes of this JSON at most: a prompt that was
		// read as far fewer tokens than that was not read whole, and its answer is not one.
		if in > 0 && int64(sent)/in > maxBytesPerToken {
			return Reply{}, fmt.Errorf("the local model read %d tokens of a request of about %d: its context window cut "+
				"the request. Give it a larger one (Ollama: OLLAMA_CONTEXT_LENGTH=32768 ollama serve; LM Studio: "+
				"the model's context length) and try again", in, int64(sent)/3)
		}

		if len(r.Choices) == 0 {
			return Reply{InputTokens: in, OutputTokens: out}, nil
		}
		c := r.Choices[0]
		if c.Message.Refusal != "" {
			return Reply{Refused: true, InputTokens: in, OutputTokens: out}, nil
		}
		return Reply{Text: withoutThinking(c.Message.Content), Stop: stopReason(c.FinishReason), InputTokens: in, OutputTokens: out}, nil
	}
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
