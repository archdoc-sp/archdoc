package archdoc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
	"github.com/cruzambrociogl/archdoc/internal/validate"
)

// EnhanceModel writes descriptions and what each part does on a model alone — where the repository is
// not, as on the platform, whose worker holds the key and never the code (the platform's
// docs/local-version.md §15.4). It is Generate's Label and Explain without a checkout: the same
// requests, the same checks, the same memory, which the caller keeps between versions instead of
// .archdoc/labels.json and .archdoc/interpretations.json.
//
// The model is taken as Generate writes it — the person's corrections in rules.yaml applied already — so
// nothing a rule set is written over: a correction always beats a model, here as in Generate, where the
// rules are applied after. What was remembered is applied first, with no request; then only what is
// asked for is asked, each run put to its Consent with what it would send and cost.
//
// A Consent that answers ErrStopped sends nothing for its run, and what was remembered is applied all the
// same — so a version the AI was not allowed for still reads what was written for its architecture
// before, and is the same model as the last one written. A failed label run leaves the descriptions as
// they were and returns its error, with the memory and the enhancement so far; a failed request while explaining stops the asking, keeping every part answered
// before it, as in Generate.
func EnhanceModel(ctx context.Context, m Model, o EnhanceOptions) (Model, Memory, Enhancement, error) {
	mem := o.Memory
	if o.Label == nil && o.Explain == nil {
		return m, mem, Enhancement{}, ErrNothingToEnhance
	}
	labels := semantic.Labels{}
	if len(mem.Labels) > 0 {
		if err := json.Unmarshal(mem.Labels, &labels); err != nil {
			return m, mem, Enhancement{}, fmt.Errorf("the remembered descriptions: %w", err)
		}
	}
	parts := semantic.Memory{}
	if len(mem.Parts) > 0 {
		if err := json.Unmarshal(mem.Parts, &parts); err != nil {
			return m, mem, Enhancement{}, fmt.Errorf("the remembered parts: %w", err)
		}
	}
	enh := newEnhancing()

	// What a model wrote before is the basis's while it is unchanged: applied again, for nothing.
	extracted := m
	if recalled := unruled(m, semantic.Recall(labels, extracted)); len(recalled) > 0 {
		if again, res := validate.Apply(m, recalled); res.OK() {
			m = again
		}
	}

	var failed error
	// Descriptions are asked for only while something lacks one: a version of an architecture whose every
	// element was described before reads its remembered descriptions, and asks nothing — the same model,
	// and no cost, as Generate's plain run after a label run.
	if o.Label != nil && !undescribed(m) {
		// nothing to ask
	} else if o.Label != nil {
		model := semantic.Answering(labelModel(o.Label))
		plan, err := semantic.LabelPlan(m)
		if err != nil {
			return m, mem, enh.e, err
		}
		send := o.Label.Consent.ask("label", model, labelSends, []Plan{plan}, labelAnswer(plan))
		if send != nil && !errors.Is(send, ErrStopped) {
			return m, mem, enh.e, send
		}
		var rep semantic.Report
		if send == nil {
			_, rep, err = semantic.Label(ctx, semantic.New(model, semantic.Schema(), 16000, "medium", nil), model, m)
		}
		if rep.Attempts > 0 {
			enh.paid(rep.Model, rep.Cost, rep.CostKnown)
		}
		if err != nil {
			failed = fmt.Errorf("the descriptions: %w", err)
		} else if send == nil {
			// The model's operations, but none over a person's correction, and none over what a model
			// wrote before: a remembered description keeps its words, so the version keeps its fingerprint.
			accepted := unrecalled(m, unruled(m, rep.Accepted))
			if labelled, res := validate.Apply(m, accepted); res.OK() {
				m = labelled
				enh.described(accepted)
				labels = semantic.Remember(labels, extracted, rep.Accepted)
			}
		}
	}

	if failed == nil && o.Explain != nil {
		model := semantic.Answering(o.Explain.model())
		asked := parts
		if o.Explain.Again {
			asked = semantic.Memory{}
		}
		var asker semantic.Completer
		if plans := semantic.ExplainPlan(m, asked, o.Explain.Only, o.Explain.Limit); len(plans) > 0 {
			send := o.Explain.Consent.ask("explain", model, explainSends, plans, explainAnswer*int64(len(plans)))
			if send != nil && !errors.Is(send, ErrStopped) {
				return m, mem, enh.e, send
			}
			if send == nil {
				asker = semantic.New(o.Explain.model(), semantic.ExplainSchema(), semantic.ExplainMaxTokens, "low", nil)
			}
		}
		explained, remembered, xrep, err := semantic.ExplainSome(ctx, asker, model, m, asked, o.Explain.Only, o.Explain.Limit)
		if xrep.Attempts > 0 {
			enh.paid(xrep.Model, xrep.Cost, xrep.CostKnown)
			enh.e.Parts = xrep.Asked - len(xrep.Unanswered)
		}
		if err != nil {
			failed = fmt.Errorf("what each part does: %w", err)
		} else {
			m = explained
			parts = mergeMemory(parts, remembered)
			if xrep.Stopped != "" {
				failed = fmt.Errorf("what each part does: asking stopped %s — what was answered before is kept", xrep.Stopped)
			}
		}
	}

	if b, err := json.Marshal(labels); err == nil && len(labels) > 0 {
		mem.Labels = b
	}
	if b, err := json.Marshal(parts); err == nil && len(parts) > 0 {
		mem.Parts = b
	}
	if enh.sent {
		enh.e.At = time.Now().UTC().Truncate(time.Second)
	}
	return m, mem, enh.e, failed
}

