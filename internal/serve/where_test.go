package serve

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
	"github.com/cruzambrociogl/archdoc/internal/store"
)

// What the button shows, read from the repository alone: the enhancements so far, what AI wrote of
// the latest version and which model wrote each — descriptions by Haiku, a part by a model on this
// machine, the whole system for this architecture — and the part nothing has been written about.
func TestTheButtonSaysWhatAIWroteAndWhatIsMissing(t *testing.T) {
	root := t.TempDir()
	p := func(f string) core.Provenance { return core.Provenance{File: f, Line: 1} }
	part := func(name string) core.Node {
		return core.Node{ID: "cmp:api/" + name, Name: name, Kind: core.Component, Parent: "svc:api", Dir: "api/" + name,
			Files: []string{"api/" + name + "/a.go", "api/" + name + "/b.go"}, Lines: 60, Prov: p("api/" + name + "/a.go")}
	}
	route := func(name string) core.Entry {
		return core.Entry{ID: "route:api GET /" + name, Kind: "http", Method: "GET", Path: "/" + name, Handler: name + ".List",
			Container: "svc:api", Component: "cmp:api/" + name, Prov: p("api/" + name + "/a.go")}
	}
	m := core.Model{Name: "shop",
		Nodes: []core.Node{
			{ID: "svc:api", Name: "api", Kind: core.Application, Description: "Serves the shop's API.",
				DescProv: core.Provenance{Origin: core.Semantic, Note: semantic.Haiku}, Prov: p("compose.yml")},
			part("orders"), part("billing"),
		},
		Entries: []core.Entry{route("orders"), route("billing")},
	}
	claims := []core.Claim{{Text: "Lists the orders.", Facts: []string{"handles GET /orders"}, Cites: []core.Provenance{p("api/orders/a.go")}}}
	m.Explanations = []core.Explanation{{Element: "cmp:api/orders", Claims: claims, Prov: core.Provenance{Origin: core.Semantic, Note: "gpt-oss:20b"}}}

	h, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.Save(m, nil, "abc123", "test"); err != nil {
		t.Fatal(err)
	}
	v, err := h.Latest()
	h.Close()
	if err != nil {
		t.Fatal(err)
	}
	put := func(name string, v any) {
		b, _ := json.Marshal(v)
		if err := os.WriteFile(filepath.Join(root, ".archdoc", name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fp := semantic.Fingerprint(semantic.ComponentFacts(m, "cmp:api/orders"))
	put(memoryFile, semantic.Memory{fp: {Element: "cmp:api/orders", Claims: claims, Model: "gpt-oss:20b"}})
	put(interpretationFile, map[string]any{"fingerprint": v.Fingerprint, "features": []any{map[string]any{}}, "review": []any{},
		"calls": []any{map[string]any{"model": semantic.Haiku}, map[string]any{"model": semantic.Haiku}}})
	put(enhancedFile, []any{map[string]any{"at": "2026-11-24T14:02:00Z", "where": "online", "models": []string{semantic.Haiku}, "cost": 0.011, "cost_known": true}})

	s, err := New(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/ai/enhanced", nil)
	req.Host = "localhost:7474"
	s.ServeHTTP(rec, req)
	var got struct {
		History      []map[string]any
		Descriptions struct {
			Count int
			By    map[string]int
		}
		Parts struct {
			Count, Of int
			By        map[string]int
		}
		System struct {
			Current  bool
			By       []string
			Features int
		}
		Missing struct {
			Parts []map[string]string
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(got.History) != 1 || got.History[0]["cost"] != 0.011 {
		t.Errorf("history: %+v", got.History)
	}
	if got.Descriptions.Count != 1 || got.Descriptions.By[semantic.Haiku] != 1 {
		t.Errorf("descriptions: %+v", got.Descriptions)
	}
	if got.Parts.Count != 1 || got.Parts.Of != 2 || got.Parts.By["gpt-oss:20b"] != 1 {
		t.Errorf("parts: %+v", got.Parts)
	}
	if !got.System.Current || !slices.Equal(got.System.By, []string{semantic.Haiku}) || got.System.Features != 1 {
		t.Errorf("the whole system: %+v", got.System)
	}
	if len(got.Missing.Parts) != 1 || got.Missing.Parts[0]["name"] != "billing" {
		t.Errorf("missing: %+v", got.Missing.Parts)
	}
}
