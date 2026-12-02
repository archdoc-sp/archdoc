package render

import (
	"strings"
	"testing"
	"time"
)

// A downloaded picture keeps its drawing and gains a strip at its foot: the name, the promise,
// and the commit and day it was read from — the same each time it is asked for.
func TestADownloadedPictureSaysWhereItCameFrom(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 200" width="400" height="200">` + "\n" +
		`<rect x="0" y="0" width="400" height="200" fill="#ffffff"/>` + "\n</svg>\n"
	at := time.Date(2026, 11, 28, 21, 0, 0, 0, time.UTC)
	got := Branded(svg, Stamp{Commit: "afe5ea1c0ffee", At: at})
	for _, want := range []string{`viewBox="0 0 400 236"`, `height="236"`, `<rect x="0" y="0" width="400" height="200" fill="#ffffff"/>`,
		">archdoc</tspan>", "Every box and arrow read from the code", "commit afe5ea1 · 28 Nov 2026", `class="archdoc-brand"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// The mark stays out of the reader's drawing (docs/brand.md): the strip is words alone.
	if strings.Contains(got, "<path") || strings.Contains(got, "<g transform") {
		t.Errorf("the strip draws a mark:\n%s", got)
	}
	if !strings.HasSuffix(got, "</svg>\n") || strings.Count(got, "</svg>") != 1 {
		t.Errorf("the picture's end moved:\n%s", got)
	}
	if again := Branded(svg, Stamp{Commit: "afe5ea1c0ffee", At: at}); again != got {
		t.Error("the same picture, branded twice, differs")
	}
	if strings.Contains(Branded(svg, Stamp{}), "commit") {
		t.Error("a stamp with no commit names one")
	}
}

func TestAPictureWithoutASizeIsLeftAsItIs(t *testing.T) {
	for _, svg := range []string{"", "<svg>no size</svg>", "not a picture"} {
		if got := Branded(svg, Stamp{Commit: "abc"}); got != svg {
			t.Errorf("%q became %q", svg, got)
		}
	}
}

// Text a tool opens says archdoc made it in that tool's own comment — PlantUML's inside @startuml.
func TestADownloadedTextSaysWhereItCameFrom(t *testing.T) {
	s := Stamp{Commit: "afe5ea1"}
	if got := BrandedText("mermaid", "flowchart TB\n", s); !strings.HasPrefix(got, "%% Made with archdoc") || !strings.HasSuffix(got, "\nflowchart TB\n") {
		t.Errorf("mermaid: %q", got)
	}
	if got := BrandedText("structurizr", "workspace {}\n", s); !strings.HasPrefix(got, "// Made with archdoc") || !strings.Contains(got, "commit afe5ea1") {
		t.Errorf("structurizr: %q", got)
	}
	if got := BrandedText("plantuml", "@startuml\n!include <C4/C4_Container>\n@enduml\n", s); !strings.HasPrefix(got, "@startuml\n' Made with archdoc") {
		t.Errorf("plantuml: %q", got)
	}
	if got := BrandedText("other", "x", s); got != "x" {
		t.Errorf("an unknown format changed: %q", got)
	}
}
