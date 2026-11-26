package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/cruzambrociogl/archdoc"
	"github.com/cruzambrociogl/archdoc/server"
	"golang.org/x/term"
)

// The local version's two ways in (archdoc-platform's docs/local-version.md, 23 Nov 2026): a bare
// `archdoc` always opens the app on this machine's projects, wherever it is run, and documents
// nothing; `archdoc <path>` — `archdoc .` most often — documents that folder and opens it. Both
// open it in this machine's one archdoc, which runs in the terminal that started it.

// openApp is a bare `archdoc`: the projects list, in the archdoc running on this machine or one
// started here.
func openApp(e env) error {
	return openInMachine(e, "/")
}

// openHere is `archdoc <path>`: document the folder — free, offline, writing only .archdoc/ unless
// the documents are already there — and open it. Inside a repository, the project is the whole
// repository; a folder holding several is read as one system. With nothing to document there, it
// says so and opens the projects list.
func openHere(e env, dir string) error {
	where, err := archdoc.Locate(dir)
	if err != nil {
		return err
	}
	page := "/"
	switch where.Kind {
	case "repository":
		err = documentRepository(e, where.Root)
	case "folder":
		err = documentFolder(e, where)
	default:
		fmt.Fprintf(e.out, "%s is not a project: archdoc documents one at a time — run archdoc . inside one.\n", where.Root)
	}
	switch {
	case errors.Is(err, archdoc.ErrNothingToDocument):
		fmt.Fprintf(e.out, "%v.\nOpening your projects instead.\n", err)
	case err != nil:
		return err
	case where.Kind != "none":
		page = server.Address(where.Root)
	}
	return openInMachine(e, page)
}

// documentRepository is generate as the app needs it: the model and its history, the documents only
// where they were written before, and one line for what it found.
func documentRepository(e env, root string) error {
	fmt.Fprintf(e.out, "Reading %s … ", filepath.Base(root))
	started := time.Now()
	first, err := documentOne(e, root)
	if err != nil {
		fmt.Fprintln(e.out)
		return err
	}
	fmt.Fprintf(e.out, "(%s)\n", seconds(time.Since(started)))
	if first {
		fmt.Fprintln(e.out, firstTime)
	}
	if e.remember {
		archdoc.Remember(root) // the projects list; a failure to keep it is no failure of this command
	}
	return nil
}

// documentFolder documents each repository in a folder of them, and remembers the folder: the app
// shows it as one system. A repository with nothing to document is said and passed over.
func documentFolder(e env, where archdoc.Where) error {
	fmt.Fprintf(e.out, "Reading %s — %d repositories, read together as one system\n", filepath.Base(where.Root), len(where.Repos))
	done, first := 0, false
	for _, repo := range where.Repos {
		fmt.Fprintf(e.out, "  %s … ", filepath.Base(repo))
		f, err := documentOne(e, repo)
		if err != nil {
			fmt.Fprintf(e.out, "passed over: %v\n", err)
			continue
		}
		fmt.Fprintln(e.out)
		done++
		first = first || f
	}
	if done == 0 {
		return fmt.Errorf("%w in any repository in %s", archdoc.ErrNothingToDocument, where.Root)
	}
	if first {
		fmt.Fprintln(e.out, firstTime)
	}
	if e.remember {
		archdoc.Remember(where.Root)
	}
	return nil
}

// firstTime is said once, when a project is first documented: what .archdoc/ is, and that whether it
// is committed is the person's choice. archdoc never writes .gitignore — it is theirs.
const firstTime = "Wrote .archdoc/ — commit it to keep the documentation with the code and use the docs check,\n" +
	"or add it to .gitignore to keep it to yourself. Corrections go in .archdoc/rules.yaml."

// documentOne reads one repository and records it, printing what it found on the line already begun —
// "3 containers, 41 routes, 12 tables · version 4, new" — and only what needs the person besides: a
// rule that did not apply, a warning. The first time, it creates rules.yaml, the corrections file, and
// says so by returning true.
func documentOne(e env, root string) (bool, error) {
	var log bytes.Buffer
	g, err := archdoc.Generate(context.Background(), root, archdoc.GenerateOptions{Log: &log, History: true, DocsIfThere: true, By: "archdoc"})
	if err != nil {
		return false, err
	}
	fmt.Fprint(e.out, found(g))
	for _, line := range strings.Split(log.String(), "\n") {
		if needsThePerson(line) {
			fmt.Fprintf(e.out, "\n  %s", strings.TrimSpace(line))
		}
	}
	made, err := archdoc.Init(root)
	if err != nil {
		return false, err
	}
	for _, f := range made {
		if f.Created && strings.HasSuffix(f.Path, "rules.yaml") {
			return true, nil
		}
	}
	return false, nil
}

