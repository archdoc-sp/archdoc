package code

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A TypeScript method's forks: the bodies of its ifs, elses, switch cases and catches are branches, each
// under its condition as written; a throw is a stop that fails, a return under a branch one that ends
// early. A rethrow, a callback's return and the method's own last return are none.
func TestTypeScriptForks(t *testing.T) {
	src := []byte(`class A {
  async m(id: string) {
    if (!x) throw new BadRequestException('nope');
    if (a > 1) { this.b.c(); } else if (d) { return 1; } else { this.e(); }
    switch (job.name) { case JobName.A: case JobName.B: { this.f(); break; } default: this.g(); }
    try { await this.h(); } catch (error) { this.i(); throw error; }
    const z = items.map((i) => { if (i) { return i; } return 0; });
    const later = () => { this.k(); };
    if (err != null) { this.j(); } else { this.l(); }
    return 2;
  }
}`)
	f, _ := scriptFacts(src, "a.ts", "TypeScript", 0)
	m := f.classes[0].Methods[0]
	when := map[string]string{}
	for _, inv := range m.Invokes {
		when[inv.Method] = core.WhenAt(m.Branches, inv.Prov)
	}
	want := map[string]string{
		"c": "a > 1",
		"e": "a <= 1 && !d",
		"f": "job.name === JobName.A || job.name === JobName.B",
		"g": "switch (job.name): default",
		"h": "",
		"i": "catch (error)",
		"k": "in later(…)",
		"j": "err != null",
		"l": "err == null",
	}
	for k, w := range want {
		if when[k] != w {
			t.Errorf("%s is called when %q, want %q", k, when[k], w)
		}
	}
	var stops []string
	for _, s := range m.Exits {
		stops = append(stops, fmt.Sprintf("%v %s when %s", s.Fails, s.What, core.WhenAt(m.Branches, s.Prov)))
	}
	wantStops := []string{"true BadRequestException('nope') when !x", "false return 1 when a <= 1 && d"}
	if !slices.Equal(stops, wantStops) {
		t.Errorf("stops %q, want %q", stops, wantStops)
	}
}

// A Go function's forks, as TypeScript's are: a stop is where an error is made or answered without being
// handed on — http.Error, an error the function makes, a panic — or where it returns early. An error only
// handed on, if err != nil { return err } or given to the call that answers with it, is none; a function
// written inside the body stops on its own.
func TestGoForks(t *testing.T) {
	src := `package p
func (p *P) order(w http.ResponseWriter, r *http.Request) {
	reject := func(no int) { if no > 1 { return } ; reply(w, no) }
	if r.ContentLength > Max {
		reject(tooBig())
		return
	}
	o, err := p.q.Order(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		reject(noOrder(id))
		return
	}
	if err != nil {
		p.fail(w, "reading the order", err)
		return
	}
	if !same {
		http.Error(w, "nope", http.StatusForbidden)
		return
	} else if x {
		p.store.Save(ctx)
	}
	if n, err := p.q.Charge(ctx); err != nil {
		p.fail(w, "charging", err)
		return
	} else if n == 0 {
		reject(declined())
		return
	}
	if bad {
		reject(&Rejection{"card", http.StatusPaymentRequired, "no card"})
		return
	}
	reply(w, http.StatusAccepted, nil)
}
func get(id string) (*Run, error) {
	r, err := load(id)
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	if r == nil {
		return nil, ErrNotFound
	}
	if r.Empty() {
		return r, nil
	}
	if err := r.Check(); err != nil {
		r.Close()
		return nil, err
	}
	if r.Old {
		v, err := r.Renew()
		return v, err
	}
	if r.Bad {
		fail(w, errors.New("a bad run"))
		return nil, nil
	}
	for _, x := range r.Items { if x.Bad { panic("bad item") } }
	return r, nil
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	at := func(p token.Pos) core.Provenance {
		ps := fset.Position(p)
		return core.Provenance{File: "a.go", Line: ps.Line, Column: ps.Column}
	}
	var got []string
	for _, d := range f.Decls {
		fd := d.(*ast.FuncDecl)
		branches, stops := goForks(fset, fd.Body, fd.Type, at)
		for _, s := range stops {
			got = append(got, fmt.Sprintf("%d %v %s when %s", s.Prov.Line, s.Fails, s.What, core.WhenAt(branches, s.Prov)))
		}
		if fd.Name.Name == "order" {
			// The closure's calls run when it is called; the else-if's under both conditions.
			for _, c := range []struct {
				line, col int
				want      string
			}{{3, 41, "in reject(…)"}, {21, 3, "same && x"}} {
				if w := core.WhenAt(branches, core.Provenance{Line: c.line, Column: c.col}); w != c.want {
					t.Errorf("line %d is under %q, want %q", c.line, w, c.want)
				}
			}
		}
	}
	want := []string{
		`6 false reject(tooBig()) when r.ContentLength > Max`,
		`11 false reject(noOrder(id)) when errors.Is(err, pgx.ErrNoRows)`,
		`19 true http.Error(w, "nope", http.StatusForbidden) when !same`,
		`28 false reject(declined()) when err == nil && n == 0`,
		`32 true reject(&Rejection{"card", http.StatusPaymentRequired, "no card"}) when bad`,
		`42 true return ErrNotFound when r == nil`,
		`45 false return r when r.Empty()`,
		`53 false return v, err when r.Old`,
		`57 true fail(w, errors.New("a bad run")) when r.Bad`,
		`59 true panic("bad item") when x.Bad`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("stops\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}

// River's periodic jobs, read as the schedule of the job each names: in the call itself, and through a
// helper that hands on what it is given.
func TestRiverSchedules(t *testing.T) {
	root := tree(t, map[string]string{
		"go.mod": "module github.com/acme/shop\n\ngo 1.27\n",
		"cmd/worker/main.go": `package main

import (
	"github.com/acme/shop/internal/jobs"
	"github.com/riverqueue/river"
)

func main() {
	w := river.NewWorkers()
	river.AddWorker(w, &jobs.RestockWorker{})
	river.AddWorker(w, &jobs.SweepWorker{})
	river.AddWorker(w, &jobs.ShipWorker{})
	_ = jobs.Periodic()
}
`,
		"internal/jobs/jobs.go": `package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"
)

