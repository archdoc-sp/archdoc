package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/semantic"
	"github.com/cruzambrociogl/archdoc/internal/store"
)

// Updating, as the app sees it (platform-surface §4.3, §4.8): whether a run is updating the
// repository now — from the terminal, or from the app — who, since when, and what it is doing,
// read from the lock the run holds (store.Take); and updating from the app, which writes only what
// generate writes.
//
// Two updates (decisions, 23 Oct): Update — free, offline, one click — and Enhance with AI (labels,
// what each part does, and since 23 Nov the whole system explained), which
// first shows what each paid run would send and roughly what it costs, from a dry run of the same
// pipeline, and sends only after the person agrees. What they agreed to is a ceiling: a run that
// would send more requests, or cost much more, than they were shown stops before sending.
//
// The pipeline itself is package archdoc's, which this package cannot import; package server gives
// it as an Updater. A server given none — a published site's — has updating switched off.

// Updater runs generate on the repository at root for the app.
type Updater func(ctx context.Context, root string, r Run) (Outcome, error)

// Run is one update the app asks for.
type Run struct {
	// Label and Explain ask a model, each only if Agree agrees to what it would send; Interpret
	// explains the whole system, the same way.
	Label, Explain, Interpret bool
	// DryRun puts each paid run to Agree and stops with ErrStopped: nothing sent, nothing written.
	DryRun bool
	Agree  func(Ask) error
	// Log receives what generate prints.
	Log io.Writer
	// Docs writes the documents into docs/architecture/, as archdoc generate does. Without it an
	// update writes them only where archdoc has written them before (decisions, 18 Nov 2026).
	Docs bool
	// Again asks anew what is remembered: every part explained again, and the whole system even for
	// the same architecture — Enhance again. Without it, only what is missing is asked.
	Again bool
}

// Ask is what one paid run would send, as Agree is shown it.
type Ask struct {
	What     string  `json:"what"` // "label", "explain" or "interpret"
	Model    string  `json:"model"`
	Sends    string  `json:"sends"`
	Requests int     `json:"requests"`
	Bytes    int     `json:"bytes"`
	USD      float64 `json:"usd"`
	Known    bool    `json:"known"`
}

// Outcome is what an update recorded.
type Outcome struct {
	Version int64
	Changed bool
}

// ErrStopped is an Updater stopped before sending or writing: a dry run, or a run Agree refused.
var ErrStopped = errors.New("stopped")

// keyVar is where Anthropic's key is read from — the environment archdoc serve started in, as every
// provider's is (semantic.Providers). A local model, set the same way (semantic.LocalModel), needs no key.
const keyVar = "ANTHROPIC_API_KEY"

// switchedOff is what the action says where the server was given no Updater.
const switchedOff = "updating isn’t possible here — run archdoc generate in a terminal"

// slack is how far an estimate may grow between the preview and the run before the run stops:
// labels written first can change what explain asks about.
const slack = 1.25

