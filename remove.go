package archdoc

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/arrange"
	"github.com/cruzambrociogl/archdoc/internal/render"
	"github.com/cruzambrociogl/archdoc/internal/rules"
	"github.com/cruzambrociogl/archdoc/internal/trash"
)

// Removal is what Remove would take from a repository, its paths relative to it and sorted.
type Removal struct {
	// Ours is what archdoc wrote and no one has changed: .archdoc/ — the version history, the
	// model, the AI's explanations — the generated documents and diagrams, and the chapters still
	// exactly as archdoc created them.
	Ours []string
	// Yours is what a person wrote, which archdoc otherwise never touches (hard rule 2): the chapters
	// written in, corrections in rules.yaml, a saved layout or views, the plans named for a check.
	// Remove takes it only when asked to.
	Yours []string
	// Trash is false where archdoc knows no Trash to move files into; Remove then refuses.
	Trash bool
}

// yoursInState are the files of .archdoc/ a person writes, beside rules.yaml.
var yoursInState = map[string]bool{arrange.LayoutFile: true, arrange.ViewsFile: true, "plans.json": true}

// Removable is what Remove would take from the repository at root. Reading it changes nothing, and
// opens none of a person's files but rules.yaml, which archdoc reads on every run anyway.
func Removable(root string) (Removal, error) {
	r := Removal{Ours: []string{}, Yours: []string{}, Trash: trash.Supported()}
	entries, err := os.ReadDir(filepath.Join(root, stateDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return r, err
	}
	var state []string
	mine := false
	for _, e := range entries {
		rel := path.Join(stateDir, e.Name())
		switch {
		case rel == rules.Name && !e.IsDir():
			b, err := os.ReadFile(filepath.Join(root, rel))
			if err != nil {
				return r, err
			}
			if bytes.Equal(b, []byte(rulesTemplate)) {
				state = append(state, rel)
			} else {
				r.Yours, mine = append(r.Yours, rel), true
			}
		case yoursInState[e.Name()]:
			r.Yours, mine = append(r.Yours, rel), true
		default:
			state = append(state, rel)
		}
	}
	// .archdoc/ as one, when nothing in it is a person's: it goes whole.
	if !mine && len(state) > 0 {
		state = []string{stateDir}
	}
	r.Ours = append(r.Ours, state...)

	docs, err := os.ReadDir(filepath.Join(root, docsDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return r, err
	}
	for _, e := range docs {
		if !e.IsDir() && render.Ours(e.Name()) {
			r.Ours = append(r.Ours, path.Join(docsDir, e.Name()))
		}
	}
	// The chapters, judged as completeness judges them: by size and time, never by opening one.
	states, err := render.SectionStates(root, docsDir, time.Time{}, render.BySizeAndTime)
	if err != nil {
		return r, err
	}
	for _, s := range states {
		rel := path.Join(docsDir, s.File)
		switch s.State {
		case render.Missing:
		case render.NotStarted:
			r.Ours = append(r.Ours, rel)
		default: // written, may be stale, or unknown — archdoc can't tell it from writing, so it is the person's
			r.Yours = append(r.Yours, rel)
		}
	}
	sort.Strings(r.Ours)
	sort.Strings(r.Yours)
	return r, nil
}

// RemoveOptions are Remove's choices.
type RemoveOptions struct {
	// Yours also takes what a person wrote (Removal.Yours), for a repository started over from nothing.
	Yours bool
	// Trash is the folder files go to; "" is this computer's Trash. For tests.
	Trash string
	// Now is when, for the Trash's records; zero is now.
	Now time.Time
}

// Moved is what Remove took, and where it put it.
type Moved struct {
	Paths []string // relative to the repository, sorted
	To    string   // the folder in the Trash, "" when there was nothing to move
}

// Remove takes archdoc's files out of the repository at root — and, with Yours, a person's too —
// into one folder in the Trash, where they can be put back; nothing is deleted. docs/architecture
// goes too when nothing else is left in it. A person's own files beside them — anything archdoc did
// not write — are never touched.
func Remove(root string, o RemoveOptions) (Moved, error) {
	r, err := Removable(root)
	if err != nil {
		return Moved{}, err
	}
	paths := r.Ours
	if o.Yours {
		paths = append(paths, r.Yours...)
		// Everything in .archdoc/ goes now, so it goes as one.
		var kept []string
		for _, p := range paths {
			if path.Dir(p) != stateDir {
				kept = append(kept, p)
			}
		}
		if len(kept) < len(paths) {
			paths = append(kept, stateDir)
		}
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		return Moved{}, nil
	}
	if o.Trash == "" && !r.Trash {
		return Moved{}, trash.ErrUnsupported
	}
	now := o.Now
	if now.IsZero() {
		now = time.Now()
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return Moved{}, err
	}
	name := filepath.Base(abs)
	note := fmt.Sprintf("archdoc moved these files out of %s on %s, when you chose Remove archdoc’s files.\n\n"+
		"To put them back, move what is in this folder into %s, each into its place: .archdoc and docs.\n"+
		".archdoc is hidden: in the Finder, Command-Shift-. shows it.\n", abs, now.Local().Format("2 Jan 2006 at 15:04"), abs)
	to, err := trash.Move(o.Trash, abs, paths, name+" — archdoc files", note, now)
	if err != nil {
		return Moved{}, err
	}
	// The folders archdoc made, once nothing is left in them; a person's file in one keeps it.
	for _, dir := range []string{stateDir, docsDir, filepath.Dir(docsDir)} {
		os.Remove(filepath.Join(abs, dir))
	}
	return Moved{Paths: paths, To: to}, nil
}
