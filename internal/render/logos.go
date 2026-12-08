package render

import "github.com/cruzambrociogl/archdoc/internal/core"

// Logos are the logos of the technologies a C4 view's boxes run — the overview's, from the same
// catalog (marks.go): each box's, by its technology, and the drawing of each one used. archdoc's look
// draws them in the box's head, as the overview does; Classic C4 draws none.
type Logos struct {
	Of    map[string][]string `json:"of"`
	Marks map[string]Mark     `json:"marks"`
}

// LogosOf is the logos of a view's boxes. A person has none; an outside system takes its provider's.
func LogosOf(view core.Model) Logos {
	out := Logos{Of: map[string][]string{}, Marks: map[string]Mark{}}
	for _, n := range view.Nodes {
		if n.Kind == core.Actor || n.Kind == core.Table {
			continue
		}
		slugs := marksOf(n.Technology)
		if len(slugs) == 0 && n.Kind == core.External {
			if p := providerOf(n); p.slug != "" && marks[p.slug].path != "" {
				slugs = []string{p.slug}
			}
		}
		if len(slugs) == 0 {
			continue
		}
		out.Of[n.ID] = slugs
		for _, s := range slugs {
			if m, ok := marks[s]; ok {
				out.Marks[s] = Mark{m.title, m.hex, m.path}
			}
		}
	}
	return out
}