type Restock struct{}

func (Restock) Kind() string { return "restock" }

type Sweep struct{}

func (Sweep) Kind() string { return "sweep" }

type Ship struct{}

func (Ship) Kind() string { return "ship" }

type RestockWorker struct{}

func (w *RestockWorker) Work(ctx context.Context, j *river.Job[Restock]) error { return nil }

type SweepWorker struct{}

func (w *SweepWorker) Work(ctx context.Context, j *river.Job[Sweep]) error { return nil }

type ShipWorker struct{}

func (w *ShipWorker) Work(ctx context.Context, j *river.Job[Ship]) error { return nil }

func Periodic() []*river.PeriodicJob {
	every := func(d time.Duration, args river.JobArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d), func() (river.JobArgs, *river.InsertOpts) {
			return args, nil
		}, nil)
	}
	return []*river.PeriodicJob{
		every(time.Hour, Restock{}),
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour), func() (river.JobArgs, *river.InsertOpts) { return Sweep{}, nil }, nil),
	}
}
`,
	})
	src, _ := Read(root, core.App{Name: "worker", Dir: "cmd/worker", Manifest: "go.mod", Language: "Go"}, nil)
	var got []string
	for _, f := range src.Files {
		for _, j := range f.Jobs {
			got = append(got, j.Name+": "+j.Schedule+" "+j.ScheduleProv.String())
		}
	}
	slices.Sort(got)
	want := []string{"restock: every hour internal/jobs/jobs.go:41", "ship:  ", "sweep: every 24 hours internal/jobs/jobs.go:42"}
	if !slices.Equal(got, want) {
		t.Errorf("schedules %q, want %q", got, want)
	}
	for in, out := range map[string]string{"time.Minute": "minute", "15*time.Minute": "15 minutes", "time.Hour * 2": "2 hours", "d": "d"} {
		if got := duration(in); got != out {
			t.Errorf("duration(%q) = %q, want %q", in, got, out)
		}
	}
}

// The requests a web app sends to a path of its server: through a helper given { url, method }, with
// fetch, and through a helper whose generic call the parser misreads; the method a helper sends unasked.
func TestWebRequests(t *testing.T) {
	src := []byte(`import { uploadRequest } from '$lib/utils';
export const upload = async (data: FormData) => {
  const response = await uploadRequest<AssetDto>({
    url: getBaseUrl() + '/assets' + (query ? ` + "`?${query}`" + ` : ''),
    data,
  });
  await fetch(` + "`${base}/albums/${id}`" + `, { method: 'DELETE' });
  await send({ url: '/shared-links/me', method: 'put' });
  goto('/photos');
  await fetch('https://example.com/x');
};
export const uploadRequest = async <T>(options: Options): Promise<T> => {
  xhr.open(options.method || 'POST', options.url);
};
`)
	f, _ := scriptFacts(src, "web/src/lib/upload.ts", "TypeScript", 0)
	var got []string
	for _, r := range f.reqs {
		got = append(got, fmt.Sprintf("%s %s %s :%d", r.Callee, r.Method, r.Path, r.Prov.Line))
	}
	want := []string{"uploadRequest  /assets :3", "fetch DELETE /albums/{} :7", "send PUT /shared-links/me :8"}
	if !slices.Equal(got, want) {
		t.Errorf("requests %q, want %q", got, want)
	}
	sends := map[string]string{}
	for _, c := range f.classes {
		for _, m := range c.Methods {
			sends[m.Name] = m.Sends
		}
	}
	if sends["uploadRequest"] != "POST" || sends["upload"] != "" {
		t.Errorf("the methods helpers send unasked: %v", sends)
	}
}

// fetch sends GET when it is told no method — but archdoc says so only where nothing could tell it one:
// options it cannot read, a spread, or a method named by a variable leave the method unknown.
func TestBareFetchSendsGet(t *testing.T) {
	src := []byte(`export const load = async (method: string, init: RequestInit) => {
  await fetch('/events');
  await fetch('/events', { headers: { accept: 'application/json' } });
  await fetch('/events', init);
  await fetch('/events', { ...init });
  await fetch('/events', { method });
  await fetch('/events', { method: 'POST' });
  await got('/tickets');
  await send({ url: '/orders' });
};
`)
	f, _ := scriptFacts(src, "web/src/lib/api.ts", "TypeScript", 0)
	var got []string
	for _, r := range f.reqs {
		got = append(got, fmt.Sprintf("%s %s :%d", r.Callee, r.Method, r.Prov.Line))
	}
	want := []string{"fetch GET :2", "fetch GET :3", "fetch  :4", "fetch  :5", "fetch  :6", "fetch POST :7", "got GET :8", "send  :9"}
	if !slices.Equal(got, want) {
		t.Errorf("requests %q, want %q", got, want)
	}
}
