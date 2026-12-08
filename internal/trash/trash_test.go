package trash

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Files and folders move into one folder in the Trash, each in its place, with the note; a second
// move of the same name gets a folder of its own.
func TestMoveKeepsPlacesAndNames(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	write(t, filepath.Join(root, ".archdoc", "model.json"), "{}")
	write(t, filepath.Join(root, "docs", "architecture", "context.svg"), "<svg/>")
	write(t, filepath.Join(root, "docs", "product.md"), "mine")

	folder, err := Move(bin, root, []string{".archdoc", "docs/architecture/context.svg"}, "shop — archdoc files", "what these are", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(folder) != "shop — archdoc files" {
		t.Errorf("the folder: %s", folder)
	}
	for _, p := range []string{".archdoc/model.json", "docs/architecture/context.svg", "About these files.txt"} {
		if _, err := os.Stat(filepath.Join(folder, p)); err != nil {
			t.Errorf("%s is not in the Trash: %v", p, err)
		}
	}
	for _, p := range []string{".archdoc", "docs/architecture/context.svg"} {
		if _, err := os.Stat(filepath.Join(root, p)); !os.IsNotExist(err) {
			t.Errorf("%s is still in the repository", p)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(root, "docs", "product.md")); string(b) != "mine" {
		t.Error("a file that wasn't named was touched")
	}

	write(t, filepath.Join(root, ".archdoc", "model.json"), "{}")
	again, err := Move(bin, root, []string{".archdoc"}, "shop — archdoc files", "", time.Now())
	if err != nil || filepath.Base(again) != "shop — archdoc files 2" {
		t.Errorf("the second folder: %s %v", again, err)
	}
}

// A move that fails partway puts back what had moved, and leaves nothing in the Trash.
func TestAFailedMoveChangesNothing(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	write(t, filepath.Join(root, ".archdoc", "model.json"), "{}")
	if _, err := Move(bin, root, []string{".archdoc", "docs/architecture/missing.svg"}, "shop — archdoc files", "note", time.Now()); err == nil {
		t.Fatal("moving a file that isn't there succeeded")
	}
	if _, err := os.Stat(filepath.Join(root, ".archdoc", "model.json")); err != nil {
		t.Errorf("what had moved did not come back: %v", err)
	}
	if left, _ := os.ReadDir(bin); len(left) != 0 {
		t.Errorf("the Trash kept %d entries", len(left))
	}
}
