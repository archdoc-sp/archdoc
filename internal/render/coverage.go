package render

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The coverage report: what archdoc read, what it could not resolve, and what the evidence it had
// cannot state at all.
//
// Every tool in this space produces documentation that looks complete. None of them says what it
// missed. A reader who cannot see the edge of the map has no way to know they are standing at it —
// which is the failure the draw.io experiment produced and the whole provenance design exists to
// prevent. Saying "eight relationships carry no protocol, and here they are" costs nothing and is
// the difference between a document a reader can rely on and one they must verify by hand.
//
// Nothing here is interpretation: every line is a count of facts, a validator finding, or a stated
// limitation of reading configuration.

// CoverageFile sits beside the arc42 sections. It is generated, hence the suffix (hard rule 2).
const CoverageFile = "coverage.generated.md"

// Gap is one thing the configuration does not state, as the validator reported it. Mirrored here
// rather than imported so that rendering does not depend on validation.
type Gap struct {
	Rule    string `json:"rule"` // VAL-03, VAL-06 …
	Element string `json:"element"`
	Message string `json:"message"`
}

// CoverageReport is the report as data: computed once by generate, rendered as the committed
// Markdown, and written as .archdoc/coverage.json for the app and the published site — so the page
// and the document cannot disagree. Every slice is sorted (AC-7).
type CoverageReport struct {
	Source string     `json:"source"`
	Read   []ReadFile `json:"read"`
	Known  []Count    `json:"known"`
	// Complete counts the elements and relationships no validator finding names, out of Items.
	Complete int `json:"complete"`
	Items    int `json:"items"`
	// Traced counts the elements and relationships whose provenance names a file or the catalog,
	// out of Of: the same figure as Known's first line, as numbers for the app.
	Traced int        `json:"traced"`
	Of     int        `json:"of"`
	Gaps   []GapGroup `json:"gaps"`
	// Unconnected are elements nothing reaches and that reach nothing.
	Unconnected []string `json:"unconnected"`
	Limits      []Limit  `json:"limits"`
	// Code is what was read of each running application's code, in directory order.
	Code []CodeRead `json:"code"`
	// Unresolved is what the code does that could not be tied to an element: calls whose
	// address is computed at run time.
	Unresolved []core.Unresolved `json:"unresolved"`
	// Routes and Pages count the entries the code declares.
	Routes   int `json:"routes"`
	Pages    int `json:"pages"`
	Commands int `json:"commands"`
	Jobs     int `json:"jobs"`
	// Tables counts the tables the code declares, and TablesIn names the containers that declare
	// them — each has a data view.
	Tables   int      `json:"tables"`
	TablesIn []string `json:"tables_in"`
	// Dependencies counts the packages the manifests declare that the code uses.
	Dependencies int `json:"dependencies"`
	// Summary is the report's first sentence: what was read, what could not be, and what was read
	// only in part or could not be followed.
	Summary string `json:"summary"`
	// NotRead is the code archdoc did not read and the reader should know of — a language it does not
	// read, or code outside every application it reads — by folder, the largest first.
	NotRead []NotRead `json:"not_read"`
	// LeftOut is what was left out by design — tests, tools' configuration, libraries — by reason.
	LeftOut []LeftOut `json:"left_out"`
}

// NotRead is one line of What archdoc couldn't read: a folder of code, or a language's small
// folders gathered on one line.
type NotRead struct {
	Folders  []string `json:"folders"`
	Language string   `json:"language"`
	Files    int      `json:"files"`
	Examples []string `json:"examples,omitempty"`
	Why      string   `json:"why"`
}

// LeftOut is one reason code was left out by design, with how many files and where.
type LeftOut struct {
	Why     string   `json:"why"`
	Files   int      `json:"files"`
	Folders []string `json:"folders"`
}

// gatheredFolders and gatheredFiles are when small folders of one language, for one reason, become
// one line: a few shell scripts scattered through a repository are one fact, not seven.
const gatheredFolders, gatheredFiles = 3, 3

