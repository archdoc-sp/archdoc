// Command archdoc reads a repository and produces the architecture documentation it should
// have had — accurate, traceable to the code, and regenerable as the system changes.
//
// This is the CLI: argument parsing and printing over the engine's public API, package archdoc,
// and nothing else. It imports nothing from internal/ — CI checks it — so whatever the command can
// do, any other program can do through the same API.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cruzambrociogl/archdoc"
)

func main() {
	e := env{out: os.Stdout, in: os.Stdin, terminal: interactive(os.Stdin), remember: true, machine: true}
	if e.terminal && interactive(os.Stdout) {
		e.keys = os.Stdin // the panel's keys: a person at a terminal, seeing what archdoc prints
	}
	err := runIn(e, os.Args[1:])
	code := exitCode(err)
	if code != 0 {
		fmt.Fprintln(os.Stderr, "archdoc:", err)
	}
	os.Exit(code)
}

// run is archdoc with no one at the keyboard: what tests and scripts get. A paid run is never
// asked about there; it needs --yes.
func run(args []string, out io.Writer) error {
	err := runIn(env{out: out}, args)
	if exitCode(err) == 0 {
		return nil
	}
	return err
}

func runIn(e env, args []string) error {
	if len(args) == 0 {
		return openApp(e)
	}
	switch args[0] {
	case "-h", "--help":
		usage(e.out)
		return nil
	case "-v", "--version":
		return version(e)
	}
	c, ok := lookupCommand(args[0])
	if ok {
		return c.run(e, args[1:])
	}
	if where, gone := removed[args[0]]; gone {
		return usagef("archdoc %s is gone — %s", args[0], where)
	}
	// Not a command: a folder to document and open, as in archdoc . or archdoc ~/code/shop.
	if info, err := os.Stat(args[0]); err == nil && info.IsDir() {
		if len(args) > 1 {
			return usagef("archdoc opens one folder at a time, not %d: %s", len(args), strings.Join(args, " "))
		}
		return openHere(e, args[0])
	}
	if looksLikeAPath(args[0]) {
		return fmt.Errorf("no folder at %s", args[0])
	}
	return unknownCommand(args[0])
}

// looksLikeAPath is a word meant as a folder, not a command: one with a separator or a dot in front.
func looksLikeAPath(w string) bool {
	return strings.ContainsAny(w, `/\`) || strings.HasPrefix(w, ".") || strings.HasPrefix(w, "~")
}

// interactive reports whether f is a person at a terminal, who can be asked before money is spent:
// a character device, and not /dev/null, which is one too.
func interactive(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	if null, err := os.Stat(os.DevNull); err == nil && os.SameFile(info, null) {
		return false
	}
	return true
}

func version(e env) error {
	fmt.Fprintln(e.out, archdoc.Build())
	return nil
}

func printJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// partitionArgs splits arguments into flags and positional values, so flags may appear before
// or after the path.
//
// A flag that takes a value keeps the word after it: `history -n 3 ./repo` means n=3 and the
// path is ./repo. The first version treated every flag as on/off, so the 3 became the path and
// the flag package complained that -n had no value. Boolean flags still never consume a word.
func partitionArgs(fs *flag.FlagSet, args []string) (flags, positional []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[0] != '-' {
			positional = append(positional, a)
			continue
		}

		flags = append(flags, a)
		if strings.Contains(a, "=") {
			continue // -n=3 carries its own value
		}

		if f := fs.Lookup(strings.TrimLeft(a, "-")); f != nil && !isBool(f) && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, positional
}

func isBool(f *flag.Flag) bool {
	b, ok := f.Value.(interface{ IsBoolFlag() bool })
	return ok && b.IsBoolFlag()
}
