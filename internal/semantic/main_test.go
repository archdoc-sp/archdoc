package semantic

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain keeps where AI runs out of the person's own settings: a choice made in their app must not
// change what a test sends, or where.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "archdoc-settings-")
	if err != nil {
		panic(err)
	}
	SettingsFile = func() (string, error) { return filepath.Join(dir, "settings.json"), nil }
	// Nor the keys in their terminal: which provider answers is the test's to say.
	os.Unsetenv(ProviderVar)
	for _, p := range Providers {
		os.Unsetenv(p.KeyVar)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