// notRead splits what was not read into the edge of the map and what was left out by design, each
// the largest first (AC-7).
func notRead(unread []core.Unread) ([]NotRead, []LeftOut) {
	// One folder for one reason is one line, whatever languages it holds: Android's Kotlin, Java and C.
	type fw struct{ folder, why string }
	merged := map[fw]int{}
	var joined []core.Unread
	for _, u := range unread {
		k := fw{u.Folder, u.Why}
		if i, ok := merged[k]; ok && u.Kind.Missed() {
			j := &joined[i]
			j.Files += u.Files
			if !strings.Contains(", "+j.Language+", ", ", "+u.Language+", ") {
				j.Language += ", " + u.Language
			}
			j.Examples = append(j.Examples, u.Examples...)
			sort.Strings(j.Examples)
			if len(j.Examples) > 3 {
				j.Examples = j.Examples[:3]
			}
			continue
		}
		if u.Kind.Missed() {
			merged[k] = len(joined)
		}
		joined = append(joined, u)
	}
	// A folder inside another for the same reason folds into it — deployment/modules into deployment —
	// but never into the repository's top, which would gather everything.
	sort.SliceStable(joined, func(i, j int) bool { return len(joined[i].Folder) < len(joined[j].Folder) })
	var folded []core.Unread
	for _, u := range joined {
		into := -1
		for i, f := range folded {
			if u.Kind.Missed() && f.Kind.Missed() && f.Why == u.Why && f.Folder != "." && strings.HasPrefix(u.Folder, f.Folder+"/") {
				into = i
				break
			}
		}
		if into < 0 {
			folded = append(folded, u)
			continue
		}
		f := &folded[into]
		f.Files += u.Files
		if !strings.Contains(", "+f.Language+", ", ", "+u.Language+", ") {
			f.Language += ", " + u.Language
		}
		f.Examples = append(f.Examples, u.Examples...)
		sort.Strings(f.Examples)
		if len(f.Examples) > 3 {
			f.Examples = f.Examples[:3]
		}
	}
	for i := range folded {
		if l := strings.Split(folded[i].Language, ", "); len(l) > 1 {
			folded[i].Language = andList(l)
		}
	}
	unread = folded
	type lw struct{ lang, why string }
	small := map[lw][]core.Unread{}
	for _, u := range unread {
		if u.Kind.Missed() && u.Files <= gatheredFiles {
			small[lw{u.Language, u.Why}] = append(small[lw{u.Language, u.Why}], u)
		}
	}
	nr := []NotRead{}
	gathered := map[lw]bool{}
	left := map[string]*LeftOut{}
	for _, u := range unread {
		if !u.Kind.Missed() {
			l := left[u.Why]
			if l == nil {
				l = &LeftOut{Why: u.Why}
				left[u.Why] = l
			}
			l.Files += u.Files
			l.Folders = append(l.Folders, u.Folder)
			continue
		}
		k := lw{u.Language, u.Why}
		if g := small[k]; len(g) >= gatheredFolders && u.Files <= gatheredFiles {
			if gathered[k] {
				continue
			}
			gathered[k] = true
			line := NotRead{Language: u.Language, Why: u.Why}
			for _, x := range g {
				line.Folders = append(line.Folders, x.Folder)
				line.Files += x.Files
				line.Examples = append(line.Examples, x.Examples...)
			}
			sort.Strings(line.Folders)
			sort.Strings(line.Examples)
			if len(line.Examples) > 3 {
				line.Examples = line.Examples[:3]
			}
			nr = append(nr, line)
			continue
		}
		nr = append(nr, NotRead{Folders: []string{u.Folder}, Language: u.Language, Files: u.Files, Examples: u.Examples, Why: u.Why})
	}
	sort.SliceStable(nr, func(i, j int) bool {
		if nr[i].Files != nr[j].Files {
			return nr[i].Files > nr[j].Files
		}
		return nr[i].Folders[0] < nr[j].Folders[0]
	})
	lo := make([]LeftOut, 0, len(left))
	for _, l := range left {
		sort.Strings(l.Folders)
		l.Folders = slices.Compact(l.Folders)
		lo = append(lo, *l)
	}
	sort.Slice(lo, func(i, j int) bool {
		if lo[i].Files != lo[j].Files {
			return lo[i].Files > lo[j].Files
		}
		return lo[i].Why < lo[j].Why
	})
	return nr, lo
}