// needsThePerson is a line of generate's log worth showing at the terminal: rules that misfired, and
// what could not be done. The rest — files written, counts, gaps — is in the app.
func needsThePerson(line string) bool {
	return strings.HasPrefix(line, "  ") || strings.Contains(line, "rules.yaml") ||
		strings.HasPrefix(line, "warning:") || strings.Contains(line, "unavailable")
}

// found is what a run found, in a few words, and whether it is a new version.
func found(g *archdoc.Generated) string {
	t := archdoc.Count(g.Model)
	containers := 0
	for _, n := range g.Model.Nodes {
		if n.Kind.Container() {
			containers++
		}
	}
	var parts []string
	for _, c := range []struct {
		n          int
		one, other string
	}{{containers, "container", "containers"}, {t.Routes, "route", "routes"}, {t.Tables, "table", "tables"}} {
		if c.n == 1 {
			parts = append(parts, "1 "+c.one)
		} else if c.n > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", c.n, c.other))
		}
	}
	s := strings.Join(parts, ", ")
	switch {
	case g.Version == 0:
	case g.Changed:
		s += fmt.Sprintf(" · version %d, new ", g.Version)
	default:
		s += fmt.Sprintf(" · unchanged since version %d ", g.Version)
	}
	return s
}

func seconds(d time.Duration) string { return fmt.Sprintf("%.1fs", d.Seconds()) }

// openInMachine opens page in the archdoc already running on this machine, or starts it here and
// serves until it is quit — or until `archdoc restart` moves it to another terminal.
func openInMachine(e env, page string) error {
	if !e.machine {
		// Tests and scripts: the documentation is the result; nothing is served.
		return nil
	}
	if m, ok := server.Running(); ok {
		url := m.URL() + page
		fmt.Fprintf(e.out, "\nOpened in the archdoc already running — %s\n", url)
		if this := archdoc.Build().String(); m.Build != this {
			fmt.Fprintf(e.out, "It is %s, and this is %s — archdoc restart runs this one instead.\n", m.Build, this)
		}
		if missing := keysMissing(archdoc.AIKeys(), m.Keys); len(missing) > 0 {
			fmt.Fprintf(e.out, "\nThis terminal has %s and the running archdoc doesn't.\nTo use it: archdoc restart\n", and(missing))
		} else if archdoc.CanAsk() && !m.Key {
			fmt.Fprintln(e.out, "\nThis terminal can use AI — an API key or a local model — and the running archdoc can't.\nTo use it: archdoc restart")
		}
		openBrowser(e, url)
		return nil
	}
	return serveMachine(e, server.MachinePort, page, true)
}

// serveMachine serves this machine's archdoc in the foreground: the panel, then the keys — o opens
// the browser, q or Ctrl-C quits — until it is quit, or another terminal's restart takes over.
func serveMachine(e env, port int, page string, open bool) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	keys := e.keys != nil
	out := e.out
	if keys {
		// Single keys, unechoed. A raw terminal does not turn \n into a new line, so the panel's output
		// does it; Ctrl-C arrives as a key, not a signal.
		state, err := term.MakeRaw(int(e.keys.Fd()))
		if err != nil {
			keys = false
		} else {
			defer term.Restore(int(e.keys.Fd()), state)
			out = crlf{e.out}
		}
	}
	var url string
	err := server.ServeMachine(ctx, port, func(base string) {
		url = base + page
		panel(out, url, keys)
		if open {
			openBrowser(env{out: out}, url)
		}
		if keys {
			go readKeys(e.keys, out, func() string { return url }, cancel)
		}
	})
	if errors.Is(err, server.ErrHandedOver) {
		fmt.Fprintln(out, "\narchdoc restarted in another terminal — it runs there now.")
		return nil
	}
	if err == nil {
		fmt.Fprintln(out, "\narchdoc stopped.")
	}
	return err
}

// panel is what the terminal running archdoc shows: where it is, how many projects, whether AI can
// run, and the keys.
func panel(out io.Writer, url string, keys bool) {
	n := archdoc.Remembered()
	projects := fmt.Sprintf("%d projects", n)
	if n == 1 {
		projects = "1 project"
	}
	local := ""
	if model, url, ok := archdoc.LocalModel(); ok {
		local = fmt.Sprintf("local model %s at %s", model, url)
	}
	fmt.Fprintf(out, "\n  archdoc is running — %s\n  %s · AI: %s\n\n", url, projects, aiLine(local, archdoc.AIKeys()))
	if keys {
		fmt.Fprint(out, "  o  open in the browser\n  q  quit (or Ctrl-C)\n")
		return
	}
	fmt.Fprint(out, "  Ctrl-C quits.\n")
}

