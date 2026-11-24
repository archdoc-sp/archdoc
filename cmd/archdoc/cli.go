package main

import (
	"errors"

	"flag"
	"fmt"
	"github.com/cruzambrociogl/archdoc"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// env is where a command reads and writes: its result to out, and — for a run that costs money —
// the answer to "send?" from in, when in is a person at a terminal.
type env struct {
	out      io.Writer
	in       io.Reader
	terminal bool
	// remember keeps this machine's list of documented places, which the library shows: the real
	// command only, so a test never writes into its user's list.
	remember bool
	// machine lets a command serve, find or stop this machine's one archdoc: the real command only,
	// so a test never opens a browser or stops the archdoc its user is running.
	machine bool
	// keys is the terminal the panel reads its keys from — o, q — while archdoc runs in it: a person
	// at a terminal only.
	keys *os.File
}

// command is one thing archdoc does. The table below is the only list of them: the usage text, a
// command's own help and the suggestion for a mistyped one are all read from it.
type command struct {
	name    string
	args    string // as written in usage: "<path>", "<path> <commit> [<commit>]"
	summary string // one line, for the list
	about   string // more, for 'archdoc help <command>'
	group   string
	run     func(e env, args []string) error
}

// Where a command is listed (archdoc-platform's docs/local-version.md, 23 Nov 2026). The short
// help is for a person: archdoc, archdoc <path> and the few commands around them; everything else
// is a button in the app. CI's commands are listed by 'archdoc help ci'. A hidden command still
// works and has its own help, and is listed nowhere.
const (
	groupUse    = "use"
	groupCI     = "ci"
	groupHidden = "hidden"
)

var commands []command

// Set in init: the help command reads the table it is in.
func init() {
	commands = []command{
		{"restart", "", "run archdoc from this terminal, e.g. after setting ANTHROPIC_API_KEY",
			"Stops the archdoc running on this machine and runs it here, on the same address, so pages open in a\n" +
				"browser go on working. Run it after setting ANTHROPIC_API_KEY, or after updating archdoc. While the app\n" +
				"is updating a project, it asks first: restarting would stop that.", groupUse, restart},
		{"mcp", "[<path>]", "let a coding agent ask about the architecture",
			"Speaks the Model Context Protocol on stdin and stdout, for Claude Code, Cursor or any MCP client, which\n" +
				"starts it in the repository it works in. The agent asks what a part is, what a change touches and\n" +
				"whether the docs are current — every fact cited, read from .archdoc/model.json, so run archdoc . there\n" +
				"first. Writes nothing, sends nothing.\n" +
				"Claude Code: claude mcp add archdoc -- archdoc mcp /path/to/repository",
			groupUse, mcpCommand},
		{"generate", "<path>", "read the repository and write its architecture documentation",
			"Reads the code and configuration, builds the model, and writes docs/architecture/ and .archdoc/.\n" +
				"Never uses the network: descriptions and explanations Claude wrote before are reused while what they\n" +
				"describe is unchanged. A run that changes nothing records no new version.",
			groupCI, generate},
		{"export", "<path> --site | --record", "build the published site, or the record a site is built from elsewhere",
			"--site builds .archdoc/site from the committed record — the app, read-only, with the latest version's\n" +
				"data — for any static host. --record writes .archdoc/record.json: the model, the coverage report and the\n" +
				"documents in one file, with none of the code, for a site to be built where the repository is not.\n" +
				"Run 'archdoc generate' first. Never deploys; never calls a model.",
			groupCI, export},
		{"status", "<path>", "is the documentation up to date with the code — the docs check",
			"The latest version and the commit it was read at; whether the code has changed the architecture since\n" +
				"(the code is read again, offline); stale explanations, open gaps, and what the network has cost.",
			groupCI, status},
		{"diff", "<path> <commit> [<commit>]", "what changed in the architecture between two commits, or since one",
			"Reads the repository at each commit — or at one, and as the files are now — and says what changed:\n" +
				"elements, relationships, ways in, renames and moves. Needs git. Writes nothing.",
			groupCI, diff},
		// For developing archdoc itself: the app's dev build and its browser tests serve one repository
		// on a port they choose, apart from this machine's archdoc.
		{"serve", "<path>", "serve the app for one documented repository, apart from this machine's archdoc",
			"For developing archdoc: serves the app for one repository, or a folder of them as one system, on the port\n" +
				"given. Ctrl-C stops it. A person runs archdoc <path> instead.", groupHidden, serveCommand},
		// Until Enrich with AI in the app can explain the whole system, which replaces it.
		{"interpret", "<path>", "ask Claude to explain the whole system: features, scenarios, a review",
			"Two requests to Haiku: one groups what archdoc found by rule into features, concepts and areas; one writes\n" +
				"what the system is, a few key scenarios, a review and a note on each diagram — every claim citing facts.\n" +
				"Names and structure only, never code. Says what it will send and should cost (about 1¢ for a large\n" +
				"repository) and asks first; --dry-run prints both requests. Keeps the result in .archdoc/interpretation.json,\n" +
				"and asks nothing again until the architecture changes. Needs ANTHROPIC_API_KEY.",
			groupHidden, interpret},
		{"version", "", "which version this is", "", groupUse, func(e env, _ []string) error { return version(e) }},
		{"help", "[<command> | ci]", "this list, one command's flags, or the commands CI runs", "", groupUse, helpCommand},
	}
}

// removed is each command the app now does, and where its work went: typed from habit or an old
// guide, it says so instead of "unknown command".
var removed = map[string]string{
	"library": "run archdoc on its own: it opens every project on this machine",
	"home":    "run archdoc on its own: it opens every project on this machine",
	"init":    "archdoc <path> creates .archdoc/rules.yaml, where corrections go, the first time",
	"scan":    "archdoc <path> reads it — free and offline — and opens what it found",
	"show":    "run archdoc <path> and open the part, route or file in the app; a coding agent asks through archdoc mcp",
	"history": "run archdoc <path>: every version is in the app, under Changes",
	"runs":    "run archdoc <path>: every run that used the network is in the app, under What left this machine",
	"label":   "run archdoc <path>, then Enrich with AI in the app",
	"explain": "run archdoc <path>, then Enrich with AI in the app",
}

func lookupCommand(name string) (command, bool) {
	for _, c := range commands {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// errHelped ends a command that printed its help: nothing failed.
var errHelped = errors.New("help shown")

// errStopped ends a command that stopped on purpose — a dry run, or a "no" to sending — with
// nothing written: nothing failed. The engine's own, so a stop it passes back is recognised.
var errStopped = archdoc.ErrStopped

// usageError is a command used wrongly: exit code 2, and a pointer to its help.
type usageError struct{ msg string }

func (u usageError) Error() string { return u.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

// Exit codes: 0 done (help and stopping on purpose included), 1 failed, 2 used wrongly.
func exitCode(err error) int {
	var u usageError
	switch {
	case err == nil, errors.Is(err, errHelped), errors.Is(err, errStopped):
		return 0
	case errors.As(err, &u):
		return 2
	}
	return 1
}

func usage(out io.Writer) {
	fmt.Fprint(out, "archdoc — architecture documentation, read from your code\n\n")
	fmt.Fprintf(out, "  %-20s %s\n", "archdoc", "open archdoc: every project on this machine")
	fmt.Fprintf(out, "  %-20s %s\n", "archdoc .", "document this folder and open it (or: archdoc <path>)")
	for _, c := range commands {
		if c.group == groupUse && c.name != "help" {
			fmt.Fprintf(out, "  %-20s %s\n", "archdoc "+c.name, c.summary)
		}
	}
	fmt.Fprint(out, "\nEverything else is in the app. In CI: archdoc help ci\n")
}

// ciUsage lists the commands CI runs: the GitHub Action, the GitLab template, the Bitbucket pipe and
// the platform's setup run them.
func ciUsage(out io.Writer) {
	fmt.Fprint(out, "archdoc in CI — the commands a pipeline runs; 'archdoc help <command>' gives each one's flags\n\n")
	for _, c := range commands {
		if c.group != groupCI {
			continue
		}
		head := c.name + " " + c.args
		if len(head) > 26 {
			fmt.Fprintf(out, "  %s\n  %-26s %s\n", head, "", c.summary)
			continue
		}
		fmt.Fprintf(out, "  %-26s %s\n", head, c.summary)
	}
	fmt.Fprint(out, "\nExit codes: 0 done, 1 failed, 2 used wrongly.\n")
}

func helpCommand(e env, args []string) error {
	if len(args) == 0 {
		usage(e.out)
		return nil
	}
	if args[0] == "ci" {
		ciUsage(e.out)
		return nil
	}
	c, ok := lookupCommand(args[0])
	if where, gone := removed[args[0]]; !ok && gone {
		return usagef("archdoc %s is gone — %s", args[0], where)
	}
	if !ok {
		return unknownCommand(args[0])
	}
	if c.name == "help" || c.name == "version" {
		fmt.Fprintf(e.out, "archdoc %s — %s\n", c.name, c.summary)
		return nil
	}
	return c.run(e, []string{"--help"})
}

func unknownCommand(name string) error {
	var names []string
	for _, c := range commands {
		if c.group != groupHidden {
			names = append(names, c.name)
		}
	}
	if near := nearest(name, names); near != "" {
		return usagef("unknown command %q — did you mean %q? 'archdoc help' lists them", name, near)
	}
	return usagef("unknown command %q — 'archdoc help' lists them", name)
}

// flags is a command's flag set, quiet: archdoc reports its own errors and prints its own help.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

// parse reads a command's arguments: its help when asked for, a flag that has moved or been renamed
// pointed to where it went, a mistyped one answered with the nearest real one. It returns the words
// that are not flags.
func parse(e env, fs *flag.FlagSet, args []string, moved map[string]string) ([]string, error) {
	for _, a := range args {
		name := strings.TrimLeft(a, "-")
		if i := strings.Index(name, "="); i >= 0 {
			name = name[:i]
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		if name == "h" || name == "help" {
			commandHelp(e.out, fs)
			return nil, errHelped
		}
		if where, ok := moved[name]; ok {
			return nil, usagef("%s %s — %s", fs.Name(), flagName(name), where)
		}
	}
	flagArgs, positional := partitionArgs(fs, args)
	if err := fs.Parse(flagArgs); err != nil {
		return nil, flagError(fs, err, moved)
	}
	return positional, nil
}

// flagError rewrites the flag package's message — "flag provided but not defined: -labels" — into
// one a person can act on.
func flagError(fs *flag.FlagSet, err error, moved map[string]string) error {
	msg := err.Error()
	help := fmt.Sprintf("'archdoc help %s' lists its flags", fs.Name())
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: "); ok {
		name = strings.TrimLeft(name, "-")
		var known []string
		fs.VisitAll(func(f *flag.Flag) { known = append(known, f.Name) })
		for old := range moved {
			known = append(known, old)
		}
		if near := nearest(name, known); near != "" {
			if where, ok := moved[near]; ok {
				return usagef("%s has no flag %s — did you mean %s? %s", fs.Name(), flagName(name), flagName(near), where)
			}
			return usagef("%s has no flag %s — did you mean %s? %s", fs.Name(), flagName(name), flagName(near), help)
		}
		return usagef("%s has no flag %s — %s", fs.Name(), flagName(name), help)
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: "); ok {
		return usagef("%s needs a value — %s", flagName(strings.TrimLeft(name, "-")), help)
	}
	return usagef("%s — %s", msg, help)
}

func flagName(name string) string {
	if len(name) == 1 {
		return "-" + name
	}
	return "--" + name
}

// commandHelp prints one command's usage, what it does, and its flags, read from its flag set.
func commandHelp(out io.Writer, fs *flag.FlagSet) {
	c, _ := lookupCommand(fs.Name())
	fmt.Fprintf(out, "usage: archdoc %s %s [flags]\n\n%s.\n", c.name, c.args, strings.ToUpper(c.summary[:1])+c.summary[1:])
	if c.about != "" {
		fmt.Fprintf(out, "\n%s\n", c.about)
	}
	if c.name == "interpret" {
		fmt.Fprintf(out, "\nEvery request is logged with what it cost: the app's What left this machine shows it as sent.\n")
	}
	var lines [][2]string
	fs.VisitAll(func(f *flag.Flag) {
		kind, use := flag.UnquoteUsage(f)
		head := flagName(f.Name)
		if kind != "" {
			head += " <" + kind + ">"
		}
		if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
			use += " (default " + f.DefValue + ")"
		}
		lines = append(lines, [2]string{head, use})
	})
	if len(lines) == 0 {
		return
	}
	fmt.Fprint(out, "\nflags:\n")
	for _, l := range lines {
		if len(l[0]) > 20 {
			fmt.Fprintf(out, "  %s\n  %-20s %s\n", l[0], "", l[1])
			continue
		}
		fmt.Fprintf(out, "  %-20s %s\n", l[0], l[1])
	}
}

// writePath is the one path a command that writes into a repository is given. It is required: a
// command that writes must never land in whatever directory it happened to be run from.
func writePath(fs *flag.FlagSet, positional []string) (string, error) {
	switch len(positional) {
	case 0:
		return "", usagef("%s writes into a repository, so it needs one: archdoc %s <path> — '.' is this folder", fs.Name(), fs.Name())
	case 1:
		return positional[0], nil
	}
	return "", usagef("%s takes one path, not %d: %s", fs.Name(), len(positional), strings.Join(positional, " "))
}

// readPath is the path of a command that only reads, which may be left out for this folder.
func readPath(fs *flag.FlagSet, positional []string) (string, error) {
	switch len(positional) {
	case 0:
		return ".", nil
	case 1:
		return positional[0], nil
	}
	return "", usagef("%s takes one path, not %d: %s", fs.Name(), len(positional), strings.Join(positional, " "))
}

func absolute(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// nearest is the candidate a mistyped word most likely meant: within two edits, or one the word
// starts or is the start of. Ties go to the first in sorted order, so the answer is stable.
func nearest(word string, candidates []string) string {
	sorted := append([]string(nil), candidates...)
	sort.Strings(sorted)
	best, bestD := "", 3
	for _, c := range sorted {
		d := distance(word, c)
		if d < bestD {
			best, bestD = c, d
		}
	}
	if best != "" {
		return best
	}
	for _, c := range sorted {
		if len(word) >= 3 && (strings.HasPrefix(c, word) || strings.HasPrefix(word, c)) {
			return c
		}
	}
	return ""
}

// distance is the Levenshtein distance between two words.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