// summary is the report's first sentence, from its own figures.
func summary(r CoverageReport) string {
	apps, files, partial := 0, 0, 0
	for _, c := range r.Code {
		if c.Read {
			apps++
			files += c.Files
		}
		partial += len(c.Partial)
	}
	var b strings.Builder
	switch apps {
	case 0:
		b.WriteString("archdoc read the configuration, and no application's code.")
	case 1:
		fmt.Fprintf(&b, "archdoc read 1 application: %s of code.", count(files, "file", "files"))
	default:
		fmt.Fprintf(&b, "archdoc read %d applications: %s of code.", apps, count(files, "file", "files"))
	}
	if len(r.NotRead) == 0 {
		b.WriteString(" It read all the code it found, but for what it left out by design.")
	} else {
		var named []string
		for i, n := range r.NotRead {
			if i == 3 {
				break
			}
			if len(n.Folders) == 1 {
				named = append(named, "the "+n.Language+" in "+n.Folders[0])
			} else {
				named = append(named, fmt.Sprintf("the %s in %d folders", n.Language, len(n.Folders)))
			}
		}
		more := ""
		if len(r.NotRead) > 3 {
			more = fmt.Sprintf(", and %d more", len(r.NotRead)-3)
		}
		fmt.Fprintf(&b, " It couldn't read %s%s.", andList(named), more)
	}
	var after []string
	if partial > 0 {
		after = append(after, fmt.Sprintf("%s %s read only in part", count(partial, "file", "files"), plural(partial, "was", "were")))
	}
	if n := len(r.Unresolved); n > 0 {
		after = append(after, fmt.Sprintf("%s %s to an address known only at run time", count(n, "call", "calls"), plural(n, "goes", "go")))
	}
	if len(after) > 0 {
		s := andList(after)
		b.WriteString(" " + strings.ToUpper(s[:1]) + s[1:] + ".")
	}
	return b.String()
}

// count is n and its noun, with thousands grouped: "1,761 files".
func count(n int, one, many string) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s + " " + plural(n, one, many)
}

// andList joins phrases as a sentence does: "a, b and c".
func andList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// CodeRead is one application's code: how much was read, and how what it imports was resolved.
// An application in a language archdoc does not read yet is listed with Read false — the edge of
// the map, stated.
type CodeRead struct {
	App        string `json:"app"`       // the application's directory
	Container  string `json:"container"` // the element it is, when one was drawn
	Language   string `json:"language"`
	Read       bool   `json:"read"`
	Root       string `json:"root,omitempty"`
	Files      int    `json:"files"`
	Lines      int    `json:"lines"`
	Components int    `json:"components"`
	// Schemas are the schema files read beside the code — a Prisma schema, SQL migrations — whether
	// or not the code itself was.
	Schemas []string `json:"schemas,omitempty"`
	// Settings are the configuration files read for the addresses they hold: application.yml,
	// appsettings.json.
	Settings []string `json:"settings,omitempty"`
	// Imports counts every import by how it was resolved: path, alias, module, package, unresolved.
	Imports map[core.Resolution]int `json:"imports"`
	// Unresolved are the imports that look like the application's own code and match no file.
	Unresolved []core.Import `json:"unresolved"`
	// Partial are files the parser recovered in; what it read of them is still used.
	Partial []string `json:"partial"`
}

// ReadFile is one file discovery considered, used or passed over, and why.
type ReadFile struct {
	File string `json:"file"`
	Used bool   `json:"used"`
	Why  string `json:"why"`
}

// Count is one line of "how much is known".
type Count struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// GapGroup is the validator's findings under one rule.
type GapGroup struct {
	Rule string `json:"rule"`
	Gaps []Gap  `json:"gaps"`
}

// Limit is something reading configuration cannot know, and what would be needed to know it.
type Limit struct {
	Limit  string `json:"limit"`
	Needed string `json:"needed"`
}

// CoverageJSONFile is where generate writes the report as data, beside model.json.
const CoverageJSONFile = "coverage.json"

