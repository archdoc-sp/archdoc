// Package server serves the archdoc web app for one repository, on this machine only (SUR-07).
//
// It is separate from package archdoc so that the engine's API never imports an HTTP package: the
// network-boundary check stays about imports, not exceptions. Like internal/serve, which does the
// work, this package only listens; it sends nothing anywhere — the app's Enhance with AI goes
// through package archdoc's paid runs, which ask internal/semantic.
package server

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/cruzambrociogl/archdoc"
	"github.com/cruzambrociogl/archdoc/internal/serve"
)

// ListenAndServe serves the app for the repository at root — or a folder of documented repositories,
// as one system — on a local port until ctx ends. ready is called with the app's address once it is
// listening. The app can update each repository's documentation, as archdoc generate does.
func ListenAndServe(ctx context.Context, root string, port int, ready func(url string)) error {
	return serve.ListenAndServe(ctx, root, port, update, ready)
}

// ListenAndServeHome serves Home — every repository, and folder of them, this machine remembers —
// on a local port until ctx ends.
func ListenAndServeHome(ctx context.Context, port int, ready func(url string)) error {
	return serve.ListenAndServeHome(ctx, port, update, ready)
}

// Machine is the archdoc serving this machine's library: one per machine (decisions, 18 Nov 2026).
type Machine = serve.Machine

// ErrHandedOver ends ServeMachine when another archdoc asked it to stop — `archdoc restart`.
var ErrHandedOver = serve.ErrHandedOver

// Busy is one update or AI run the running archdoc is in the middle of.
type Busy = serve.Busy

// MachinePort is where the library is served when nothing else has the port.
const MachinePort = serve.MachinePort

// Running is the archdoc serving this machine's library, if one is.
func Running() (Machine, bool) { return serve.Running() }

// ServeMachine serves the library — every place this machine remembers, each one's own pages —
// as this machine's one archdoc, until ctx ends or another archdoc asks it to stop. It takes port,
// or any free port when another program has that one. ready is called with the library's address.
func ServeMachine(ctx context.Context, port int, ready func(url string)) error {
	return serve.ServeMachine(ctx, port, update, add, remover, ready)
}

// remover is Remove archdoc's files, for Projects: package archdoc's Removable and Remove.
var remover = &serve.Remover{
	Removable: func(root string) ([]string, []string, bool, error) {
		r, err := archdoc.Removable(root)
		return r.Ours, r.Yours, r.Trash, err
	},
	Remove: func(root string, yours bool) ([]string, string, error) {
		m, err := archdoc.Remove(root, archdoc.RemoveOptions{Yours: yours})
		return m.Paths, m.To, err
	},
}

// add is Add a project, in the app: the folder documented as archdoc <path> documents it — a
// repository, or each one in a folder of them, free and offline — and put on the projects list.
func add(ctx context.Context, path string, log io.Writer) (string, error) {
	where, err := archdoc.Locate(path)
	if err != nil {
		return "", err
	}
	repos := []string{where.Root}
	switch where.Kind {
	case "folder":
		repos = where.Repos
	case "none":
		return "", nothing{fmt.Errorf("%s isn’t a project: choose the folder of one", where.Root)}
	}
	done := 0
	var last error
	for _, root := range repos {
		_, err := archdoc.Generate(ctx, root, archdoc.GenerateOptions{Log: log, History: true, DocsIfThere: true, By: "the app"})
		if err != nil {
			last = err
			continue
		}
		if _, err := archdoc.Init(root); err != nil {
			return "", err
		}
		done++
	}
	if done == 0 {
		if errors.Is(last, archdoc.ErrNothingToDocument) || last == nil {
			return "", nothing{fmt.Errorf("%w in %s", archdoc.ErrNothingToDocument, where.Root)}
		}
		return "", last
	}
	return where.Root, archdoc.Remember(where.Root)
}

// nothing is a folder with nothing to document, as the app is told it.
type nothing struct{ error }

func (nothing) Is(target error) bool { return target == serve.ErrNothingHere }

// Address is the path of a remembered place's pages in the library, for the folder at path.
func Address(path string) string { return serve.Address(path) }

// update is generate for the app: recorded in the repository's history like the command's runs,
// and each paid run put to the app's Agree with what it would send and cost.
func update(ctx context.Context, root string, r serve.Run) (serve.Outcome, error) {
	agree := archdoc.Consent(func(q archdoc.Request) error {
		if r.Agree == nil {
			return errors.New("not sent: nothing agreed to sending")
		}
		err := r.Agree(serve.Ask{What: q.What, Model: q.Model, Sends: q.Sends, Requests: len(q.Plans), Bytes: q.Bytes, USD: q.Estimate, Known: q.EstimateKnown})
		if errors.Is(err, serve.ErrStopped) {
			return archdoc.ErrStopped
		}
		return err
	})
	o := archdoc.GenerateOptions{Log: r.Log, History: true, DryRun: r.DryRun, By: "the app", DocsIfThere: !r.Docs}
	if r.Label {
		o.Label = &archdoc.LabelOptions{Model: archdoc.LabelModel, Consent: agree}
	}
	if r.Explain {
		o.Explain = &archdoc.ExplainOptions{Consent: agree, Again: r.Again}
	}
	if r.Interpret {
		o.Interpret = &archdoc.InterpretOptions{Consent: agree, Again: r.Again}
	}
	g, err := archdoc.Generate(ctx, root, o)
	if errors.Is(err, archdoc.ErrStopped) {
		return serve.Outcome{}, serve.ErrStopped
	}
	if err != nil {
		return serve.Outcome{}, err
	}
	return serve.Outcome{Version: g.Version, Changed: g.Changed}, nil
}
