package archdoc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// What Enhance with AI shows of the last time it ran (the platform's docs/local-version.md §14.3):
// "Enhanced with AI by Haiku, online · 24 Nov · $0.011", and what it wrote. Each run that sent
// anything adds one entry to EnhancedFile, newest first — written even when a later step failed, so
// what was paid for is always accounted for. Committed like the model, so a teammate's clone says it
// too; the run log beside it keeps every request.

// EnhancedFile holds the enhancements, newest first.
const EnhancedFile = stateDir + "/enhanced.json"

// keepEnhancements is how many are kept: enough to say when each model last wrote here.
const keepEnhancements = 20

// Enhancement is one run that asked a model.
type Enhancement struct {
	At time.Time `json:"at"`
	// Where AI ran: "online" or "local", a model on that machine.
	Where string `json:"where"`
	// Provider is whose API answered online: "anthropic", "openai" or "gemini". An entry written
	// before there were providers has none, and was Anthropic's.
	Provider string   `json:"provider,omitempty"`
	Models   []string `json:"models"`
	// Cost is what it cost in US dollars — zero on a local model; CostKnown is false when a model's
	// price is unknown.
	Cost      float64 `json:"cost"`
	CostKnown bool    `json:"cost_known"`
	// What it wrote: descriptions, what parts do, and whether the whole system.
	Descriptions int  `json:"descriptions,omitempty"`
	Parts        int  `json:"parts,omitempty"`
	System       bool `json:"system,omitempty"`
}

// ReadEnhancements is the repository's enhancements, newest first; none when it was never enhanced.
func ReadEnhancements(root string) ([]Enhancement, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(EnhancedFile)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Enhancement
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", EnhancedFile, err)
	}
	return list, nil
}

// enhancing gathers one run's enhancement as its paid runs finish.
type enhancing struct {
	e    Enhancement
	sent bool
}

func newEnhancing() *enhancing {
	c := semantic.Current()
	e := Enhancement{Where: c.Where, CostKnown: true, Models: []string{}}
	if c.Where == semantic.Online {
		e.Provider = c.Provider
	}
	return &enhancing{e: e}
}

// paid adds one paid run's model and cost, priced request by request where it ran.
func (x *enhancing) paid(model string, usd float64, known bool) {
	x.sent = true
	if model != "" && !slices.Contains(x.e.Models, model) {
		x.e.Models = append(x.e.Models, model)
	}
	x.e.Cost += usd
	x.e.CostKnown = x.e.CostKnown && known
}

// described counts the descriptions a label run's accepted operations wrote.
func (x *enhancing) described(ops []core.Op) {
	for _, op := range ops {
		if op.Kind == core.SetDescription {
			x.e.Descriptions++
		}
	}
}

// write adds the run's enhancement to the repository's, when it sent anything. A failure is said,
// not returned: the documentation is written already, and the run log keeps every request.
func (x *enhancing) write(root string, out io.Writer) {
	if !x.sent {
		return
	}
	x.e.At = time.Now().UTC().Truncate(time.Second)
	list, err := ReadEnhancements(root)
	if err != nil {
		list = nil
	}
	list = append([]Enhancement{x.e}, list...)
	if len(list) > keepEnhancements {
		list = list[:keepEnhancements]
	}
	b, _ := json.MarshalIndent(list, "", "  ")
	if err := write(root, EnhancedFile, string(b)+"\n"); err != nil {
		fmt.Fprintf(out, "the enhancement wasn't recorded in %s: %v\n", EnhancedFile, err)
	}
}