// BuildCoverage computes the report.
func BuildCoverage(m core.Model, facts core.FactSet, gaps []Gap) CoverageReport {
	r := CoverageReport{Source: facts.Source, Read: sourcesRead(facts), Known: knownCounts(m, gaps)}
	r.Traced, r.Of = Traced(m)

	byRule := map[string][]Gap{}
	named := map[string]bool{}
	for _, g := range gaps {
		byRule[g.Rule] = append(byRule[g.Rule], g)
		named[g.Element] = true
	}
	rules := make([]string, 0, len(byRule))
	for rule := range byRule {
		rules = append(rules, rule)
	}
	sort.Strings(rules) // AC-7: map iteration is randomised
	r.Gaps = []GapGroup{}
	for _, rule := range rules {
		list := byRule[rule]
		sort.Slice(list, func(i, j int) bool {
			if list[i].Element != list[j].Element {
				return list[i].Element < list[j].Element
			}
			return list[i].Message < list[j].Message
		})
		r.Gaps = append(r.Gaps, GapGroup{Rule: rule, Gaps: list})
	}

	// Completeness is counted at the level configuration speaks to; the code's own coverage is
	// reported per application below.
	component := components(m)
	for _, n := range m.Nodes {
		if component[n.ID] {
			continue
		}
		r.Items++
		if !named[n.ID] {
			r.Complete++
		}
	}
	for _, e := range m.Edges {
		if component[e.From] || component[e.To] {
			continue
		}
		r.Items++
		if !named[e.From+" → "+e.To] {
			r.Complete++
		}
	}
	r.Code = codeRead(m, facts)
	r.NotRead, r.LeftOut = notRead(facts.Unread)
	r.Unresolved = append([]core.Unresolved{}, m.Unresolved...)
	for _, e := range m.Entries {
		switch e.Kind {
		case "page":
			r.Pages++
		case "command":
			r.Commands++
		case "job":
			r.Jobs++
		default:
			r.Routes++
		}
	}
	r.TablesIn = append([]string{}, m.Datas()...)
	r.Dependencies = len(m.Dependencies)
	for _, n := range m.Nodes {
		if n.Kind == core.Table {
			r.Tables++
		}
	}

	r.Unconnected = unconnected(m.Container())
	if r.Unconnected == nil {
		r.Unconnected = []string{}
	}
	r.Limits = limits
	if len(facts.Sources) > 0 {
		r.Limits = make([]Limit, 0, len(limits))
		for _, l := range limits {
			if l.Limit == insideLimit {
				l = Limit{"The structure inside a container whose code archdoc does not read", "A reader for its language — see what code was read"}
			}
			r.Limits = append(r.Limits, l)
		}
	}
	r.Summary = summary(r)
	return r
}

