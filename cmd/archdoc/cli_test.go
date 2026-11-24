package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc"
)

// cli runs archdoc as a script would — no one to ask — and returns what it printed and its exit code.
func cli(t *testing.T, args ...string) (string, int, error) {
	t.Helper()
	var out bytes.Buffer
	err := runIn(env{out: &out}, args)
	return out.String(), exitCode(err), err
}

// Help is there for every command, and asking for it is not an error.
func TestEveryCommandHasItsHelp(t *testing.T) {
	for _, c := range commands {
		if c.name == "help" || c.name == "version" {
			continue
		}
		for _, ask := range [][]string{{c.name, "--help"}, {"help", c.name}, {c.name, "-h"}} {
			out, code, err := cli(t, ask...)
			if code != 0 || !strings.HasPrefix(out, "usage: archdoc "+c.name) {
				t.Errorf("%v: exit %d, %v\n%s", ask, code, err, out)
			}
		}
	}
}

// Used wrongly is exit 2, with something to act on: the nearest command or flag, where a flag moved.
func TestMistakesAreUsageErrorsThatSayWhatToDo(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"genrate", "."}, `did you mean "generate"`},
		{[]string{"generate", "--verbsoe", "."}, "did you mean --verbose"},
		{[]string{"generate", "--label", "."}, "Enrich with AI"},
		{[]string{"generate", "--explain", "."}, "Enrich with AI"},
		{[]string{"generate", "--explain-gaps", "."}, "renamed: --gaps"},
		{[]string{"diff", ".", "HEAD", "--fromm", "x"}, "has no flag --fromm"},
		{[]string{"export", "."}, "--site"},
		// A command the app does now says where its work went.
		{[]string{"show", ".", "db"}, "open the part, route or file in the app"},
		{[]string{"label", "."}, "Enrich with AI"},
		{[]string{"library"}, "run archdoc on its own"},
		{[]string{"help", "history"}, "under Changes"},
		// A path that is not there is not taken for a command.
		{[]string{"./no-such-folder"}, ""},
	}
	for _, c := range cases {
		_, code, err := cli(t, c.args...)
		if c.want == "" {
			if code != 1 || err == nil || !strings.Contains(err.Error(), "no folder at") {
				t.Errorf("%v: exit %d, %v — want exit 1, no folder", c.args, code, err)
			}
			continue
		}
		if code != 2 || err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: exit %d, %v — want exit 2 saying %q", c.args, code, err, c.want)
		}
	}
}

// A command that writes is never given a path by default: run from the wrong folder, it would write
// there. Found on 9 Oct, when a bare 'archdoc generate' documented archdoc itself.
func TestWritingCommandsNeedAPath(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)
	os.WriteFile("app.py", []byte("print('hi')\n"), 0o644)
	for _, c := range []string{"generate", "interpret"} {
		_, code, err := cli(t, c)
		if code != 2 || !strings.Contains(err.Error(), "needs one") {
			t.Errorf("%s with no path: exit %d, %v", c, code, err)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("something was written: %v", entries)
	}
}

// A command that reads leaves a folder exactly as it found it — history included: opening the store
// creates it, which a read must not do.
func TestReadingCommandsWriteNothing(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.py"), []byte("print('hi')\n"), 0o644)
	for _, args := range [][]string{{"status", dir}, {"status", dir, "--json"}, {"mcp", dir, "--help"}} {
		cli(t, args...)
	}
	show(env{out: &bytes.Buffer{}}, []string{dir, "app"})
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("reading wrote into the repository: %v", entries)
	}
}

// The first archdoc <path> in a project creates rules.yaml, the corrections file, and says once what
// .archdoc/ is; it never overwrites the person's corrections, and says nothing the second time.
func TestTheFirstRunCreatesTheCorrectionsFile(t *testing.T) {
	root := gitFixture(t, "endpoints", "")
	out, code, err := cli(t, root)
	rules := filepath.Join(root, ".archdoc", "rules.yaml")
	if code != 0 || !exists(t, rules) || !strings.Contains(out, "Wrote .archdoc/") {
		t.Fatalf("exit %d, %v\n%s", code, err, out)
	}
	os.WriteFile(rules, []byte("rules: []\n"), 0o644)
	out, _, _ = cli(t, root)
	if b, _ := os.ReadFile(rules); string(b) != "rules: []\n" {
		t.Errorf("the corrections were overwritten:\n%s", out)
	}
	if strings.Contains(out, "Wrote .archdoc/") {
		t.Errorf("said again what .archdoc/ is:\n%s", out)
	}
}