// EnhanceOptions are what EnhanceModel writes, and what it remembers from before. A nil Label or Explain
// writes none of it; each asks its Consent before sending, as in Generate.
type EnhanceOptions struct {
	Label   *LabelOptions
	Explain *ExplainOptions
	// Memory is what was answered for this project before, as the last EnhanceModel returned it.
	Memory Memory
}

// Memory is what a project's model answered before — descriptions against what each was written about,
// each part's sentences against its facts — so a later version asks only about what changed. Opaque to
// the caller, which keeps it between versions, one per project; its JSON is the files Generate keeps
// in .archdoc/.
type Memory struct {
	Labels json.RawMessage `json:"labels,omitempty"`
	Parts  json.RawMessage `json:"parts,omitempty"`
}

// ErrNothingToEnhance is EnhanceModel asked to write nothing.
var ErrNothingToEnhance = errors.New("nothing to enhance: neither descriptions nor parts were asked for")

func labelModel(o *LabelOptions) string {
	if o.Model == "" {
		return LabelModel
	}
	return o.Model
}

// unruled drops the operations that would write over a person's correction: a value whose provenance is
// rules.yaml stays, whatever a model says.
func unruled(m core.Model, ops []core.Op) []core.Op {
	nodes := map[string]core.Node{}
	for _, n := range m.Nodes {
		nodes[n.ID] = n
	}
	edges := map[string]core.Edge{}
	for _, e := range m.Edges {
		edges[e.From+"\x00"+e.To] = e
	}
	var out []core.Op
	for _, op := range ops {
		ruled := false
		switch op.Kind {
		case core.SetDescription:
			if op.Target == core.SystemID {
				ruled = m.DescProv.Origin == core.Rules
			} else {
				ruled = nodes[op.Target].DescProv.Origin == core.Rules
			}
		case core.SetName:
			ruled = nodes[op.Target].NameProv.Origin == core.Rules
		case core.SetTechnology:
			ruled = nodes[op.Target].TechProv.Origin == core.Rules
		case core.SetEdgeLabel:
			ruled = edges[op.Target+"\x00"+op.To].LabelProv.Origin == core.Rules
		}
		if !ruled {
			out = append(out, op)
		}
	}
	return out
}

// undescribed says whether an element a label run describes — the system, a container, an external
// system or an actor — has no description yet.
func undescribed(m core.Model) bool {
	if m.Description == "" {
		return true
	}
	for _, n := range m.Nodes {
		if !n.Kind.Part() && n.Description == "" {
			return true
		}
	}
	return false
}

// unrecalled drops the operations that would reword a value a model wrote before: the remembered words
// stay, and only what had none is filled in.
func unrecalled(m core.Model, ops []core.Op) []core.Op {
	nodes := map[string]core.Node{}
	for _, n := range m.Nodes {
		nodes[n.ID] = n
	}
	edges := map[string]core.Edge{}
	for _, e := range m.Edges {
		edges[e.From+"\x00"+e.To] = e
	}
	var out []core.Op
	for _, op := range ops {
		var was core.Origin
		switch op.Kind {
		case core.SetDescription:
			if op.Target == core.SystemID {
				was = m.DescProv.Origin
			} else {
				was = nodes[op.Target].DescProv.Origin
			}
		case core.SetName:
			was = nodes[op.Target].NameProv.Origin
		case core.SetTechnology:
			was = nodes[op.Target].TechProv.Origin
		case core.SetEdgeLabel:
			was = edges[op.Target+"\x00"+op.To].LabelProv.Origin
		}
		if was != core.Semantic {
			out = append(out, op)
		}
	}
	return out
}