// Coverage renders the report.
func Coverage(m core.Model, facts core.FactSet, gaps []Gap, meta Meta) string {
	r := BuildCoverage(m, facts, gaps)
	var b strings.Builder

	b.WriteString("# Coverage\n\n")
	b.WriteString(meta.stamp())
	b.WriteString("What archdoc read, what it could not resolve, and what configuration cannot state.\n")
	b.WriteString("Published so the edge of the map is visible: everything in the other sections is\n")
	b.WriteString("proven, and this page says where the proof runs out.\n\n")
	b.WriteString(r.Summary + "\n\n")
	if len(r.NotRead) > 0 {
		b.WriteString("## What archdoc couldn't read\n\n")
		for _, n := range r.NotRead {
			fmt.Fprintf(&b, "- `%s` — %s of %s: %s\n", strings.Join(n.Folders, "`, `"), count(n.Files, "file", "files"), n.Language, n.Why)
		}
		b.WriteString("\n")
	}
	if len(r.LeftOut) > 0 {
		b.WriteString("## Left out on purpose\n\n")
		for _, l := range r.LeftOut {
			fmt.Fprintf(&b, "- %s — %s, in `%s`\n", l.Why, count(l.Files, "file", "files"), strings.Join(l.Folders, "`, `"))
		}
		b.WriteString("\n")
	}

	b.WriteString("## What was read\n\n")
	b.WriteString("| File | Used | Why |\n|---|---|---|\n")
	for _, f := range r.Read {
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", f.File, yesNo(f.Used), f.Why)
	}

	b.WriteString("\n## How much is known\n\n")
	b.WriteString("| | Count |\n|---|---|\n")
	for _, c := range r.Known {
		fmt.Fprintf(&b, "| %s | %s |\n", c.Label, c.Value)
	}

	b.WriteString("\n## What could not be resolved\n\n")
	if len(r.Gaps) == 0 {
		b.WriteString("Nothing. Every element and relationship the configuration states is complete.\n")
	}
	for _, g := range r.Gaps {
		fmt.Fprintf(&b, "**%s** — %d\n\n", g.Rule, len(g.Gaps))
		for _, gap := range g.Gaps {
			fmt.Fprintf(&b, "- `%s` — %s\n", gap.Element, gap.Message)
		}
		b.WriteString("\n")
	}
	if len(r.Unconnected) > 0 {
		fmt.Fprintf(&b, "\n**Elements nothing reaches and that reach nothing** — %s.\n",
			strings.Join(r.Unconnected, ", "))
		b.WriteString("This is rarely true of a running system. It usually means the connection is made\n")
		b.WriteString("in application code or at deploy time, where configuration cannot see it. The\n")
		b.WriteString("element is drawn unconnected rather than joined up on a guess.\n")
	}

	if len(r.Code) > 0 {
		b.WriteString("\n## What code was read\n\n")
		b.WriteString("Each running application's own code, parsed. An import is resolved by path, by an alias\n")
		b.WriteString("its configuration declares, or as a module of its own package — in C#, which imports\n")
		b.WriteString("namespaces rather than files, by the types a file names; one that names its own code\n")
		b.WriteString("and matches no file is unresolved, and listed.\n\n")
		b.WriteString("| Application | Language | Files | Lines | Components | Imports resolved | Unresolved | Parsed in part |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|\n")
		for _, c := range r.Code {
			if !c.Read {
				fmt.Fprintf(&b, "| `%s` | %s | not read — archdoc has no reader for %s yet | | | | | |\n", c.App, c.Language, c.Language)
				continue
			}
			own := c.Imports[core.ByPath] + c.Imports[core.ByAlias] + c.Imports[core.ByModule] + c.Imports[core.ByName]
			where := c.Root
			if c.Language == "Go" {
				where = c.App // a Go program: its code starts at its main package, wherever the module is
			}
			fmt.Fprintf(&b, "| `%s` | %s | %d | %d | %d | %d own, %d packages | %d | %d |\n", where, c.Language,
				c.Files, c.Lines, c.Components, own, c.Imports[core.ByPackage], len(c.Unresolved), len(c.Partial))
		}
		for _, c := range r.Code {
			if len(c.Schemas) > 0 {
				fmt.Fprintf(&b, "\n- `%s`: its tables are read from %d schema %s — `%s`", c.App, len(c.Schemas),
					plural(len(c.Schemas), "file", "files"), strings.Join(c.Schemas, "`, `"))
			}
		}
		for _, c := range r.Code {
			if len(c.Settings) > 0 {
				fmt.Fprintf(&b, "\n- `%s`: the addresses it connects to are also read from %d configuration %s — `%s`", c.App, len(c.Settings),
					plural(len(c.Settings), "file", "files"), strings.Join(c.Settings, "`, `"))
			}
		}
		for _, c := range r.Code {
			for _, i := range c.Unresolved {
				fmt.Fprintf(&b, "\n- unresolved: `%s` at `%s`", i.Spec, i.Prov)
			}
		}
		b.WriteString("\n")
	}
	if len(r.Unresolved) > 0 {
		b.WriteString("\n## Calls whose target is computed at run time\n\n")
		b.WriteString("The code makes these calls; nothing in it names where they go. They are listed rather\n")
		b.WriteString("than drawn, and no arrow is guessed for them.\n\n")
		for _, u := range r.Unresolved {
			fmt.Fprintf(&b, "- `%s` — `%s`\n", u.What, u.Prov)
		}
	}

	b.WriteString("\n## What configuration cannot state\n\n")
	b.WriteString("These are not gaps in this repository. They are the limits of the evidence:\n")
	b.WriteString("configuration declares *what exists and what may reach what*, and nothing else.\n\n")
	b.WriteString("| Not knowable from configuration | What would be needed |\n|---|---|\n")
	for _, l := range r.Limits {
		fmt.Fprintf(&b, "| %s | %s |\n", l.Limit, l.Needed)
	}

	return b.String()
}

