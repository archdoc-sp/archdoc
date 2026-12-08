package semantic

import (
	"bytes"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/option"
)

// A Recorder keeps an exact copy of every request that leaves the machine (SUR-14, AC-8).
//
// It is attached to the SDK client as middleware (and to a local model's client as its transport), so what it records is the request body as it
// goes onto the wire — not archdoc's own idea of what it meant to send. That distinction is the
// whole point: a run log built from the prompt string would account for the prompt, and miss
// anything the client added around it. This one accounts for every byte, because it is the bytes.
//
// It lives in internal/semantic because this is the only package permitted to make outbound
// calls; the recorder is the other half of that rule — the calls are allowed, and they are
// written down.
type Recorder struct {
	mu        sync.Mutex
	exchanges []Exchange
}

// Exchange is one request that left the machine, and what came back.
type Exchange struct {
	Method string
	URL    string
	Body   []byte // exactly as sent
	Status int    // 0 when the request never got a response
	// Response is the answer exactly as it came back: what the tokens that were paid for bought.
	// It never leaves the machine again — the published site carries a run's summary only.
	Response []byte
}

// Middleware returns the SDK hook that records each request. Safe to share across retries: the
// SDK retries by calling the middleware again, and each attempt is a separate transmission that
// must be counted separately.
func (r *Recorder) Middleware() option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		return r.record(req, next)
	}
}

// Transport records each request a plain HTTP client sends through base — a local model's, which no
// SDK carries. The same bytes are kept as Middleware keeps.
func (r *Recorder) Transport(base http.RoundTripper) http.RoundTripper {
	return roundTripper(func(req *http.Request) (*http.Response, error) {
		return r.record(req, base.RoundTrip)
	})
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// record sends req through next, keeping the request body exactly as sent and the answer exactly as
// it came back.
func (r *Recorder) record(req *http.Request, next func(*http.Request) (*http.Response, error)) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body.Close()
		body = b
		req.Body = io.NopCloser(bytes.NewReader(b))
	}

	resp, err := next(req)

	ex := Exchange{Method: req.Method, URL: req.URL.String(), Body: body}
	if resp != nil {
		ex.Status = resp.StatusCode
		if resp.Body != nil {
			// Read and put back: the client reads the same bytes this log keeps.
			if b, rerr := io.ReadAll(resp.Body); rerr == nil {
				resp.Body.Close()
				ex.Response = b
				resp.Body = io.NopCloser(bytes.NewReader(b))
			}
		}
	}
	r.mu.Lock()
	r.exchanges = append(r.exchanges, ex)
	r.mu.Unlock()

	return resp, err
}

// Exchanges returns everything recorded, in the order it was sent.
func (r *Recorder) Exchanges() []Exchange {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Exchange(nil), r.exchanges...)
}

// Bytes is the total request payload that left the machine.
func (r *Recorder) Bytes() int {
	n := 0
	for _, e := range r.Exchanges() {
		n += len(e.Body)
	}
	return n
}

// Price is dollars per million tokens, from each provider's published rates — OpenAI's and Google's
// read from their pricing pages on 26 Nov 2026. Only the models archdoc asks are listed: a model
// archdoc does not know the price of reports its tokens and no cost, rather than a guessed figure
// (NFR-6 asks for actual cost, and a wrong number is worse than none). Every token in is priced as
// input: a provider's cheaper cached input is not taken off, so a figure is at most what was billed.
var prices = map[string]struct{ In, Out float64 }{
	"claude-opus-5":     {In: 5, Out: 25}, // runs logged before 8 Oct 2026
	"claude-opus-5-5":   {In: 4, Out: 20},
	"claude-sonnet-5-5": {In: 2, Out: 10},
	"claude-haiku-5-5":  {In: 0.10, Out: 0.50},

	"gpt-5.4-mini":  {In: 0.75, Out: 4.50},
	"gpt-6.1-terra": {In: 1, Out: 5},

	"gemini-3.5-flash-lite": {In: 0.30, Out: 2.50}, // output includes thinking
	"gemini-3.8-flash":      {In: 1.50, Out: 7.50},
}

// introductory are prices that hold until a date, before the listed one.
var introductory = map[string]struct {
	In, Out float64
	Until   time.Time
}{
	"gemini-3.8-flash": {In: 0.75, Out: 3.75, Until: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)},
}

// pricedAt is the time a request is priced at. A variable, so a test sets the day.
var pricedAt = time.Now

// longPrompt is the price of a request whose prompt is longer than longFrom tokens, for the models
// whose price changes there.
var longPrompt = map[string]struct{ In, Out float64 }{
	"claude-haiku-5-5": {In: 0.50, Out: 2.50},
}

const longFrom = 100_000

// Cost returns the dollar cost of a run, and whether the model's price is known. The local model
// set for this run costs nothing, and that is known.
func Cost(model string, in, out int64) (float64, bool) {
	if local, _, ok := LocalModel(); ok && local != "" && model == local {
		return 0, true
	}
	p, ok := prices[model]
	if !ok {
		return 0, false
	}
	if long, ok := longPrompt[model]; ok && in > longFrom {
		p = long
	}
	if i, ok := introductory[model]; ok && pricedAt().Before(i.Until) {
		p.In, p.Out = i.In, i.Out
	}
	return (float64(in)*p.In + float64(out)*p.Out) / 1e6, true
}
