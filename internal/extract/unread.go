package extract

import (
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// What archdoc did not read (What archdoc couldn't read): every file of code in the repository that
// no application's reading took in, by folder and why. Two reasons are the edge of the map — a
// language archdoc does not read, and code outside every application it reads — and the others were
// left out by design: tests, tools' configuration, what a framework copies to the browser, copies a
// tool made, and the code of packages that are no running part of the system. Measured against what
// was read, file by file, so the report cannot disagree with the reading.

// codeLanguages are the files counted as code, by extension, as people name their language. Build
// files (build.gradle, *.gradle.kts) are manifests, and pages are documents: neither is counted.
var codeLanguages = map[string]string{
	".ts": "TypeScript", ".mts": "TypeScript", ".cts": "TypeScript", ".tsx": "TypeScript",
	".js": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript", ".jsx": "JavaScript",
	".svelte": "Svelte", ".vue": "Vue", ".astro": "Astro",
	".py": "Python", ".go": "Go", ".java": "Java", ".cs": "C#", ".dart": "Dart",
	".kt": "Kotlin", ".swift": "Swift", ".m": "Objective-C", ".mm": "Objective-C",
	".rs": "Rust", ".rb": "Ruby", ".php": "PHP", ".scala": "Scala", ".ex": "Elixir", ".exs": "Elixir",
	".c": "C", ".h": "C", ".cpp": "C++", ".cc": "C++", ".hpp": "C++", ".lua": "Lua",
	".sh": "shell scripts", ".bash": "shell scripts", ".ps1": "PowerShell",
	".tf": "Terraform", ".hcl": "Terraform", ".sql": "SQL",
}

// readsLanguage are the languages archdoc's code reader parses (internal/code).
var readsLanguage = map[string]bool{
	"TypeScript": true, "JavaScript": true, "Svelte": true, "Python": true, "Go": true, "Java": true, "C#": true, "Dart": true,
}

// unreadSkip are folders never counted: installed dependencies, build output and caches — someone
// else's code, or a copy of this code a tool made — and archdoc's own.
var unreadSkip = map[string]bool{
	"node_modules": true, "vendor": true, "dist": true, "build": true, ".venv": true, "venv": true,
	"__pycache__": true, "target": true, ".next": true, ".svelte-kit": true, "coverage": true,
	".turbo": true, ".cache": true, "out": true, "obj": true, "Pods": true, ".dart_tool": true,
}

// testDirs are folders of tests, as the readers skip them.
var testDirs = map[string]bool{
	"test": true, "tests": true, "__tests__": true, "__mocks__": true, "e2e": true, "fixtures": true,
	"testdata": true, "test-data": true, "integration_test": true, "androidTest": true, "spec": true,
}

// Unread is the code under root that no source in sources read, by folder and why, the largest
// folder first. apps are the packages found, whose roles say why one was not read.
func Unread(root string, sources []core.Source, apps []core.App) []core.Unread {
	read := map[string]bool{}
	for _, s := range sources {
		for _, list := range [][]core.SourceFile{s.Files, s.Schemas, s.Settings} {
			for _, f := range list {
				read[f.Path] = true
			}
		}
	}
	type key struct {
		folder, language string
		kind             core.UnreadKind
		why              string
	}
	groups := map[key][]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && (unreadSkip[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		lang := languageOfFile(d.Name())
		if lang == "" || read[rel] {
			return nil
		}
		folder, kind, why := unreadWhy(rel, lang, sources, apps)
		k := key{folder, lang, kind, why}
		groups[k] = append(groups[k], rel)
		return nil
	})
	out := make([]core.Unread, 0, len(groups))
	for k, files := range groups {
		sort.Strings(files)
		ex := files
		if len(ex) > 3 {
			ex = ex[:3]
		}
		out = append(out, core.Unread{Folder: k.folder, Kind: k.kind, Language: k.language, Files: len(files), Examples: append([]string{}, ex...), Why: k.why})
	}
	// AC-7: the largest first, then by folder, language and kind — never map order.
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Files != b.Files {
			return a.Files > b.Files
		}
		if a.Folder != b.Folder {
			return a.Folder < b.Folder
		}
		if a.Language != b.Language {
			return a.Language < b.Language
		}
		return a.Kind < b.Kind
	})
	return out
}

// languageOfFile is a file's language when it is code, or "".
func languageOfFile(name string) string {
	if strings.HasSuffix(name, ".d.ts") {
		return "TypeScript"
	}
	return codeLanguages[strings.ToLower(path.Ext(name))]
}