// sourcesRead lists every file discovery looked at — including the ones it skipped, and why. A
// reader can then tell "archdoc did not look" from "archdoc looked and found nothing".
func sourcesRead(facts core.FactSet) []ReadFile {
	out := []ReadFile{}
	seen := map[string]bool{}
	for _, c := range sortedCandidates(facts.Considered) {
		seen[c.File] = true
		// Discovery's reason says what it found, not what it decided. A candidate it passed
		// over was often perfectly readable — another file simply won — and saying so is the
		// difference between "archdoc could not read this" and "archdoc chose the other one".
		reason := c.Reason
		if !c.Chosen {
			reason = "not selected — " + reason
		}
		out = append(out, ReadFile{File: c.File, Used: c.Chosen, Why: reason})
	}
	if !seen[facts.Source] && facts.Source != "" {
		out = append(out, ReadFile{File: facts.Source, Used: true, Why: "the configuration the model was built from"})
	}
	for _, f := range configFiles(facts) {
		out = append(out, ReadFile{File: f, Used: true, Why: "routing rules read from a mounted gateway configuration"})
	}
	for _, f := range envFiles(facts) {
		out = append(out, ReadFile{File: f, Used: true, Why: "network locations read from environment values"})
	}
	for _, a := range facts.Apps {
		why := a.Why
		switch {
		case a.Deployed != nil && a.Deployed.ByName:
			why += "; runs as the " + a.Deployed.Service + " service — tied by name only"
		case a.Deployed != nil:
			why += "; runs as the " + a.Deployed.Service + " service, built at " + a.Deployed.Prov.String()
		case a.Native:
			why = "not read — " + why
		case !a.Role.Container():
			why = "not a running part of the system — " + why
		}
		file := a.Manifest
		if a.Language == "Go" && a.Prov.File != "" && a.Prov.File != a.Manifest {
			file = a.Prov.File // one program of a module: the file that says package main
		}
		out = append(out, ReadFile{File: file, Used: a.Role.Container(), Why: why})
	}
	if in := facts.Interpolation; in != nil {
		why := "the values Compose's ${VARIABLES} were filled from"
		if in.Sample {
			why = "a sample — Compose's ${VARIABLES} were filled from its defaults, which a real deployment may override"
		}
		out = append(out, ReadFile{File: in.File, Used: true, Why: why})
	}
	return out
}

// Traced is AC-1, counted: of every element and relationship in the model — containers, external
// systems, components, tables, and every arrow between any of them — how many rest on something a
// file states at a line, or on a catalog entry that is named. What a person's rule or a model
// supplied is not counted as traced, whatever it cites.
func Traced(m core.Model) (traced, of int) {
	proven := func(p core.Provenance) bool {
		return p.Known() && (p.Origin == "" || p.Origin == core.Extraction || p.Origin == core.Catalog)
	}
	for _, n := range m.Nodes {
		of++
		if proven(n.Prov) {
			traced++
		}
	}
	for _, e := range m.Edges {
		of++
		for _, p := range e.Prov {
			if proven(p) {
				traced++
				break
			}
		}
	}
	return traced, of
}

func percent(n, of int) string {
	if of == 0 {
		return "nothing to trace"
	}
	// Truncated, never rounded up: 99.96% is not 100%.
	return fmt.Sprintf("%.1f%%", float64(n*1000/of)/10)
}

// knownCounts is the one place the documents say how much of themselves is backed by what.
func knownCounts(m core.Model, gaps []Gap) []Count {
	component := components(m)
	declared, referenced, parts, tables, uses, elements := 0, 0, 0, 0, 0, 0
	for _, n := range m.Nodes {
		if n.Kind == core.Table {
			tables++
			continue
		}
		if component[n.ID] {
			if n.Kind == core.Component {
				parts++
			}
			continue
		}
		elements++
		if n.Evidence == core.Referenced {
			referenced++
			continue
		}
		declared++
	}

	withProtocol, relationships := 0, 0
	isComponent := map[string]bool{}
	for _, n := range m.Nodes {
		isComponent[n.ID] = n.Kind == core.Component
	}
	for _, e := range m.Edges {
		if component[e.From] || component[e.To] {
			if isComponent[e.From] && isComponent[e.To] {
				uses++
			}
			continue
		}
		relationships++
		if e.Technology != "" {
			withProtocol++
		}
	}

	described, interpreted := 0, 0
	for _, n := range m.Nodes {
		if component[n.ID] {
			continue
		}
		if n.Description != "" {
			described++
		}
		if n.DescProv.Origin.Interpretation() || n.NameProv.Origin.Interpretation() ||
			n.TechProv.Origin.Interpretation() {
			interpreted++
		}
	}

	traced, of := Traced(m)
	counts := []Count{
		{"Elements and relationships traced to a file or the catalog", fmt.Sprintf("%d of %d — %s", traced, of, percent(traced, of))},
		{"Elements declared by this repository", fmt.Sprint(declared)},
		{"Elements only referenced — they exist, nothing more is known", fmt.Sprint(referenced)},
		{"Relationships", fmt.Sprint(relationships)},
		{"… of which state a protocol", fmt.Sprint(withProtocol)},
		{"Elements carrying a description", fmt.Sprintf("%d of %d", described, elements)},
		{"Elements carrying any model-written value", fmt.Sprint(interpreted)},
		{"Gaps the validator reported", fmt.Sprint(len(gaps))},
	}
	if parts > 0 {
		counts = append(counts,
			Count{"Components, read from the code", fmt.Sprint(parts)},
			Count{"… and uses between them, each an import", fmt.Sprint(uses)})
	}
	if tables > 0 {
		counts = append(counts, Count{"Tables the code declares", fmt.Sprint(tables)})
	}
	if len(m.Entries) > 0 {
		counts = append(counts, Count{"Routes, pages, commands and jobs the code declares", fmt.Sprint(len(m.Entries))})
	}
	if len(m.Unresolved) > 0 {
		counts = append(counts, Count{"Calls whose target is computed at run time", fmt.Sprint(len(m.Unresolved))})
	}
	return counts
}

