package archdoc_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// TestMain keeps where AI runs out of the person's own settings: a choice made in their app must not
// change what a test sends, or where.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "archdoc-settings-")
	if err != nil {
		panic(err)
	}
	semantic.SettingsFile = func() (string, error) { return filepath.Join(dir, "settings.json"), nil }
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
