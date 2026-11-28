package render

import "strings"

// Ours reports whether a file in docs/architecture is one only archdoc writes — by its name, so a
// person's own file can never match: the generated documents (*.generated.md), every diagram of
// Views as .svg and .mmd, the overview picture, and mkdocs.yml. The chapters a person writes in are
// not; whether one is still the stub archdoc created is SectionStates' to say.
func Ours(name string) bool {
	if strings.HasSuffix(name, ".generated.md") || name == MkDocsFile || ComponentFile(name) {
		return true
	}
	base, ok := strings.CutSuffix(name, ".svg")
	if !ok {
		base, ok = strings.CutSuffix(name, ".mmd")
	}
	if !ok {
		return false
	}
	switch base {
	case "context", "container", "context-all", "container-all", "dataflow", Deployment, OverviewName:
		return true
	}
	return false
}
