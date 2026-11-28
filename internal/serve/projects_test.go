package serve

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/recent"
)

// projectsHome is Home with a home folder and a list of its own, add as its Adder, and rm, given,
// as its Remover.
func projectsHome(t *testing.T, add Adder, rm ...*Remover) (home string, do func(path, body string, gate bool) *httptest.ResponseRecorder) {
	t.Helper()
	file, was := filepath.Join(t.TempDir(), "recent.json"), recent.File
	recent.File = func() (string, error) { return file, nil }
	home, wasHome := t.TempDir(), homeDir
	home, _ = filepath.EvalSymlinks(home)
	homeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { recent.File, homeDir = was, wasHome })

	var remover *Remover
	if len(rm) > 0 {
		remover = rm[0]
	}
	h := newHome(nil, add, remover, nil)
	call := func(method, path, body string, header map[string]string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = "localhost:7474"
		for k, v := range header {
			req.Header.Set(k, v)
		}
		h.ServeHTTP(rec, req)
		return rec
	}
	var session struct{ Token string }
	json.Unmarshal(call("GET", "/api/session", "", nil).Body.Bytes(), &session)
	return home, func(path, body string, gate bool) *httptest.ResponseRecorder {
		header := map[string]string{}
		if gate {
			header = map[string]string{"Origin": "http://localhost:7474", TokenHeader: session.Token}
		}
		return call("POST", path, body, header)
	}
}

func mkdir(t *testing.T, parts ...string) string {
	t.Helper()
	p := filepath.Join(parts...)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// The picker lists the home folder's folders — what each is, and whether it is on the list — never
// a hidden one, and nothing above the home folder; only behind the gate.
func TestThePickerListsFoldersFromHomeDown(t *testing.T) {
	home, do := projectsHome(t, nil)
	mkdir(t, home, "code", "shop", "api", ".git")
	mkdir(t, home, "code", "shop", "web", ".git")
	photo := mkdir(t, home, "code", "photo-app")
	mkdir(t, photo, ".git")
	mkdir(t, home, "code", "old-scripts")
	mkdir(t, home, "code", ".cache")
	recent.Touch(photo, time.Now())

	if rec := do("/api/home/folders", `{}`, false); rec.Code != http.StatusForbidden {
		t.Errorf("without the gate: %d", rec.Code)
	}
	type listing struct {
		Path, Shown, Up, Listed string
		Folders                 []pickable
	}
	list := func(body string) (listing, int) {
		rec := do("/api/home/folders", body, true)
		var l listing
		json.Unmarshal(rec.Body.Bytes(), &l)
		return l, rec.Code
	}
	top, code := list(`{}`)
	if code != 200 || top.Path != home || top.Shown != "~" || top.Up != "" || len(top.Folders) != 1 || top.Folders[0].Name != "code" {
		t.Fatalf("the home folder: %d %+v", code, top)
	}
	code1, _ := json.Marshal(map[string]string{"path": filepath.Join(home, "code")})
	in, _ := list(string(code1))
	got := map[string]string{}
	for _, f := range in.Folders {
		got[f.Name] = fmt.Sprintf("%s %d %v", f.Kind, f.Repos, f.Listed != "")
	}
	want := map[string]string{"photo-app": "repository 0 true", "shop": "system 2 false", "old-scripts": "folder 0 false"}
	if fmt.Sprint(got) != fmt.Sprint(want) || in.Up != home || in.Shown != filepath.Join("~", "code") {
		t.Errorf("~/code: %+v", in)
	}
	above, _ := json.Marshal(map[string]string{"path": filepath.Dir(home)})
	if _, code := list(string(above)); code != http.StatusForbidden {
		t.Errorf("above the home folder: %d", code)
	}
	if _, code := list(`{"path":"relative/path"}`); code != http.StatusForbidden {
		t.Errorf("a relative path: %d", code)
	}
}

// Add a project documents the folder chosen, through the Adder, and answers the place's id; a folder
// with nothing to document says so; nothing outside the home folder is added.
func TestAddAProject(t *testing.T) {
	var asked []string
	home, do := projectsHome(t, func(ctx context.Context, path string, log io.Writer) (string, error) {
		asked = append(asked, path)
		if strings.HasSuffix(path, "empty") {
			return "", fmt.Errorf("%w in %s", ErrNothingHere, path)
		}
		return path, recent.Touch(path, time.Now())
	})
	shop := mkdir(t, home, "shop")
	empty := mkdir(t, home, "empty")
	body := func(p string) string { b, _ := json.Marshal(map[string]string{"path": p}); return string(b) }

	if rec := do("/api/home/add", body(shop), false); rec.Code != http.StatusForbidden || len(asked) != 0 {
		t.Errorf("without the gate: %d, asked %v", rec.Code, asked)
	}
	rec := do("/api/home/add", body(shop), true)
	var out struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != 200 || out.ID != recent.ID(shop) {
		t.Fatalf("adding: %d %s", rec.Code, rec.Body)
	}
	if list, _ := recent.List(); len(list) != 1 || list[0].Path != shop {
		t.Errorf("the list: %+v", list)
	}
	if rec := do("/api/home/add", body(empty), true); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "nothing to document") {
		t.Errorf("nothing to document: %d %s", rec.Code, rec.Body)
	}
	if rec := do("/api/home/add", body(filepath.Dir(home)), true); rec.Code != http.StatusForbidden || len(asked) != 2 {
		t.Errorf("outside the home folder: %d, asked %v", rec.Code, asked)
	}

	// Where nothing can be documented from the app, adding is refused.
	_, off := projectsHome(t, nil)
	if rec := off("/api/home/add", body(shop), true); rec.Code != http.StatusForbidden {
		t.Errorf("with no Adder: %d", rec.Code)
	}
}

