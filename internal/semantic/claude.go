package semantic

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
)

// Claude returns a Completer backed by the Anthropic API.
//
// Credentials come from the environment the way the SDK always resolves them —
// ANTHROPIC_API_KEY, or a profile from `ant auth login`. archdoc never asks for, stores, or logs
// a key.
//
// Two request choices worth knowing:
//
//   - Structured outputs with a strict schema. The answer is guaranteed to be the operation list
//     the schema describes, so parsing cannot fail on a well-formed response.
//   - Server-side fallbacks in "default" mode. If Claude Opus 5's safety classifiers decline a
//     request, the API re-runs it on Anthropic's recommended fallback instead of returning an
//     empty refusal. A refusal that still gets through is reported, not guessed around.
func Claude(model string, rec *Recorder, extra ...option.RequestOption) Completer {
	return ClaudeWith(model, Schema(), 16000, "medium", rec, extra...)
}

// ClaudeWith is Claude answering in another schema — an explanation's sentences rather than a
// labelling run's operations.
// maxTokens bounds one answer: a reply that runs away is cut off, and costs, at that many tokens.
// effort is how hard the model works on an answer — "low", "medium", "high" — stated on every
// request, because its default differs from model to model and reasoning is billed as output.
func ClaudeWith(model string, schema map[string]any, maxTokens int64, effort string, rec *Recorder, extra ...option.RequestOption) Completer {
	// A key created at organisation level rather than inside a workspace must name the
	// workspace on every request. Keys created inside a workspace need nothing extra, so
	// the header is sent only when the variable is set.
	var opts []option.RequestOption
	ws := strings.TrimSpace(os.Getenv("ANTHROPIC_WORKSPACE_ID"))
	if ws != "" && !strings.HasPrefix(ws, "sk-ant-") {
		opts = append(opts, option.WithHeader("anthropic-workspace-id", ws))
	}
	if rec != nil {
		opts = append(opts, option.WithMiddleware(rec.Middleware()))
	}
	opts = append(opts, extra...) // tests point the real client at a local server
	client := anthropic.NewClient(opts...)

	return func(ctx context.Context, system string, turns []Turn) (Reply, error) {
		// A key pasted into the wrong variable would otherwise travel as a header value. Refuse
		// before sending anything, rather than pass a secret where an identifier belongs.
		if strings.HasPrefix(ws, "sk-ant-") {
			return Reply{}, errors.New("ANTHROPIC_WORKSPACE_ID contains an API key, not a workspace id " +
				"(workspace ids start wrkspc_). Put the key in ANTHROPIC_API_KEY; a key created " +
				"inside a workspace needs no ANTHROPIC_WORKSPACE_ID at all")
		}

		msgs := make([]anthropic.BetaMessageParam, 0, len(turns))
		for _, t := range turns {
			block := anthropic.NewBetaTextBlock(t.Text)
			if t.Role == "assistant" {
				msgs = append(msgs, anthropic.BetaMessageParam{
					Role:    anthropic.BetaMessageParamRoleAssistant,
					Content: []anthropic.BetaContentBlockParamUnion{block},
				})
				continue
			}
			msgs = append(msgs, anthropic.NewBetaUserMessage(block))
		}

		params := anthropic.BetaMessageNewParams{
			Model:     model,
			MaxTokens: maxTokens,
			System:    []anthropic.BetaTextBlockParam{{Text: system}},
			Messages:  msgs,
			OutputConfig: anthropic.BetaOutputConfigParam{
				Effort: anthropic.BetaOutputConfigEffort(effort),
				Format: anthropic.BetaJSONOutputFormatParam{Schema: schema},
			},
		}
		// A refusal is re-served by a fallback model on the models that have one; the others refuse.
		if !noFallback[model] {
			params.Fallbacks = anthropic.BetaFallbacksParamUnion{OfDefault: constant.ValueOf[constant.Default]()}
			params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		}
		// A request that may answer at length is streamed: the API refuses to hold one open that may
		// take longer than ten minutes, and a cap above streamFrom may (the grouping request's).
		var resp *anthropic.BetaMessage
		if maxTokens > streamFrom {
			stream := client.Beta.Messages.NewStreaming(ctx, params)
			msg := anthropic.BetaMessage{}
			for stream.Next() {
				if err := msg.Accumulate(stream.Current()); err != nil {
					return Reply{}, explain(err)
				}
			}
			if err := stream.Err(); err != nil {
				return Reply{}, explain(err)
			}
			resp = &msg
		} else {
			r, err := client.Beta.Messages.New(ctx, params)
			if err != nil {
				return Reply{}, explain(err)
			}
			resp = r
		}

		// Usage is what NFR-6 and SUR-13 report: tokens in and out, which is what cost is made of.
		in := resp.Usage.InputTokens + resp.Usage.CacheReadInputTokens + resp.Usage.CacheCreationInputTokens
		out := resp.Usage.OutputTokens

		if resp.StopReason == anthropic.BetaStopReasonRefusal {
			return Reply{Refused: true, InputTokens: in, OutputTokens: out}, nil
		}

		var text string
		for _, block := range resp.Content {
			if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
				text += t.Text
			}
		}
		return Reply{Text: text, Stop: string(resp.StopReason), InputTokens: in, OutputTokens: out}, nil
	}
}

// streamFrom is the largest cap sent without streaming.
const streamFrom = 16000

// noFallback are the models with no server-side fallback: the parameter is not sent to them.
var noFallback = map[string]bool{Haiku: true}

// explain turns an API failure into something a person running a documentation tool can act on.
func explain(err error) error {
	var apierr *anthropic.Error
	if !errors.As(err, &apierr) {
		return fmt.Errorf("could not reach the Anthropic API: %w", err)
	}

	switch apierr.StatusCode {
	case 400:
		if strings.Contains(err.Error(), "anthropic-workspace-id") {
			return errors.New("this API key is not tied to a workspace — set ANTHROPIC_WORKSPACE_ID " +
				"to the workspace to bill, or create a key inside a workspace in the console")
		}
		return fmt.Errorf("Anthropic API error 400: %w", err)
	case 401:
		return errors.New("no valid Anthropic credentials — set ANTHROPIC_API_KEY; archdoc generate needs none, and sends nothing")
	case 429:
		return errors.New("rate limited by the Anthropic API — try again shortly; archdoc generate needs no API, and sends nothing")
	default:
		return fmt.Errorf("Anthropic API error %d: %w", apierr.StatusCode, err)
	}
}
