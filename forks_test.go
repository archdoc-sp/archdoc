package archdoc_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc"
)

// A Go route read whole: how it stops early — rejected, or ended — under its conditions, an error only
// handed on not counted; the call made only under a condition; and, past the forty-step cut, what it
// still leads to: the order it writes and the job it queues. The jobs River runs on a schedule say when.
func TestAGoFlowsForksAndWhereItLeads(t *testing.T) {
	root := filepath.Join(t.TempDir(), "shop")
	var reads strings.Builder
	for i := 1; i <= 45; i++ {
		fmt.Fprintf(&reads, "\tq(\"SELECT * FROM t%d\")\n", i)
	}
	writeTree(t, root, map[string]string{
		"go.mod": "module github.com/acme/shop\n\ngo 1.27\n\nrequire github.com/riverqueue/river v0.20.0\n",
		"cmd/api/main.go": `package main

import (
	"net/http"

	"github.com/acme/shop/internal/orders"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", orders.Handle)
	http.ListenAndServe(":8080", mux)
}
`,
		"internal/orders/orders.go": `package orders

import (
	"net/http"

	"github.com/acme/shop/internal/jobs"
	"github.com/acme/shop/internal/store"
	"github.com/riverqueue/river"
)

var client *river.Client[any]

func Handle(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > 1000 {
		http.Error(w, "too large", http.StatusRequestEntityTooLarge)
		return
	}
	if r.URL.Query().Has("dry") {
		store.Dry()
	}
	n, err := store.Count()
	if err != nil {
		fail(w, err)
		return
	}
	if n == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	store.ReadMany()
	if err := store.Save(); err != nil {
		fail(w, err)
		return
	}
	client.Insert(r.Context(), jobs.Ship{}, nil)
}

func fail(w http.ResponseWriter, err error) { http.Error(w, err.Error(), 500) }
`,
		"internal/store/store.go": "package store\n\nfunc q(sql string) {}\n\n" +
			"func Dry() { q(\"SELECT * FROM drafts\") }\n\n" +
			"func Count() (int, error) { q(\"SELECT count(*) FROM orders\"); return 0, nil }\n\n" +
			"func ReadMany() {\n" + reads.String() + "}\n\n" +
			"func Save() error { q(\"INSERT INTO orders (id) VALUES (1)\"); return nil }\n",
		"cmd/worker/main.go": `package main

import (
	"github.com/acme/shop/internal/jobs"
	"github.com/riverqueue/river"
)

func main() {
	w := river.NewWorkers()
	river.AddWorker(w, &jobs.ShipWorker{})
	river.AddWorker(w, &jobs.SweepWorker{})
	_ = jobs.Periodic()
}
`,
		"internal/jobs/jobs.go": `package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"
)

type Ship struct{}

func (Ship) Kind() string { return "ship" }

type Sweep struct{}

func (Sweep) Kind() string { return "sweep" }

type ShipWorker struct{}

func (w *ShipWorker) Work(ctx context.Context, j *river.Job[Ship]) error { return nil }

type SweepWorker struct{}

func (w *SweepWorker) Work(ctx context.Context, j *river.Job[Sweep]) error { return nil }

func Periodic() []*river.PeriodicJob {
	every := func(d time.Duration, args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d), func() (river.JobArgs, *river.InsertOpts) {
			return args, nil
		}, nil)
	}
	return []*river.PeriodicJob{every(24*time.Hour, Sweep{})}
}
`,
	})
	m, err := archdoc.ReadModel(root)
	if err != nil {
		t.Fatal(err)
	}
	var schedules []string
	for _, e := range m.Entries {
		if e.Kind == "job" && e.Container == "app:cmd/worker" {
			schedules = append(schedules, e.Path+": "+e.Schedule)
		}
	}
	if want := []string{"ship: ", "sweep: every 24 hours"}; !slices.Equal(schedules, want) {
		t.Errorf("schedules %q, want %q", schedules, want)
	}
	var flow archdoc.Flow
	for _, f := range m.Flows {
		if f.Entry == "route:cmd/api POST /orders" {
			flow = f
		}
	}
	if !flow.Cut {
		t.Fatalf("the flow is not cut: %d steps", len(flow.Steps))
	}
	var exits []string
	for _, x := range flow.Exits {
		exits = append(exits, fmt.Sprintf("%v %s when %s", x.Fails, x.What, x.When))
	}
	want := []string{`true http.Error(w, "too large", http.StatusRequestEntityTooLarge) when r.ContentLength > 1000`,
		`false w.WriteHeader(http.StatusNoContent) when n == 0`}
	if !slices.Equal(exits, want) {
		t.Errorf("exits %q\nwant %q", exits, want)
	}
	var dry, wrote, queued bool
	for _, s := range flow.Steps {
		dry = dry || s.Call == "Dry" && s.When == `r.URL.Query().Has("dry")`
		wrote = wrote || s.To == "table:orders" && s.Call == "writes" && strings.Contains(s.Note, "kept past the cut")
		queued = queued || s.To == "job:ship" && s.Call == "queues"
	}
	if !dry || !wrote || !queued {
		t.Errorf("the dry run under its condition %v; past the cut, the order written %v and the shipping queued %v", dry, wrote, queued)
	}
}
