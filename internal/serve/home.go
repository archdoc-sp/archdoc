package serve

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/recent"
	"github.com/cruzambrociogl/archdoc/internal/render"
	"github.com/cruzambrociogl/archdoc/internal/store"
	"github.com/cruzambrociogl/archdoc/internal/system"
)

// NewHome serves Home (platform-surface §5.3): the places this machine remembers — repositories,
// and folders of them — at /api/home, and each one's own API under /at/{id}/, as `archdoc serve`
// would serve it alone. Opening a place from Home is an action: it remembers each repository's
// version then, which is what "changed since you last looked" counts from.
func NewHome(up Updater) http.Handler { return newHome(up, nil, nil, nil) }

// newHome is Home, and — given stop — this machine's one archdoc, which another can ask to stop
// (machine.go). Its session names its process, so the archdoc that finds it knows it is the one
// that recorded itself. Given add, the app can add a project (projects.go); given rm, remove
// archdoc's files from one.
func newHome(up Updater, add Adder, rm *Remover, stop func()) http.Handler {
	token := newToken()
	mux := http.NewServeMux()
	var mu sync.Mutex
	places := map[string]http.Handler{} // by id, built when first asked for
	drop := func(id string) {
		mu.Lock()
		delete(places, id)
		mu.Unlock()
	}
	registerProjects(mux, token, add, drop)

	mux.HandleFunc("GET /api/session", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		send(w, map[string]any{"token": token, "mode": "home", "pid": os.Getpid()})
	})
	if stop != nil {
		mux.HandleFunc("/api/machine/stop", gated(token, func(w http.ResponseWriter, r *http.Request) {
			send(w, map[string]any{"stopping": true})
			stop()
		}))
		mux.HandleFunc("/api/machine/busy", gated(token, func(w http.ResponseWriter, r *http.Request) {
			send(w, map[string]any{"busy": busyHere()})
		}))
	}
	mux.HandleFunc("GET /api/home", func(w http.ResponseWriter, r *http.Request) {
		list, err := recent.List()
		if err != nil {
			fail(w, err)
			return
		}
		out := make([]map[string]any, 0, len(list))
		for _, p := range list {
			out = append(out, homePlace(p))
		}
		send(w, map[string]any{"places": out})
	})
	mux.HandleFunc("/api/home/open", gated(token, func(w http.ResponseWriter, r *http.Request) {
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
		seen, err := system.Versions(p.Path)
		if err == nil {
			err = recent.Open(p.Path, time.Now().UTC(), seen)
		}
		if err != nil {
			fail(w, err)
			return
		}
		send(w, map[string]any{"opened": body.ID})
	}))
	// Remove from the list (docs: the platform's local-version.md §6): the list only — the folder's
	// .archdoc/ stays, and archdoc <path> brings it back. Not while the app is updating it.
	mux.HandleFunc("/api/home/forget", gated(token, func(w http.ResponseWriter, r *http.Request) {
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
		if busy := busyIn(p); len(busy) > 0 {
			refuse(w, http.StatusConflict, busy[0].Name+" is being updated — remove it once that ends")
			return
		}
		if err := recent.Forget(p.Path); err != nil {
			fail(w, err)
			return
		}
		drop(body.ID)
		send(w, map[string]any{"forgotten": body.ID})
	}))
	// Start over (Projects): what each of the place's repositories would lose — archdoc's own files,
	// and apart from them a person's — then, asked, all of it to the Trash, the place off the list,
	// and read again as on its first day: version 1, no AI. Not while the app is updating it.
	if rm != nil {
		mux.HandleFunc("/api/home/removable", gated(token, func(w http.ResponseWriter, r *http.Request) {
			p, ok := askedPlace(w, r, nil)
			if !ok {
				return
			}
			repos := []map[string]any{}
			trash := true
			for _, root := range placeRoots(p) {
				ours, yours, can, err := rm.Removable(root)
				if err != nil {
					fail(w, err)
					return
				}
				trash = trash && can
				// Lists, never null: the app reads each as one.
				repos = append(repos, map[string]any{"name": filepath.Base(root), "ours": list(ours), "yours": list(yours)})
			}
			send(w, map[string]any{"repos": repos, "trash": trash})
		}))
		mux.HandleFunc("/api/home/start-over", gated(token, func(w http.ResponseWriter, r *http.Request) {
			var yours bool
			p, ok := askedPlace(w, r, &yours)
			if !ok {
				return
			}
			if busy := busyIn(p); len(busy) > 0 {
				refuse(w, http.StatusConflict, busy[0].Name+" is being updated — start it over once that ends")
				return
			}
			to := []string{}
			moved := 0
			for _, root := range placeRoots(p) {
				paths, folder, err := rm.Remove(root, yours)
				if err != nil {
					// What moved before stays in the Trash; the place stays on the list, to try again.
					refuse(w, http.StatusConflict, err.Error())
					return
				}
				if folder != "" {
					to = append(to, folder)
				}
				moved += len(paths)
			}
			if err := recent.Forget(p.Path); err != nil {
				fail(w, err)
				return
			}
			drop(recent.ID(p.Path))
			out := map[string]any{"moved": moved, "to": to}
			// Read again, as Add a project reads a folder: the first day's documentation, opened next.
			if add != nil {
				var log bytes.Buffer
				root, err := add(r.Context(), p.Path, &syncWriter{w: &log})
				if err != nil {
					refuse(w, http.StatusConflict, "archdoc’s files are in the Trash, but reading the project again failed: "+err.Error())
					return
				}
				drop(recent.ID(root))
				out["id"] = recent.ID(root)
			}
			send(w, out)
		}))
	}
	mux.HandleFunc("/at/{id}/", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		mu.Lock()
		h, ok := places[id]
		if !ok {
			if p, known := placeOf(id); known {
				if h, ok = placeHandler(p.Path, up); ok {
					places[id] = h
				}
			}
		}
		mu.Unlock()
		switch {
		case ok:
			http.StripPrefix("/at/"+id, h).ServeHTTP(w, r)
		case strings.Contains(r.URL.Path, "/api/"):
			notFound(w, "no such place, or its folder is not documented any more")
		default:
			frontend().ServeHTTP(w, r) // the app's page, which says so
		}
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { notFound(w, "no such endpoint: "+r.URL.Path) })
	mux.Handle("/", frontend())
	return thisMachine(mux)
}

