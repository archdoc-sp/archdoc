package semantic

import (
	"regexp"
	"strconv"
	"strings"
)

// The labels archdoc gives the model for the facts it may cite — "code:19", "svc:api", "feature:1" —
// are for citing, not for reading. A model sometimes writes them into its sentences anyway: "a
// draft (code:19)", "The main path is feature:1: seats are held…". Unlabel takes them out of what an
// explanation says, wherever it is said; the citations stay where they belong, beside the sentence.

// labelToken is one label as the facts give it: an evidence excerpt (code:19, readme:3, test:4), an
// element (svc:api, ext:stripe, cmp:api/orders, table:orders), a route with its method and path, a
// feature by number, or S, what the repository says it is.
var labelToken = regexp.MustCompile(`^(?:(?:code|readme|doc|docs|test|tests|svc|ext|cmp|app|table|job|page|cmd|feature|concept|area|chain|flow):[^\s,]+|route:.+|S)$`)

// bareFeature is a feature named by its number outside brackets: "The main path is feature:1:".
var bareFeature = regexp.MustCompile(`\bfeature:(\d+)\b`)

// unlabel is a sentence without the labels in it: a bracketed group of labels — or of the sentence's
// own cites — taken out, a feature named by its number named by its name.
func unlabel(text string, cites []string, features []Group) string {
	if text == "" {
		return text
	}
	known := map[string]bool{}
	for _, id := range cites {
		known[id] = true
	}
	out := labelGroup.ReplaceAllStringFunc(text, func(g string) string {
		inner := labelGroup.FindStringSubmatch(g)[1]
		for _, id := range strings.Split(inner, ",") {
			id = strings.TrimSpace(id)
			if !known[id] && !labelToken.MatchString(id) {
				return g
			}
		}
		return ""
	})
	out = bareFeature.ReplaceAllStringFunc(out, func(m string) string {
		n, err := strconv.Atoi(strings.TrimPrefix(m, "feature:"))
		if err != nil || n < 1 || n > len(features) || features[n-1].Name == "" {
			return m
		}
		return features[n-1].Name
	})
	return strings.Join(strings.Fields(strings.NewReplacer(" ,", ",", " .", ".", " ;", ";", " :", ":").Replace(out)), " ")
}

// Unlabel takes the facts' labels out of everything the interpretation says: the thesis, each
// feature, its process and its steps, what supports them, the concepts and areas, the scenarios, the
// review, the notes and what was left out. Idempotent: an interpretation with none is unchanged.
func (it *Interpretation) Unlabel() {
	if it == nil {
		return
	}
	f := it.Features
	claim := func(c *Claim) {
		if c != nil {
			c.Text = unlabel(c.Text, c.Cites, f)
		}
	}
	claim(&it.Thesis)
	groups := func(gs []Group) {
		for i := range gs {
			gs[i].Says = unlabel(gs[i].Says, nil, f)
			if p := gs[i].Process; p != nil {
				claim(&p.Overview)
				claim(p.Fails)
				claim(p.Background)
				for j := range p.Steps {
					p.Steps[j].Text = unlabel(p.Steps[j].Text, nil, f)
				}
			}
		}
	}
	groups(it.Features)
	groups(it.Concepts)
	groups(it.Areas)
	for i := range it.Supporting {
		it.Supporting[i].What = unlabel(it.Supporting[i].What, nil, f)
	}
	for i := range it.Scenarios {
		for j := range it.Scenarios[i].Steps {
			it.Scenarios[i].Steps[j].Text = unlabel(it.Scenarios[i].Steps[j].Text, nil, f)
		}
	}
	for i := range it.Review {
		it.Review[i].Text = unlabel(it.Review[i].Text, it.Review[i].Cites, f)
	}
	for i := range it.Notes {
		it.Notes[i].Text = unlabel(it.Notes[i].Text, it.Notes[i].Cites, f)
	}
	for i := range it.LeftOut {
		it.LeftOut[i].Text = unlabel(it.LeftOut[i].Text, nil, f)
		it.LeftOut[i].Now = unlabel(it.LeftOut[i].Now, nil, f)
	}
}
