package serve

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/store"
)

func TestStaticNames(t *testing.T) {
	cases := map[string]string{
		"/api/summary":                        "data/summary.json",
		"/api/scene?view=container&version=3": "data/scene@version=3,view=container.json",
		"/api/scene?version=3&view=container": "data/scene@version=3,view=container.json",
		"/api/svg?view=context":               "data/svg@view=context.svg",
		"/api/overview":                       "data/overview.json",
		"/api/overview?format=svg":            "data/overview@format=svg.svg",
		"/api/docs/index.generated.md":        "data/docs/index.generated.md",
		"/api/diff?from=1&to=2":               "data/diff@from=1,to=2.json",
		// A component view's name holds an element ID, escaped as the query carries it.
		"/api/scene?view=component%3Aapp%3Apackages%2Fcli": "data/scene@view=component~app~packages_cli.json",
	}
	for in, want := range cases {
		if got := StaticName(in); got != want {
			t.Errorf("StaticName(%q) = %q, want %q", in, got, want)
		}
	}
}

// The published site carries everything the app reads for the latest version and its baseline,
// says it is published, and nothing in it names a path on the publisher's machine.
func TestExportIsCompleteAndCarriesNoLocalPath(t *testing.T) {
	root := repo(t)
	files, err := Export(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"data/session.json", "data/summary.json", "data/versions.json", "data/model.json",
		"data/scene@view=container.json", "data/scene@view=context.json", "data/svg@view=container.svg",
		"data/diff@from=1,to=2.json", "data/scene@version=1,view=container.json",
		"data/model@version=1.json", "data/model@version=2.json", "data/docs.json",
		"data/docs/index.generated.md", "data/completeness.json", "data/questions@section=1.json",
		"data/rules.json", "data/views.json", "data/runs.json",
	} {
		if _, ok := files[want]; !ok {
			t.Errorf("the published site has no %s", want)
		}
	}
	var sess struct {
		Mode string `json:"mode"`
	}
	json.Unmarshal(files["data/session.json"], &sess)
	if sess.Mode != "published" {
		t.Errorf("session mode %q", sess.Mode)
	}
	for name, b := range files {
		if bytes.Contains(b, []byte(root)) {
			t.Errorf("%s names the publisher's machine (%s)", name, root)
		}
	}
	if _, ok := files["data/runs_1.json"]; ok {
		t.Error("a run's payload was published; only the summary should travel")
	}
}

// The team's chapters go into a PDF made on this machine, never into a published site: its export
// does not ask for them, so a site built anywhere carries none of their writing.
func TestExportCarriesNoTeamChapter(t *testing.T) {
	root := repo(t)
	mine := "This sentence is mine."
	os.WriteFile(filepath.Join(root, docsDir, "04-solution-strategy.md"), []byte(mine), 0o644)
	files, err := Export(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		if strings.Contains(name, "yours") || bytes.Contains(b, []byte(mine)) {
			t.Errorf("the published site carries the team's chapter in %s", name)
		}
	}
}

// A fresh clone in CI has no history.db — it is never committed — but does have the committed
// model.json. The site is built from that, as one version, with nothing regenerated.
func TestExportFromTheCommittedRecordAlone(t *testing.T) {
	root := repo(t)
	h, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := h.Latest()
	h.Close()
	b, _ := json.Marshal(v.Model)
	os.WriteFile(filepath.Join(root, ".archdoc", "model.json"), b, 0o644)
	os.Remove(filepath.Join(root, store.File))

	files, err := Export(root, 0)
	if err != nil {
		t.Fatalf("export without history: %v", err)
	}
	var sum struct {
		Versions int `json:"versions"`
	}
	json.Unmarshal(files["data/summary.json"], &sum)
	if sum.Versions != 1 {
		t.Errorf("built from model.json: %d versions, want 1", sum.Versions)
	}
	if _, ok := files["data/scene@view=container.json"]; !ok {
		t.Error("no scene in a site built from model.json")
	}

	// With neither, it says what is missing.
	os.Remove(filepath.Join(root, ".archdoc", "model.json"))
	if _, err := Export(root, 0); err == nil || !strings.Contains(err.Error(), "model.json") {
		t.Errorf("export with nothing to build from: %v", err)
	}
}

// A published site carries the diagrams its documents show — a document names container.svg, and
// the site has it beside the document — and leaves out one named but never generated.
func TestExportCarriesTheDiagramsTheDocumentsShow(t *testing.T) {
	root := repo(t)
	dir := filepath.Join(root, docsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := "# Containers\n\n![The containers](container.svg)\n\n<img src=\"ghost.svg\">\n"
	if err := os.WriteFile(filepath.Join(dir, "05-building-block-view.generated.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "container.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := Export(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["data/docs/container.svg"]; !ok {
		t.Error("the site lacks container.svg, which a document shows")
	}
	if _, ok := files["data/docs/ghost.svg"]; ok {
		t.Error("the site has ghost.svg, which was never generated")
	}
}
