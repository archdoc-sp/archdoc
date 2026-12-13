package render

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A data view's arrows are foreign keys, and its key says so. Mermaid's line names the columns that
// hold the key, and is drawn optional when every one of them may be empty.
func TestDataViewKeysAndLines(t *testing.T) {
	m := core.Model{Name: "x",
		Nodes: []core.Node{
			{ID: "app:api", Name: "api", Kind: core.Application, Evidence: core.Declared},
			{ID: "tbl:api/users", Name: "users", Kind: core.Table, Parent: "app:api", Evidence: core.Declared,
				Columns: []core.Column{{Name: "id", Type: "bigint", Primary: true}}},
			{ID: "tbl:api/posts", Name: "posts", Kind: core.Table, Parent: "app:api", Evidence: core.Declared,
				Columns: []core.Column{
					{Name: "author_id", Type: "bigint", References: "tbl:api/users"},
					{Name: "editor_id", Type: "bigint", References: "tbl:api/users", Nullable: true},
				}},
			{ID: "tbl:api/drafts", Name: "drafts", Kind: core.Table, Parent: "app:api", Evidence: core.Declared,
				Columns: []core.Column{{Name: "post_id", Type: "bigint", References: "tbl:api/posts", Nullable: true}}},
		},
		Edges: []core.Edge{
			{From: "tbl:api/posts", To: "tbl:api/users", Label: "references", Prov: []core.Provenance{{File: "a.sql", Line: 4}}},
			{From: "tbl:api/posts", To: "tbl:api/users", Label: "references", Prov: []core.Provenance{{File: "a.sql", Line: 5}}},
			{From: "tbl:api/drafts", To: "tbl:api/posts", Label: "references", Prov: []core.Provenance{{File: "a.sql", Line: 8}}},
		},
	}
	view := dataView(m, "app:api")
	// Its key is crow's-foot notation's: the three ends, and the marks a table's columns carry.
	var styles []string
	for _, k := range KeyOf(view.Model) {
		styles = append(styles, k.Style)
	}
	if got := strings.Join(styles, " "); !strings.Contains(got, "erd-one erd-zero-one erd-zero-many erd-key") || strings.Contains(got, "arrow") {
		t.Errorf("a data view's key: %s", got)
	}
	// Its lines say what they are: the columns holding the key, one line per pair of tables.
	labels := map[string]string{}
	for _, e := range view.Model.Edges {
		labels[e.From] = e.Label
	}
	if len(view.Model.Edges) != 2 || labels["tbl:api/posts"] != "author_id, editor_id" || labels["tbl:api/drafts"] != "post_id" {
		t.Errorf("lines %+v", view.Model.Edges)
	}
	out := Mermaid(view.Model, false)
	for _, want := range []string{
		`posts }o--|| users : "author_id, editor_id"`, // one column must be filled: every post has a user
		`drafts }o--o| posts : "post_id"`,             // the only column may be empty
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}