// askedPlace is the remembered place a request's body names by id — or the answer already sent.
// yours, given, is set from the body's "yours".
func askedPlace(w http.ResponseWriter, r *http.Request, yours *bool) (recent.Place, bool) {
	var body struct {
		ID    string
		Yours bool
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		refuse(w, http.StatusBadRequest, "the body names no place")
		return recent.Place{}, false
	}
	p, ok := placeOf(body.ID)
	if !ok {
		notFound(w, "no such place")
		return recent.Place{}, false
	}
	if yours != nil {
		*yours = body.Yours
	}
	return p, true
}

// list is s, or an empty list for none: JSON's [] rather than null.
func list(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// placeRoots are the repositories of a place: itself, or each one of its system.
func placeRoots(p recent.Place) []string {
	if system.IsRepo(p.Path) {
		return []string{p.Path}
	}
	sys, err := system.Read(p.Path)
	if err != nil {
		return nil
	}
	roots := make([]string, 0, len(sys.Repos))
	for _, r := range sys.Repos {
		roots = append(roots, r.Root)
	}
	return roots
}

// placeOf is the remembered place with an id.
func placeOf(id string) (recent.Place, bool) {
	list, _ := recent.List()
	for _, p := range list {
		if recent.ID(p.Path) == id {
			return p, true
		}
	}
	return recent.Place{}, false
}

// placeHandler is a place's API, as `archdoc serve` would answer for it, with its page the app's.
func placeHandler(path string, up Updater) (http.Handler, bool) {
	var api *http.ServeMux
	if system.IsRepo(path) {
		api = newServer(path, path, up).mux
	} else if mux, err := systemMux(path, up); err == nil {
		api = mux
	} else {
		return nil, false
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A repository's own server answers its page with the app; a system's mux has no page.
		if _, pattern := api.Handler(r); pattern == "" || pattern == "/" {
			frontend().ServeHTTP(w, r)
			return
		}
		api.ServeHTTP(w, r)
	}), true
}

// homePlace is one place as Home shows it: each of its repositories' latest version, how many
// versions came since it was last opened here, and what couldn't be resolved.
func homePlace(p recent.Place) map[string]any {
	out := map[string]any{"id": recent.ID(p.Path), "path": p.Path, "shown": shownPath(p.Path), "name": filepath.Base(p.Path), "touched": p.Touched}
	if !p.Opened.IsZero() {
		out["opened"] = p.Opened
	}
	var roots []string
	switch {
	case system.IsRepo(p.Path):
		out["kind"], roots = "repository", []string{p.Path}
	default:
		sys, err := system.Read(p.Path)
		if err != nil {
			if _, statErr := os.Stat(p.Path); statErr != nil {
				out["kind"], out["problem"] = "missing", "The folder isn’t there any more."
			} else {
				out["kind"], out["problem"] = "missing", "Nothing archdoc documented is there any more."
			}
			return out
		}
		out["kind"] = "system"
		for _, r := range sys.Repos {
			roots = append(roots, r.Root)
		}
	}
	repos := make([]map[string]any, 0, len(roots))
	for _, root := range roots {
		if r := homeRepo(root, p); r != nil {
			repos = append(repos, r)
		}
	}
	out["repos"] = repos
	return out
}

func homeRepo(root string, p recent.Place) map[string]any {
	s, err := store.Open(root)
	if err != nil {
		return nil
	}
	defer s.Close()
	latest, err := s.Latest()
	if err != nil || latest == nil {
		return nil
	}
	versions, _ := s.Versions(1000)
	// Since it was last opened here: how many versions are newer. Never opened: unknown.
	since := -1
	if !p.Opened.IsZero() {
		since = 0
		for _, v := range versions {
			if v.ID > p.Seen[root] {
				since++
			}
		}
	}
	var kinds []string
	for _, n := range latest.Model.Nodes {
		if n.Kind.Container() {
			kinds = append(kinds, string(n.Kind))
		}
	}
	return map[string]any{
		"name": filepath.Base(root), "root": root, "version": latest.ID, "commit": latest.Commit, "head": render.Commit(root),
		"created_at": latest.CreatedAt, "since": since, "unresolved": len(latest.Model.Unresolved), "kinds": kinds,
		"share": shareURL(root),
	}
}
