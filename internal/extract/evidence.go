package extract

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// Evidence: what a repository's people wrote about it, read so an explanation can say what things are
// for — never written, and never a person's architecture chapters (docs/architecture, rule 2).
//
//   - The README's paragraphs, each under the heading it sits in.
//   - Each document's title and opening paragraph, from the documentation folders.
//   - Tests' names: describe and it, a Go test's doc comment or its name, a Python test's name — the
//     behaviours the people who know wrote down. A few from each file, so many files speak.
//   - The words a locale file gives each key (en.json), for the keys pages show.
//
// Each excerpt is bounded, and so is how many are kept: what an explanation may read, not a copy.

const (
	maxExcerpt   = 280 // characters of one excerpt
	maxReadme    = 40  // README paragraphs
	maxDocs      = 80  // documents
	maxTests     = 400 // test names
	testsPerFile = 6
	maxStrings   = 6000 // locale keys kept
)

// docDirs are the folders a project keeps its documentation in.
var docDirs = map[string]bool{"docs": true, "doc": true, "documentation": true, "website": true}

// found are the files evidence is read from, in one walk: documents, test files, English locale files.
type found struct{ docs, tests, locales []string }

func evidenceFiles(root string) found {
	var f found
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && (skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		name := strings.ToLower(d.Name())
		switch {
		case isTest(rel):
			f.tests = append(f.tests, rel)
		case name == "en.json" || name == "en-us.json" || name == "en_us.json":
			switch strings.ToLower(filepath.Base(filepath.Dir(p))) {
			case "i18n", "locales", "locale", "lang", "messages", "translations", "en":
				f.locales = append(f.locales, rel)
			}
		case underDocs(rel) && !strings.HasSuffix(rel, ".generated.md") && !strings.Contains("/"+rel, "/architecture/"):
			if ext := strings.ToLower(filepath.Ext(rel)); ext == ".md" || ext == ".mdx" {
				f.docs = append(f.docs, rel)
			}
		}
		return nil
	})
	return f
}

// Evidence reads what the repository's people wrote: its README and documents, its tests' names, the
// words of its English locale file.
func Evidence(root string) (docs, tests []core.Excerpt, words map[string]core.Literal) {
	f := evidenceFiles(root)
	return writtenOf(root, f.docs), testsOf(root, f.tests), localeStrings(root, f.locales)
}

// writtenOf reads the README and the documents.
func writtenOf(root string, docs []string) []core.Excerpt {
	var out []core.Excerpt
	for _, name := range []string{"README.md", "readme.md", "Readme.md", "README.markdown", "README"} {
		if paras := paragraphs(root, name, false); len(paras) > 0 {
			out = append(out, paras[:min(maxReadme, len(paras))]...)
			break
		}
	}
	// The shallowest first: an overview before a reference page.
	sort.SliceStable(docs, func(i, j int) bool {
		di, dj := strings.Count(docs[i], "/"), strings.Count(docs[j], "/")
		if di != dj {
			return di < dj
		}
		return docs[i] < docs[j]
	})
	n := 0
	for _, rel := range docs {
		if n == maxDocs {
			break
		}
		if paras := paragraphs(root, rel, true); len(paras) > 0 {
			out = append(out, paras[0])
			n++
		}
	}
	return out
}

// underDocs reports a file in a documentation folder.
func underDocs(rel string) bool {
	for _, part := range strings.Split(rel, "/")[:max(0, strings.Count(rel, "/"))] {
		if docDirs[strings.ToLower(part)] {
			return true
		}
	}
	return false
}