// Show in folder opens the place's folder, and only a place on the list.
func TestShowInFolder(t *testing.T) {
	home, do := projectsHome(t, nil)
	var revealed string
	was := reveal
	reveal = func(p string) error { revealed = p; return nil }
	t.Cleanup(func() { reveal = was })
	shop := mkdir(t, home, "shop")
	recent.Touch(shop, time.Now())

	if rec := do("/api/home/reveal", `{"id":"`+recent.ID(shop)+`"}`, true); rec.Code != 200 || revealed != shop {
		t.Errorf("show in folder: %d, opened %q", rec.Code, revealed)
	}
	if rec := do("/api/home/reveal", `{"id":"nope"}`, true); rec.Code != http.StatusNotFound {
		t.Errorf("a place not on the list: %d", rec.Code)
	}
	if got := shownPath(shop); got != filepath.Join("~", "shop") {
		t.Errorf("the card's path: %q", got)
	}
	if got := shownPath("/elsewhere/shop"); got != "/elsewhere/shop" {
		t.Errorf("a path outside the home folder: %q", got)
	}
}

// Share with your team is the platform's setup for the repository, filled in from its remote — and
// nothing for a remote the platform cannot publish from.
func TestShareNamesTheRepositoryOnItsProvider(t *testing.T) {
	t.Setenv(platformVar, "https://platform.example/")
	for remote, want := range map[string]string{
		"git@github.com:acme/shop.git":   "https://platform.example/o/new/project?name=shop&provider=github&repository=acme%2Fshop",
		"https://gitlab.com/acme/shop":   "https://platform.example/o/new/project?name=shop&provider=gitlab&repository=acme%2Fshop",
		"https://codeberg.org/acme/shop": "",
		"":                               "",
	} {
		root := filepath.Join(t.TempDir(), "shop")
		git := mkdir(t, root, ".git")
		if remote != "" {
			os.WriteFile(filepath.Join(git, "config"), []byte("[remote \"origin\"]\n\turl = "+remote+"\n"), 0o644)
		}
		if got := shareURL(root); got != want {
			t.Errorf("%q: %q, want %q", remote, got, want)
		}
	}
	t.Setenv(platformVar, "")
	if got := platform(); got != devPlatform {
		t.Errorf("with no %s: %s", platformVar, got)
	}
}

// Start over: behind the gate; what each repository would lose, archdoc's and a person's apart; a
// removal that fails leaves the project on the list; one that succeeds puts the files in the Trash,
// takes the project off the list, and reads it again — so it opens as on its first day.
func TestStartingAProjectOver(t *testing.T) {
	root := repo(t)
	var asked []string
	fail := true
	rm := &Remover{
		Removable: func(r string) ([]string, []string, bool, error) {
			return []string{".archdoc"}, nil, true, nil // nothing of a person's: an empty list, never null
		},
		Remove: func(r string, yours bool) ([]string, string, error) {
			asked = append(asked, fmt.Sprintf("remove %s %v", filepath.Base(r), yours))
			if fail {
				return nil, "", fmt.Errorf("%s is on another disk than the Trash, so its files can’t be moved there; nothing was moved", r)
			}
			return []string{".archdoc"}, "/Trash/shop — archdoc files", nil
		},
	}
	add := func(ctx context.Context, path string, log io.Writer) (string, error) {
		asked = append(asked, "read "+filepath.Base(path))
		return path, recent.Touch(path, time.Now().UTC())
	}
	_, do := projectsHome(t, add, rm)
	if err := recent.Touch(root, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	body := `{"id":"` + recent.ID(root) + `","yours":true}`

	if rec := do("/api/home/removable", body, false); rec.Code != http.StatusForbidden {
		t.Errorf("asking without the gate: %d", rec.Code)
	}
	rec := do("/api/home/removable", body, true)
	var said struct {
		Repos []struct {
			Name        string
			Ours, Yours []string
		}
		Trash bool
	}
	json.Unmarshal(rec.Body.Bytes(), &said)
	if rec.Code != 200 || len(said.Repos) != 1 || said.Repos[0].Name != filepath.Base(root) || !said.Trash ||
		len(said.Repos[0].Ours) != 1 || said.Repos[0].Yours == nil || len(said.Repos[0].Yours) != 0 {
		t.Fatalf("what would go: %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "null") {
		t.Errorf("a list the app reads as one is null: %s", rec.Body)
	}

	if rec := do("/api/home/start-over", body, true); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "another disk") {
		t.Errorf("a removal that fails: %d %s", rec.Code, rec.Body)
	}
	if list, _ := recent.List(); len(list) != 1 {
		t.Error("a failed removal took the project off the list")
	}

	fail = false
	rec = do("/api/home/start-over", body, true)
	var over struct {
		ID    string
		Moved int
		To    []string
	}
	json.Unmarshal(rec.Body.Bytes(), &over)
	if rec.Code != 200 || over.ID != recent.ID(root) || over.Moved != 1 || len(over.To) != 1 || over.To[0] != "/Trash/shop — archdoc files" {
		t.Fatalf("starting over: %d %s", rec.Code, rec.Body)
	}
	name := filepath.Base(root)
	if want := []string{"remove " + name + " true", "remove " + name + " true", "read " + name}; !slices.Equal(asked, want) {
		t.Errorf("asked %v, want %v: read again after the files went", asked, want)
	}
	if list, _ := recent.List(); len(list) != 1 || !list[0].Opened.IsZero() {
		t.Errorf("after starting over, the list: %+v — on it again, never opened", list)
	}
}
