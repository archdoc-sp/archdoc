package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/recent"
	"github.com/cruzambrociogl/archdoc/internal/render"
)

// The projects list's actions (the platform's docs/local-version.md §6): Add a project, through a
// folder picker of archdoc's own — a web page cannot learn a folder's path, so this machine's archdoc
// lists folders and the app shows them — Show in folder, and Share with your team, which hands a
// repository to the platform's setup. Each is an action behind the session token: folder names go to
// a page on this machine only, and only from the home folder down.

// Adder documents the folder at path as `archdoc <path>` does — a repository, or each one in a
// folder of them — and remembers it; it returns the place's root, what the list knows it by. This
// package cannot run the pipeline; package server gives it.
type Adder func(ctx context.Context, path string, log io.Writer) (root string, err error)

// Remover is Remove archdoc's files, which this package cannot run — package archdoc does, and
// package server gives it: what would go from the repository at root, archdoc's own files and apart
// from them a person's, and whether there is a Trash; then taking them, a person's too when yours,
// into the Trash — the paths moved and the folder they went to.
type Remover struct {
	Removable func(root string) (ours, yours []string, trash bool, err error)
	Remove    func(root string, yours bool) (moved []string, to string, err error)
}

// ErrNothingHere is an Adder's answer for a folder with nothing archdoc can document.
var ErrNothingHere = errors.New("nothing to document")

// platformVar names where the platform is, as CI's publishing reads it (ci/publish.sh).
const platformVar = "ARCHDOC_URL"

// devPlatform is the platform until archdoc is published: the one in its Dev Container. On the first
// release this becomes the published address, as CI's default already is.
const devPlatform = "http://localhost:5173"

// platform is where Share with your team goes.
func platform() string {
	if u := strings.TrimRight(strings.TrimSpace(os.Getenv(platformVar)), "/"); u != "" {
		return u
	}
	return devPlatform
}

// shareURL is the platform's setup for the repository at root, its fields filled in — or "" when
// its remote is on no provider the platform publishes from CI.
func shareURL(root string) string {
	web := render.WebAddress(render.Remote(root))
	host, repo, ok := strings.Cut(strings.TrimPrefix(web, "https://"), "/")
	if !ok || repo == "" {
		return ""
	}
	provider := map[string]string{"github.com": "github", "gitlab.com": "gitlab", "bitbucket.org": "bitbucket"}[host]
	if provider == "" {
		return ""
	}
	q := url.Values{"provider": {provider}, "repository": {repo}, "name": {filepath.Base(root)}}
	return platform() + "/o/new/project?" + q.Encode()
}

// pickable is one entry of the picker.
type pickable struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Kind is "repository" (it has .git), "system" (it holds repositories) or "folder".
	Kind  string `json:"kind"`
	Repos int    `json:"repos,omitempty"`
	// Listed is the id of the place it is on the projects list as, if it is.
	Listed string `json:"listed,omitempty"`
}

// homeDir is the top of what the picker shows. A variable, so a test can give it a folder of its own.
var homeDir = os.UserHomeDir

// within is path cleaned, if it is the home folder or under it.
func within(path string) (string, string, bool) {
	home, err := homeDir()
	if err != nil {
		return "", "", false
	}
	home = filepath.Clean(home)
	if path == "" {
		return home, home, true
	}
	p := filepath.Clean(path)
	if !filepath.IsAbs(p) {
		return "", "", false
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		p = real
	}
	if realHome, err := filepath.EvalSymlinks(home); err == nil {
		home = realHome
	}
	if p != home && !strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "", "", false
	}
	return p, home, true
}