var (
	mdHeading = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*$`)
	mdNoise   = regexp.MustCompile(`^(\s*[-*]\s*)?(!\[|\[!\[|<|\||import |export |:::|---|\{%|\[\^)`)
	mdLink    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdMarks   = strings.NewReplacer("**", "", "__", "", "`", "")
	mdAlert   = regexp.MustCompile(`\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*`)
)

// paragraphs reads a Markdown file as excerpts: each paragraph with the heading it sits under; for a
// document, only its title and its opening paragraph, as one.
func paragraphs(root, rel string, opening bool) []core.Excerpt {
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []core.Excerpt
	heading, title := "", ""
	var para []string
	start := 0
	fence, front := false, false
	flush := func() {
		text := strings.TrimSpace(strings.Join(para, " "))
		para = nil
		if utf8.RuneCountInString(text) < 25 || !hasWords(text) {
			return
		}
		if opening {
			if title != "" {
				text = title + " — " + text
			}
		} else if heading != "" {
			text = heading + ": " + text
		}
		out = append(out, core.Excerpt{Text: bound(text), Prov: core.Provenance{File: rel, Line: start}})
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	line := 0
	for sc.Scan() {
		line++
		raw := sc.Text()
		t := strings.TrimSpace(raw)
		switch {
		case line == 1 && t == "---":
			front = true
			continue
		case front:
			if t == "---" {
				front = false
			} else if k, v, ok := strings.Cut(t, ":"); ok && strings.TrimSpace(k) == "title" && title == "" {
				title = strings.Trim(strings.TrimSpace(v), `"'`)
			}
			continue
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			flush()
			fence = !fence
			continue
		case fence:
			continue
		}
		if m := mdHeading.FindStringSubmatch(t); m != nil {
			flush()
			heading = clean(m[1])
			if title == "" {
				title = heading
			}
			continue
		}
		if t == "" || mdNoise.MatchString(t) {
			flush()
			continue
		}
		c := clean(t)
		if c == "" {
			continue // a marker alone: an alert's [!NOTE], a quote's >
		}
		if len(para) == 0 {
			start = line
		}
		para = append(para, c)
		if opening && len(out) > 0 {
			break
		}
	}
	flush()
	if opening && len(out) > 1 {
		out = out[:1]
	}
	return out
}

// clean is Markdown as plain text: a link its words, emphasis and code marks gone.
func clean(s string) string {
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdAlert.ReplaceAllString(s, "")
	s = strings.TrimLeft(s, "-*> ")
	return strings.TrimSpace(mdMarks.Replace(s))
}

// hasWords reports text that is mostly words, not a list of names or a line of symbols.
func hasWords(s string) bool {
	letters, spaces := 0, 0
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			letters++
		case r == ' ':
			spaces++
		}
	}
	return spaces >= 3 && letters*2 > utf8.RuneCountInString(s)
}

// bound bounds an excerpt.
func bound(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxExcerpt {
		return s
	}
	return string([]rune(s)[:maxExcerpt-1]) + "…"
}

var (
	jsTest   = regexp.MustCompile(`^(\s*)(?:describe|it|test|context)(?:\.(?:each\([^)]*\)|only|skip|concurrent))?\(\s*(['"` + "`" + `])(.+?)['"` + "`" + `]\s*,`)
	goTest   = regexp.MustCompile(`^func (Test[A-Z_]\w*)\(\w+ \*testing\.T\)`)
	pyTest   = regexp.MustCompile(`^(\s*)(?:async )?def (test_\w+)\(`)
	pyClass  = regexp.MustCompile(`^class (Test\w*)\b`)
	camelCut = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

// isTest reports a file of tests, by the names the common runners look for.
func isTest(rel string) bool {
	base := filepath.Base(rel)
	switch {
	case strings.HasSuffix(base, "_test.go"):
		return true
	case strings.HasPrefix(base, "test_") && strings.HasSuffix(base, ".py"), strings.HasSuffix(base, "_test.py"):
		return true
	}
	for _, mid := range []string{".spec.", ".test.", ".e2e-spec."} {
		if strings.Contains(base, mid) {
			ext := filepath.Ext(base)
			return ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" || ext == ".mjs"
		}
	}
	return false
}

// testsOf reads the names of the repository's tests: a few from each file, in file order, so many files
// speak; at most maxTests.
func testsOf(root string, files []string) []core.Excerpt {
	sort.Strings(files)
	byFile := make([][]core.Excerpt, len(files))
	for i, rel := range files {
		byFile[i] = testNames(root, rel)
	}
	// Round by round: each file's first, then each file's second, up to testsPerFile.
	var out []core.Excerpt
	for round := 0; round < testsPerFile && len(out) < maxTests; round++ {
		for _, names := range byFile {
			if round < len(names) && len(out) < maxTests {
				out = append(out, names[round])
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Prov.File != out[j].Prov.File {
			return out[i].Prov.File < out[j].Prov.File
		}
		return out[i].Prov.Line < out[j].Prov.Line
	})
	return out
}

// testNames reads one test file's tests: a JavaScript test with the describes around it, a Go test by
// its doc comment's first sentence or its name in words, a Python test by its name in words.
func testNames(root, rel string) []core.Excerpt {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil || len(b) > 2<<20 {
		return nil
	}
	lines := strings.Split(string(b), "\n")
	var out []core.Excerpt
	add := func(text string, line int) {
		out = append(out, core.Excerpt{Text: bound(text), Prov: core.Provenance{File: rel, Line: line}})
	}
	switch {
	case strings.HasSuffix(rel, ".go"):
		for i, l := range lines {
			m := goTest.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			var doc []string
			for j := i - 1; j >= 0 && strings.HasPrefix(lines[j], "//"); j-- {
				doc = append([]string{strings.TrimSpace(strings.TrimPrefix(lines[j], "//"))}, doc...)
			}
			text := strings.TrimSuffix(firstSentence(strings.Join(doc, " ")), ":")
			if text == "" {
				text = words(strings.TrimPrefix(m[1], "Test"))
			}
			add(text, i+1)
		}
	case strings.HasSuffix(rel, ".py"):
		class := ""
		for i, l := range lines {
			if m := pyClass.FindStringSubmatch(l); m != nil {
				class = words(strings.TrimPrefix(m[1], "Test"))
				continue
			}
			if m := pyTest.FindStringSubmatch(l); m != nil {
				text := words(strings.TrimPrefix(m[2], "test_"))
				if m[1] != "" && class != "" {
					text = class + " › " + strings.ToLower(text[:1]) + text[1:]
				}
				add(text, i+1)
			}
		}
	default:
		type open struct {
			indent int
			name   string
		}
		var stack []open
		for i, l := range lines {
			m := jsTest.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			indent := len(m[1])
			for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
				stack = stack[:len(stack)-1]
			}
			kind := strings.TrimSpace(l)[:2]
			if kind == "de" || kind == "co" {
				stack = append(stack, open{indent, m[3]})
				continue
			}
			var path []string
			for _, o := range stack {
				path = append(path, o.name)
			}
			add(strings.Join(append(path, m[3]), " › "), i+1)
		}
	}
	return out
}

// words is a name as words: AGoRepository is "a Go repository", upload_asset "upload asset".
func words(name string) string {
	s := camelCut.ReplaceAllString(name, "$1 $2")
	s = strings.ReplaceAll(s, "_", " ")
	fields := strings.Fields(s)
	for i, f := range fields {
		if len(f) > 1 && unicode.IsUpper(rune(f[0])) && !unicode.IsUpper(rune(f[1])) && i > 0 {
			fields[i] = strings.ToLower(f[:1]) + f[1:]
		}
	}
	if len(fields) > 0 {
		fields[0] = strings.ToUpper(fields[0][:1]) + fields[0][1:]
	}
	return strings.Join(fields, " ")
}

// firstSentence is a comment's first sentence.
func firstSentence(s string) string {
	s = strings.TrimSpace(s)
	for i := 0; i+1 < len(s); i++ {
		if (s[i] == '.' || s[i] == ':') && s[i+1] == ' ' {
			return s[:i+1]
		}
	}
	return s
}

// localeStrings reads the words of the repository's English locale file — en.json in a folder of
// translations — by key, nested keys joined with dots: what a page's $t('upload') shows.
func localeStrings(root string, found []string) map[string]core.Literal {
	if len(found) == 0 {
		return nil
	}
	sort.SliceStable(found, func(i, j int) bool {
		return len(found[i]) < len(found[j]) || len(found[i]) == len(found[j]) && found[i] < found[j]
	})
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(found[0])))
	if err != nil {
		return nil
	}
	var tree map[string]any
	if json.Unmarshal(b, &tree) != nil {
		return nil
	}
	// Where each key's name is first written: the line a key's words are cited at.
	first := map[string]int{}
	for i, l := range strings.Split(string(b), "\n") {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, `"`) {
			if k, _, ok := strings.Cut(t[1:], `"`); ok {
				if _, seen := first[k]; !seen {
					first[k] = i + 1
				}
			}
		}
	}
	lineOf := func(key string) int { return first[key[strings.LastIndex(key, ".")+1:]] }
	out := map[string]core.Literal{}
	var flat func(prefix string, v any)
	flat = func(prefix string, v any) {
		if len(out) >= maxStrings {
			return
		}
		switch x := v.(type) {
		case string:
			out[prefix] = core.Literal{Value: bound(x), Prov: core.Provenance{File: found[0], Line: lineOf(prefix)}}
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				key := k
				if prefix != "" {
					key = prefix + "." + k
				}
				flat(key, x[k])
			}
		}
	}
	flat("", tree)
	return out
}
