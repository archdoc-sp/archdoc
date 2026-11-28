package archdoc_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc"
)

// Remove archdoc's files: what archdoc wrote and no one changed goes to the Trash; what a person
// wrote — a chapter written in, a saved layout — stays until asked for, and a person's own file
// beside them never goes. Nothing is deleted.
func TestRemoveTakesOnlyWhatArchdocWroteUnlessAsked(t *testing.T) {
	dir, bin := shop(t), t.TempDir()
	if _, err := archdoc.Init(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := archdoc.Generate(context.Background(), dir, archdoc.GenerateOptions{History: true}); err != nil {
		t.Fatal(err)
	}
	docs := filepath.Join(dir, "docs", "architecture")
	var chapters []string
	entries, _ := os.ReadDir(docs)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") && !strings.HasSuffix(e.Name(), ".generated.md") {
			chapters = append(chapters, e.Name())
		}
	}
	if len(chapters) < 2 {
		t.Fatalf("the shop's documents have %d chapters: %v", len(chapters), chapters)
	}
	written := "docs/architecture/" + chapters[0]
	untouched := "docs/architecture/" + chapters[1]
	put := func(rel, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(written, "# What we are building\n\nA shop, written by its team.\n")
	put(".archdoc/layout.yaml", "views: {}\n")
	put("docs/architecture/whiteboard.svg", "<svg/>") // the team's own picture
	put("docs/architecture/notes.md", "ours")

	r, err := archdoc.Removable(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{".archdoc/history.db", ".archdoc/model.json", ".archdoc/rules.yaml", "docs/architecture/context.svg", "docs/architecture/index.generated.md", untouched} {
		if !slices.Contains(r.Ours, p) {
			t.Errorf("archdoc's files leave out %s: %v", p, r.Ours)
		}
	}
	if want := []string{".archdoc/layout.yaml", written}; !slices.Equal(r.Yours, want) {
		t.Errorf("yours: %v, want %v", r.Yours, want)
	}
	for _, p := range append(r.Ours, r.Yours...) {
		if strings.HasSuffix(p, "whiteboard.svg") || strings.HasSuffix(p, "notes.md") {
			t.Errorf("a file archdoc did not write is offered: %s", p)
		}
	}

	gone, err := archdoc.Remove(dir, archdoc.RemoveOptions{Trash: bin})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(gone.To) != filepath.Base(dir)+" — archdoc files" {
		t.Errorf("the folder in the Trash: %s", gone.To)
	}
	for _, p := range []string{".archdoc/history.db", "docs/architecture/context.svg", untouched, "About these files.txt"} {
		if _, err := os.Stat(filepath.Join(gone.To, p)); err != nil {
			t.Errorf("%s is not in the Trash", p)
		}
	}
	for _, p := range []string{".archdoc/layout.yaml", written, "docs/architecture/whiteboard.svg", "docs/architecture/notes.md"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("%s went, and was not to", p)
		}
	}
	for _, p := range []string{".archdoc/history.db", "docs/architecture/context.svg", untouched} {
		if _, err := os.Stat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Errorf("%s is still there", p)
		}
	}

	// Asked for, the rest goes too — .archdoc/ whole — and the team's own files still stay.
	if r, _ := archdoc.Removable(dir); r.Ours == nil || len(r.Ours) != 0 || len(r.Yours) != 2 {
		t.Errorf("after the first: ours %v, yours %v", r.Ours, r.Yours)
	}
	all, err := archdoc.Remove(dir, archdoc.RemoveOptions{Trash: bin, Yours: true})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(all.Paths, []string{".archdoc", written}) || filepath.Base(all.To) != filepath.Base(dir)+" — archdoc files 2" {
		t.Errorf("the second: %v to %s", all.Paths, all.To)
	}
	if _, err := os.Stat(filepath.Join(dir, ".archdoc")); !os.IsNotExist(err) {
		t.Error(".archdoc is still there")
	}
	left, _ := os.ReadDir(docs)
	var names []string
	for _, e := range left {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"notes.md", "whiteboard.svg"}) {
		t.Errorf("docs/architecture keeps %v, want only the team's own files", names)
	}
	if again, err := archdoc.Remove(dir, archdoc.RemoveOptions{Trash: bin, Yours: true}); err != nil || again.To != "" {
		t.Errorf("nothing left to remove: %+v %v", again, err)
	}
}