// unreadWhy is the folder a file not read is reported under, and why it was not read.
func unreadWhy(rel, lang string, sources []core.Source, apps []core.App) (string, core.UnreadKind, string) {
	name := path.Base(rel)
	dir := path.Dir(rel)
	segs := strings.Split(dir, "/")
	if dir == "." {
		segs = nil
	}
	// The application whose directory holds it, and the package, read or not, nearest to it.
	var src *core.Source
	for i := range sources {
		if within(rel, sources[i].App) && (src == nil || len(sources[i].App) > len(src.App)) {
			src = &sources[i]
		}
	}
	var pkg *core.App
	for i := range apps {
		// A workspace root gathers packages; it says nothing of the code beside them.
		if apps[i].Role == core.RoleWorkspace {
			continue
		}
		if within(rel, apps[i].Dir) && (pkg == nil || len(apps[i].Dir) > len(pkg.Dir)) {
			pkg = &apps[i]
		}
	}
	// A package nested deeper than the application, and not read itself, speaks for its code.
	if pkg != nil && (src == nil || len(pkg.Dir) > len(src.App)) && !pkg.Role.Container() {
		switch {
		case pkg.Native:
			return pkg.Dir, core.UnreadLanguage, pkg.Why
		case pkg.Role == core.RoleTest:
			return pkg.Dir, core.UnreadTests, "tests: they import what they test, and would describe the test suite"
		case !hasTestSegment(segs):
			return pkg.Dir, core.UnreadPassed, pkg.Why
		}
	}
	switch {
	case hasTestSegment(segs) || isTestFile(name):
		return topFolder(rel, src), core.UnreadTests, "tests: they import what they test, and would describe the test suite"
	case strings.HasSuffix(name, ".min.js") || strings.HasSuffix(name, ".d.ts"):
		return topFolder(rel, src), core.UnreadGenerated, "copies a tool made: minified files and type declarations"
	case strings.Contains(name, ".config.") || strings.HasPrefix(name, "."):
		return topFolder(rel, src), core.UnreadConfig, "tools' configuration — the build's, not the application's"
	}
	if src != nil && within(rel, src.Root) {
		below := strings.Split(strings.TrimPrefix(dir, strings.TrimSuffix(src.Root, "/")+"/"), "/")
		for _, s := range below {
			if s == "public" || s == "static" {
				return topFolder(rel, src), core.UnreadServed, "what the framework copies to the browser as it is: someone else's code, or none"
			}
		}
	}
	if !readsLanguage[lang] {
		return topFolder(rel, src), core.UnreadLanguage, languageWhy(lang)
	}
	if src != nil {
		return topFolder(rel, src), core.UnreadOutside, lang + " outside " + src.Root + "/, where archdoc reads " + src.App
	}
	return topFolder(rel, src), core.UnreadOutside, lang + " in no application archdoc found: no manifest it recognises covers this folder"
}

// languageWhy says why code in a language archdoc does not read was not read.
func languageWhy(lang string) string {
	switch lang {
	case "Terraform":
		return "infrastructure as code: archdoc doesn't read Terraform, and the deployment it draws is Compose's"
	case "shell scripts":
		return "shell scripts: archdoc doesn't read them"
	case "SQL":
		return "SQL archdoc doesn't read: it reads tables from migrations and from the code, and these are neither"
	}
	return "archdoc doesn't read " + lang + " yet"
}

// topFolder is the folder a file is reported under: below an application's code root, its first
// folder there (server/src/queries); in an application's directory, its first folder there
// (mobile/pigeon); elsewhere, the repository's first two levels (deployment/modules).
func topFolder(rel string, src *core.Source) string {
	dir := path.Dir(rel)
	under := func(base string) string {
		if base == "." || base == "" {
			return firstN(dir, 2)
		}
		rest := strings.TrimPrefix(dir, base+"/")
		if rest == dir || dir == base {
			return base
		}
		return base + "/" + strings.Split(rest, "/")[0]
	}
	if src != nil && within(rel, src.Root) {
		return under(src.Root)
	}
	if src != nil {
		return under(src.App)
	}
	return firstN(dir, 2)
}

func firstN(dir string, n int) string {
	if dir == "." {
		return "."
	}
	parts := strings.Split(dir, "/")
	if len(parts) > n {
		parts = parts[:n]
	}
	return strings.Join(parts, "/")
}

// within reports whether rel lies inside dir, a repository-relative directory; "." holds everything.
func within(rel, dir string) bool {
	return dir == "." || dir == "" || strings.HasPrefix(rel, strings.TrimSuffix(dir, "/")+"/")
}

func hasTestSegment(segs []string) bool {
	for _, s := range segs {
		if testDirs[s] || strings.HasPrefix(s, "e2e-") || strings.HasSuffix(s, "-e2e") {
			return true
		}
	}
	return false
}

// isTestFile reports a test by its name, in each language's convention.
func isTestFile(name string) bool {
	if strings.Contains(name, ".spec.") || strings.Contains(name, ".test.") || name == "conftest.py" {
		return true
	}
	base := strings.TrimSuffix(name, path.Ext(name))
	return strings.HasPrefix(name, "test_") && strings.HasSuffix(name, ".py") || strings.HasSuffix(base, "_test") ||
		strings.HasSuffix(base, "Test") || strings.HasSuffix(base, "Tests")
}