// aiLine is what the panel says this terminal has for AI: the local model, when one is set, else the
// providers whose keys are — "keys for Claude and OpenAI in this terminal".
func aiLine(local string, keys []archdoc.AIKey) string {
	if local != "" {
		return local
	}
	if len(keys) == 0 {
		return "no key in this terminal"
	}
	names := make([]string, len(keys))
	for i, k := range keys {
		names[i] = k.Provider
	}
	if len(keys) == 1 {
		return "key for " + names[0] + " in this terminal"
	}
	return "keys for " + and(names) + " in this terminal"
}

// keysMissing are the variables of the keys this terminal has and the running archdoc was started
// without. A record from an archdoc too old to list its keys says nothing missing: Key alone tells.
func keysMissing(here []archdoc.AIKey, running []string) []string {
	if running == nil {
		return nil
	}
	var out []string
	for _, k := range here {
		if !slices.Contains(running, k.Var) {
			out = append(out, k.Var)
		}
	}
	return out
}

// and joins words as a sentence does: "a", "a and b", "a, b and c".
func and(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// readKeys answers the panel's keys until quit.
func readKeys(in io.Reader, out io.Writer, url func() string, quit func()) {
	b := make([]byte, 1)
	for {
		if _, err := in.Read(b); err != nil {
			return
		}
		switch b[0] {
		case 'o', 'O':
			openBrowser(env{out: out}, url())
		case 'q', 'Q', 3, 4: // q, Ctrl-C, Ctrl-D
			quit()
			return
		}
	}
}

// crlf writes each new line as a raw terminal needs it.
type crlf struct{ w io.Writer }

func (c crlf) Write(p []byte) (int, error) {
	if _, err := c.w.Write(bytes.ReplaceAll(p, []byte("\n"), []byte("\r\n"))); err != nil {
		return 0, err
	}
	return len(p), nil
}

// restart stops this machine's archdoc and runs it in this terminal, on the same port, reading this
// shell's environment: what to run after setting an API key, or after updating archdoc. While
// the app is updating a project, it asks first — stopping would cut that off.
func restart(e env, args []string) error {
	fs := flags("restart")
	positional, err := parse(e, fs, args, nil)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usagef("restart takes no path: it restarts this machine's archdoc, whichever projects it has open")
	}
	if !e.machine {
		return nil // tests and scripts never stop the archdoc a person is using
	}
	port, was := server.MachinePort, false
	if m, ok := server.Running(); ok {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if busy, _ := m.Busy(ctx); len(busy) > 0 {
			if err := agreeToCutOff(e, busy); err != nil {
				return err
			}
		}
		if err := m.Stop(ctx); err != nil {
			return err
		}
		port, was = m.Port, true
		fmt.Fprintf(e.out, "Stopped the archdoc running since %s — it runs here now.\n", m.Since.Local().Format("15:04"))
		fmt.Fprintln(e.out, "Pages already open keep working: reload one to see what changed.")
	} else {
		fmt.Fprintln(e.out, "No archdoc was running on this machine — starting one.")
	}
	return serveMachine(e, port, "/", !was)
}

// agreeToCutOff says what restarting would stop, and goes ahead only when the person says so.
func agreeToCutOff(e env, busy []server.Busy) error {
	for _, b := range busy {
		doing := b.By + " is updating it"
		if b.Doing != "" {
			doing = b.By + ": " + b.Doing
		}
		fmt.Fprintf(e.out, "%s is in the middle of an update — %s, since %s.\n", b.Name, doing, b.Since.Local().Format("15:04"))
	}
	if !e.terminal || e.in == nil {
		return usagef("not restarted: restarting would stop it — run archdoc restart again when it is done")
	}
	fmt.Fprint(e.out, "Restarting stops it. Restart anyway? [y/N] ")
	line, _ := bufio.NewReader(e.in).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a == "y" || a == "yes" {
		return nil
	}
	fmt.Fprintln(e.out, "Not restarted.")
	return errStopped
}

func openBrowser(e env, url string) {
	if err := browse(url); err != nil {
		fmt.Fprintf(e.out, "could not open a browser (%v) — open %s yourself\n", err, url)
	}
}
