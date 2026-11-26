package archdoc

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/render"
	"github.com/cruzambrociogl/archdoc/internal/store"
)

// The documents carry the explanation (render/explained.go): what Enhance with AI wrote about the whole
// system, in the generated sections that ask for it and in drafts beside four of the person's chapters.

// explanationOf is the explanation kept in the repository at root, as the documents carry it — when it is
// of this very architecture; nil otherwise.
func explanationOf(root string, m core.Model) *render.Explanation {
	it, err := ReadInterpretation(root)
	if err != nil || it == nil {
		return nil
	}
	if fp, err := store.Fingerprint(m); err != nil || fp != it.Fingerprint {
		return nil
	}
	return toExplanation(it)
}

// toExplanation is what the documents need of an interpretation, in its order.
func toExplanation(it *Interpretation) *render.Explanation {
	ex := &render.Explanation{Thesis: render.Said{Text: it.Thesis.Text, Cites: it.Thesis.Cites}, AreasOf: it.AreasOf}
	for _, c := range it.Calls {
		if c.Stage == "write" || ex.Model == "" {
			ex.Model = c.Model
		}
	}
	for _, f := range it.Features {
		p := render.Process{Name: f.Name, Says: f.Says, Starts: f.Starts, Ends: f.Ends}
		if pr := f.Process; pr != nil {
			p.Flow = pr.Flow
			p.Overview = render.Said{Text: pr.Overview.Text, Cites: pr.Overview.Cites}
			for _, st := range pr.Steps {
				p.Steps = append(p.Steps, st.Text)
			}
			if pr.Fails != nil {
				p.Fails = render.Said{Text: pr.Fails.Text, Cites: pr.Fails.Cites}
			}
			if pr.Background != nil {
				p.Background = render.Said{Text: pr.Background.Text, Cites: pr.Background.Cites}
			}
		}
		ex.Features = append(ex.Features, p)
	}
	for _, c := range it.Concepts {
		ex.Concepts = append(ex.Concepts, render.Group{Name: c.Name, Says: c.Says, Members: c.Members})
	}
	for _, a := range it.Areas {
		ex.Areas = append(ex.Areas, render.Group{Name: a.Name, Says: a.Says, Members: a.Members, Everywhere: a.Everywhere})
	}
	for _, s := range it.Scenarios {
		w := render.Walk{Title: s.Title, Moment: s.Moment, Feature: s.Feature, Flow: s.Flow}
		for _, st := range s.Steps {
			w.Steps = append(w.Steps, st.Text)
		}
		ex.Scenarios = append(ex.Scenarios, w)
	}
	for _, r := range it.Review {
		ex.Review = append(ex.Review, render.Point{Kind: r.Kind, Said: render.Said{Text: r.Text, Cites: r.Cites}})
	}
	return ex
}

// explainedDocs writes again what carries the explanation, once a new one is kept: the index, the
// generated sections and the drafts — the bytes the next run would write — and removes a draft the
// new explanation no longer has.
func explainedDocs(root string, m core.Model, facts core.FactSet, plan []render.Section, meta render.Meta, out io.Writer) error {
	ex := explanationOf(root, m)
	drafts := render.Drafts(plan, meta, ex)
	files := map[string]string{render.IndexFile: render.Index(m, plan, meta, drafts)}
	for name, content := range render.Arc42(m, facts, plan, meta, ex) {
		files[name] = content
	}
	for name, content := range drafts {
		files[name] = content
	}
	for _, name := range sortedKeys(files) {
		if err := write(root, filepath.Join(docsDir, name), files[name]); err != nil {
			return err
		}
	}
	for _, s := range plan {
		name := render.DraftFile(s)
		if _, kept := drafts[name]; kept || s.Owner != render.Human {
			continue
		}
		if err := os.Remove(filepath.Join(root, docsDir, name)); err == nil {
			fmt.Fprintf(out, "removed %s — the explanation has nothing for it now\n", filepath.Join(docsDir, name))
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	fmt.Fprintf(out, "the documents carry the explanation: %d drafts beside your chapters\n", len(drafts))
	return nil
}