// A paid run is never sent with no one to ask and no --yes, and a dry run shows the request and
// writes nothing — whatever key is set. Nothing here reaches the network.
func TestPaidRunsAskFirstAndDryRunsWriteNothing(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "not-a-real-key")
	root := copyFixture(t, "gateway")

	_, code, err := cli(t, "interpret", root)
	if code != 2 || !strings.Contains(err.Error(), "--yes") {
		t.Errorf("interpret with no one to ask: exit %d, %v", code, err)
	}
	out, code, _ := cli(t, "interpret", root, "--dry-run")
	if code != 0 || !strings.Contains(out, "[system]") || !strings.Contains(out, "Nothing sent, nothing written") {
		t.Errorf("interpret --dry-run: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(root, archdoc.DocsDir)); !os.IsNotExist(err) {
		t.Error("a refused or dry run wrote the documentation")
	}

	t.Setenv("ANTHROPIC_API_KEY", "")
	_, code, err = cli(t, "interpret", root, "--yes")
	if code != 1 || !strings.Contains(err.Error(), "ANTHROPIC_API_KEY") {
		t.Errorf("interpret with no key: exit %d, %v", code, err)
	}
}

// status says whether the documentation still matches the code — by structure, not by words.
func TestStatusSaysWhenTheCodeHasMoved(t *testing.T) {
	root := copyFixture(t, "gateway")
	gen(t, root)
	out, code, _ := cli(t, "status", root)
	if code != 0 || !strings.Contains(out, "the architecture is as documented") || !strings.Contains(out, "network        never used") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	compose := filepath.Join(root, "docker-compose.yml")
	b, _ := os.ReadFile(compose)
	os.WriteFile(compose, []byte(strings.Replace(string(b), "\n  db:", "\n  cache:\n    image: redis:7\n  db:", 1)), 0o644)
	out, _, _ = cli(t, "status", root)
	if !strings.Contains(out, "change(s) to the structure since") {
		t.Errorf("a new service did not show:\n%s", out)
	}
}

// show — archdoc mcp's show tool — finds a thing by id or name, lists what an ambiguous word
// matches, and fails on nothing.
func TestShowFindsWhatItIsAskedFor(t *testing.T) {
	root := copyFixture(t, "gateway")
	ask := func(args ...string) (string, int, error) {
		var out bytes.Buffer
		err := show(env{out: &out}, append([]string{root}, args...))
		return out.String(), exitCode(err), err
	}
	if _, code, err := ask("db"); code != 1 || !strings.Contains(err.Error(), "archdoc .") {
		t.Errorf("before it is documented: exit %d, %v", code, err)
	}
	gen(t, root)
	out, code, err := ask("svc:db")
	if code != 0 || !strings.Contains(out, "db  [datastore") || !strings.Contains(out, "docker-compose.yml:") {
		t.Errorf("by id: exit %d, %v\n%s", code, err, out)
	}
	if out, code, _ := ask("DB"); code != 0 || !strings.Contains(out, "id svc:db") {
		t.Errorf("by name, any case: exit %d\n%s", code, out)
	}
	if _, code, _ := ask("no-such-thing"); code != 1 {
		t.Errorf("nothing found: exit %d", code)
	}
	if out, code, _ := ask("svc:db", "--json"); code != 0 || !strings.Contains(out, `"element"`) {
		t.Errorf("--json: exit %d\n%s", code, out)
	}
}

// export --record writes one file a site can be built from elsewhere, and says what is in it; it
// needs generate first, and makes one thing at a time.
func TestExportRecordWritesTheRecord(t *testing.T) {
	root := copyFixture(t, "repo")
	if _, code, err := cli(t, "export", root, "--record"); code == 0 || err == nil || !strings.Contains(err.Error(), "archdoc generate") {
		t.Errorf("a record before generate: exit %d, %v", code, err)
	}
	gen(t, root)
	out, code, err := cli(t, "export", root, "--record")
	if code != 0 {
		t.Fatalf("export --record: exit %d, %v", code, err)
	}
	if !strings.Contains(out, archdoc.RecordFile) || !strings.Contains(out, "none of the code") {
		t.Errorf("export --record said %q", out)
	}
	f, err := os.Open(filepath.Join(root, archdoc.RecordFile))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := archdoc.ReadRecord(f); err != nil {
		t.Errorf("the record written does not read back: %v", err)
	}
	if _, code, _ := cli(t, "export", root, "--record", "--site"); code != 2 {
		t.Errorf("--record and --site together: exit %d, want 2", code)
	}
}