// finished is the last update the app ran, for the page that started it.
type finished struct {
	AI       bool      `json:"ai"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
	Error    string    `json:"error,omitempty"`
	Version  int64     `json:"version,omitempty"`
	Changed  bool      `json:"changed"`
	// Stopped is a run the person stopped; what was written before it stopped is kept.
	Stopped bool `json:"stopped,omitempty"`
	// Log is the end of what the run printed.
	Log string `json:"log,omitempty"`
}

// updates is the app's own runs on one repository: at most one at a time, and the last one's end.
type updates struct {
	mu      sync.Mutex
	running *time.Time
	ai      bool
	stop    context.CancelFunc
	last    *finished
}

func (s *Server) registerUpdate() {
	s.mux.HandleFunc("GET /api/updating", s.updating)
	s.mux.HandleFunc("/api/update/preview", s.action(s.previewUpdate))
	s.mux.HandleFunc("/api/update", s.action(s.startUpdate))
	s.mux.HandleFunc("/api/update/stop", s.action(s.stopUpdate))
}

// updating is the run updating the repository now, if any, and the last one the app ran.
func (s *Server) updating(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	out := map[string]any{"running": false, "can": s.update != nil}
	s.app.mu.Lock()
	if s.app.last != nil {
		out["last"] = s.app.last
	}
	mine, ai := s.app.running, s.app.ai
	s.app.mu.Unlock()
	if busy, ok := store.Running(s.root); ok {
		out["running"], out["by"], out["since"], out["doing"], out["found"] = true, busy.By, busy.Since, busy.Doing, busy.Found
	} else if mine != nil {
		// Started here, and not holding the repository yet: reading what it will document.
		out["running"], out["by"], out["since"], out["doing"] = true, "the app", mine.UTC(), "reading the repository"
	}
	if mine != nil {
		out["mine"], out["ai"] = true, ai
	}
	// Behind (the platform's docs/local-version.md §15.2): the commit checked out now, and the one the
	// latest version documents — asked here, every few seconds, so the page sees a commit as it lands.
	if s.fixed == nil {
		out["head"] = s.head()
		if h, err := s.open(); err == nil {
			if id, commit, err := h.LatestCommit(); err == nil && id > 0 {
				out["documented"], out["latest"] = commit, id
			}
			h.Close()
		}
	}
	send(w, out)
}

// update is the body of both actions: which paid runs, and — to start one — what was agreed to.
type update struct {
	Label     bool           `json:"label"`
	Explain   bool           `json:"explain"`
	Interpret bool           `json:"interpret"`
	Agreed    map[string]Ask `json:"agreed"`
	// Docs also writes the documents into the repository — the Documents screen's button.
	Docs bool `json:"docs"`
	// Again is Enhance again: everything asked anew.
	Again bool `json:"again"`
}

// ai is whether the update asks a model anything.
func (u update) ai() bool { return u.Label || u.Explain || u.Interpret }

// previewUpdate says what an update with AI would send and roughly cost: a dry run of the
// pipeline, so what is shown is built by the same functions the requests would be.
func (s *Server) previewUpdate(w http.ResponseWriter, r *http.Request) {
	if s.update == nil {
		refuse(w, http.StatusForbidden, switchedOff)
		return
	}
	var body update
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !body.ai() {
		refuse(w, http.StatusBadRequest, "the body asks for no labels, explanations or interpretation")
		return
	}
	asks := []Ask{}
	agree := func(a Ask) error { asks = append(asks, a); return nil }
	_, err := s.update(r.Context(), s.root, Run{Label: body.Label, Explain: body.Explain, Interpret: body.Interpret, Again: body.Again, DryRun: true, Agree: agree, Log: io.Discard})
	if err != nil && !errors.Is(err, ErrStopped) {
		fail(w, err)
		return
	}
	send(w, map[string]any{"asks": asks, "key": semantic.Ready(), "to": semantic.Destination()})
}

// startUpdate starts an update — free, or with AI within what the person agreed to. It returns at
// once; the run is followed through updating.
func (s *Server) startUpdate(w http.ResponseWriter, r *http.Request) {
	if s.update == nil {
		refuse(w, http.StatusForbidden, switchedOff)
		return
	}
	var body update
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		refuse(w, http.StatusBadRequest, "the body is not an update")
		return
	}
	ai := body.ai()
	if ai && !semantic.Ready() {
		refuse(w, http.StatusBadRequest, semantic.NotReady())
		return
	}
	if why := s.begin(body); why != "" {
		refuse(w, http.StatusConflict, why)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	send(w, map[string]any{"started": true})
}

// begin starts an update, unless one is running — then it says why not.
func (s *Server) begin(body update) string {
	s.app.mu.Lock()
	defer s.app.mu.Unlock()
	if why := s.busy(); why != "" {
		return why
	}
	s.beginLocked(body)
	return ""
}

// beginLocked starts an update; the caller holds s.app.mu and found nothing busy.
func (s *Server) beginLocked(body update) {
	now := time.Now()
	ctx, stop := context.WithCancel(context.Background())
	s.app.running, s.app.ai, s.app.stop = &now, body.ai(), stop
	go s.runUpdate(ctx, body, now)
}

// busy is why nothing may change the repository now — an update running, here or from a terminal —
// or "". The caller holds s.app.mu.
func (s *Server) busy() string {
	if s.app.running != nil {
		return "an update started here is running already"
	}
	if b, ok := store.Running(s.root); ok {
		return b.By + " is updating this repository already"
	}
	return ""
}

// runUpdate is one update from the app, to its end — or until Stop.
func (s *Server) runUpdate(ctx context.Context, body update, started time.Time) {
	var log bytes.Buffer
	agree := func(a Ask) error { return withinAgreed(a, body.Agreed[a.What]) }
	out, err := s.update(ctx, s.root, Run{Label: body.Label, Explain: body.Explain, Interpret: body.Interpret, Docs: body.Docs, Again: body.Again, Agree: agree, Log: &syncWriter{w: &log}})
	end := &finished{AI: body.ai(), Started: started, Finished: time.Now(), Version: out.Version, Changed: out.Changed, Log: tail(log.String(), 40)}
	if ctx.Err() != nil {
		end.Stopped = true
	}
	if err != nil {
		end.Error = err.Error()
	}
	s.app.mu.Lock()
	s.app.stop()
	s.app.running, s.app.stop, s.app.last = nil, nil, end
	s.app.mu.Unlock()
}

// stopUpdate stops the update the app started: the request in flight is dropped, and whatever was
// answered before it is kept — a part already explained stays explained (Enhance with AI's Stop).
// An update running from a terminal is that terminal's to stop.
func (s *Server) stopUpdate(w http.ResponseWriter, r *http.Request) {
	s.app.mu.Lock()
	stop := s.app.stop
	s.app.mu.Unlock()
	if stop == nil {
		if busy, ok := store.Running(s.root); ok {
			refuse(w, http.StatusConflict, busy.By+" is updating this repository — stop it there")
			return
		}
		refuse(w, http.StatusConflict, "nothing started here is running")
		return
	}
	stop()
	send(w, map[string]any{"stopping": true})
}

// withinAgreed lets a paid run go ahead only within what the person was shown and agreed to: no
// more requests, and no more than a little over the cost.
func withinAgreed(a, agreed Ask) error {
	if agreed.What != a.What {
		return fmt.Errorf("%s wasn’t agreed to — nothing sent for it", a.What)
	}
	if a.Requests > agreed.Requests || (a.Known && a.USD > agreed.USD*slack+0.001) {
		return fmt.Errorf("%s would now send %d request(s), about $%.2f — more than the %d, about $%.2f, agreed to; nothing sent for it. Look again for the new figure",
			a.What, a.Requests, a.USD, agreed.Requests, agreed.USD)
	}
	return nil
}

// tail is the last n lines of s.
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// syncWriter lets the run write while nothing else reads; a run's log is read only once it ends.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}