func components(m core.Model) map[string]bool {
	out := map[string]bool{}
	for _, n := range m.Nodes {
		if n.Kind.Part() {
			out[n.ID] = true
		}
	}
	return out
}

// codeRead reports each running application's code: read, with how its imports resolved, or not
// read, because archdoc has no reader for its language yet.
func codeRead(m core.Model, facts core.FactSet) []CodeRead {
	containerOf := map[string]string{}
	count := map[string]int{}
	for _, n := range m.Nodes {
		if n.Kind == core.Component {
			count[n.Parent]++
		} else if n.Dir != "" && !n.Kind.Part() {
			containerOf[n.Dir] = n.ID
		}
	}
	sources := map[string]core.Source{}
	for _, s := range facts.Sources {
		sources[s.App] = s
	}
	out := []CodeRead{}
	for _, a := range facts.Apps {
		if !a.Role.Container() {
			continue
		}
		c := CodeRead{App: a.Dir, Container: containerOf[a.Dir], Language: a.Language,
			Imports: map[core.Resolution]int{}, Unresolved: []core.Import{}, Partial: []string{}}
		if s, ok := sources[a.Dir]; ok {
			for _, f := range s.Schemas {
				c.Schemas = append(c.Schemas, f.Path)
			}
			for _, f := range s.Settings {
				c.Settings = append(c.Settings, f.Path)
			}
			// A source with schema files alone is an application whose code was not read.
			c.Read, c.Root, c.Files, c.Components = len(s.Files) > 0, s.Root, len(s.Files), count[c.Container]
			for _, f := range s.Files {
				c.Lines += f.Lines
				if f.Partial {
					c.Partial = append(c.Partial, f.Path)
				}
				for _, i := range f.Imports {
					c.Imports[i.How]++
					if i.How == core.NoMatch {
						c.Unresolved = append(c.Unresolved, i)
					}
				}
			}
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].App < out[j].App })
	return out
}

const insideLimit = "The structure *inside* a container — its modules and components"

// limits is fixed, and deliberately so: these are properties of reading configuration, not of this
// repository. Naming them is how the document stays honest about its own method.
var limits = []Limit{
	{"The order of calls in a scenario", "Application source, or runtime traces"},
	{"What happens on failure — retries, fallbacks, queues", "Application source"},
	{insideLimit, "Application source"},
	{"The shape of the data a container stores", "Tables its code declares, a Prisma schema, or SQL migrations — read where they exist"},
	{"Connections built at runtime from assembled values", "Application source"},
	{"Why any of it is this way", "A person — sections 1, 4 and 9"},
}

func sortedCandidates(in []core.Candidate) []core.Candidate {
	out := append([]core.Candidate(nil), in...)
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// configFiles are the gateway configurations routes were read from, deduplicated.
func configFiles(facts core.FactSet) []string {
	return uniqueSorted(func(add func(string)) {
		for _, r := range facts.Routes {
			add(r.Config)
		}
	})
}

// envFiles are files other than the compose file that endpoints were cited in — the dotenv files
// compose names, which are read for interpolation.
func envFiles(facts core.FactSet) []string {
	return uniqueSorted(func(add func(string)) {
		for _, s := range facts.Services {
			for _, e := range s.Endpoints {
				if e.Prov.File != "" && e.Prov.File != facts.Source {
					add(e.Prov.File)
				}
			}
		}
	})
}

func uniqueSorted(collect func(add func(string))) []string {
	seen := map[string]bool{}
	collect(func(s string) {
		if s != "" {
			seen[s] = true
		}
	})
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