// isGitDir is whether dir has a .git — a folder, or the file a worktree or submodule has.
func isGitDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// folders lists the folders in path — the home folder when none is given — each with what it is
// and whether it is on the list. Hidden folders are left out.
func folders(path string) (map[string]any, error) {
	dir, home, ok := within(path)
	if !ok {
		return nil, errOutside
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	listed := map[string]string{}
	if list, err := recent.List(); err == nil {
		for _, p := range list {
			listed[p.Path] = recent.ID(p.Path)
		}
	}
	out := []pickable{}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || !e.IsDir() && e.Type()&os.ModeSymlink == 0 {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if st, err := os.Stat(p); err != nil || !st.IsDir() {
			continue
		}
		f := pickable{Name: e.Name(), Path: p, Kind: "folder", Listed: listed[p]}
		if isGitDir(p) {
			f.Kind = "repository"
		} else if children, err := os.ReadDir(p); err == nil {
			for _, c := range children {
				if c.IsDir() && !strings.HasPrefix(c.Name(), ".") && isGitDir(filepath.Join(p, c.Name())) {
					f.Repos++
				}
			}
			if f.Repos > 0 {
				f.Kind = "system"
			}
		}
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	res := map[string]any{"path": dir, "shown": shown(dir, home), "folders": out, "listed": listed[dir]}
	if dir != home {
		res["up"] = filepath.Dir(dir)
	}
	return res, nil
}

var errOutside = errors.New("archdoc lists folders from your home folder down")

// shownPath is path from ~ when it is under the home folder, else as it is.
func shownPath(path string) string {
	home, err := homeDir()
	if err != nil {
		return path
	}
	home = filepath.Clean(home)
	if path == home || strings.HasPrefix(path, home+string(filepath.Separator)) {
		return shown(path, home)
	}
	return path
}

// shown is a path as a person writes it: ~ for the home folder.
func shown(path, home string) string {
	if path == home {
		return "~"
	}
	return "~" + string(filepath.Separator) + strings.TrimPrefix(path, home+string(filepath.Separator))
}

// reveal opens a folder in the system's file manager: Show in folder. A variable, so a test opens
// nothing.
var reveal = func(path string) error {
	name := map[string]string{"darwin": "open", "windows": "explorer"}[runtime.GOOS]
	if name == "" {
		name = "xdg-open"
	}
	return exec.Command(name, path).Start()
}

// registerProjects adds the projects list's actions to Home's mux. add is nil where nothing can be
// documented from the app: Add a project is then refused.
func registerProjects(mux *http.ServeMux, token string, add Adder, forgetHandler func(id string)) {
	mux.HandleFunc("/api/home/folders", gated(token, func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Path string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			refuse(w, http.StatusBadRequest, "the body names no folder")
			return
		}
		out, err := folders(body.Path)
		switch {
		case errors.Is(err, errOutside):
			refuse(w, http.StatusForbidden, err.Error())
		case err != nil:
			refuse(w, http.StatusBadRequest, "that folder can’t be read: "+err.Error())
		default:
			send(w, out)
		}
	}))
	mux.HandleFunc("/api/home/add", gated(token, func(w http.ResponseWriter, r *http.Request) {
		if add == nil {
			refuse(w, http.StatusForbidden, "adding a project isn’t possible here — run archdoc <path> in a terminal")
			return
		}
		var body struct{ Path string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Path == "" {
			refuse(w, http.StatusBadRequest, "the body names no folder")
			return
		}
		dir, _, ok := within(body.Path)
		if !ok {
			refuse(w, http.StatusForbidden, errOutside.Error())
			return
		}
		var log bytes.Buffer
		root, err := add(r.Context(), dir, &syncWriter{w: &log})
		switch {
		case errors.Is(err, ErrNothingHere):
			refuse(w, http.StatusUnprocessableEntity, strings.TrimSuffix(err.Error(), ".")+".")
		case err != nil:
			fail(w, err)
		default:
			forgetHandler(recent.ID(root)) // read afresh: it may have been a place before
			send(w, map[string]any{"id": recent.ID(root), "root": root})
		}
	}))
	mux.HandleFunc("/api/home/reveal", gated(token, func(w http.ResponseWriter, r *http.Request) {
		var body struct{ ID string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			refuse(w, http.StatusBadRequest, "the body names no place")
			return
		}
		p, ok := placeOf(body.ID)
		if !ok {
			notFound(w, "no such place")
			return
		}
		if err := reveal(p.Path); err != nil {
			fail(w, err)
			return
		}
		send(w, map[string]any{"shown": body.ID})
	}))
}
