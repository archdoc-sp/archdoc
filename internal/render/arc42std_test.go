package render

import (
	"regexp"
	"strings"
	"testing"
)

// A chapter's sub-sections take arc42's numbers, a level below them its own; a link to a heading follows
// it to its new anchor; a heading inside a fenced block is code, and keeps its words.
func TestSubSectionsAreNumberedAsArc42Numbers(t *testing.T) {
	md := "Intro, see [Every flow](#every-flow).\n\n### Business Context\n\n#### Partners\n\n#### Channels\n\n```\n### not a heading\n```\n\n### Every flow\n"
	got := numbered(6, md)
	for _, want := range []string{"### 6.1 Business Context", "#### 6.1.1 Partners", "#### 6.1.2 Channels", "### not a heading", "### 6.2 Every flow", "[Every flow](#62-every-flow)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if numbered(4, "No sub-sections.\n") != "No sub-sections.\n" {
		t.Error("a chapter with no sub-sections changed")
	}
}

// The generated chapters carry arc42's own sub-sections, in its order and its words.
func TestTheChaptersFollowArc42sSubSections(t *testing.T) {
	got := Arc42(shop(), fixtureFacts(), Sections(), meta(), nil)
	for file, wants := range map[string][]string{
		"03-context-and-scope.generated.md":   {"### 3.1 Business Context", "#### 3.1.1 Communication Partners", "### 3.2 Technical Context"},
		"05-building-block-view.generated.md": {"### 5.1 Whitebox Overall System", "#### 5.1.1 Contained Building Blocks", "#### 5.1.2 Important Interfaces", "### 5.2 Level 2", "White Box api"},
		"06-runtime-view.generated.md":        {"### 6.1 "},
		"07-deployment-view.generated.md":     {"### 7.1 Infrastructure Level 1", "Mapping of Building Blocks to Infrastructure"},
		"12-glossary.generated.md":            {"| Term | Definition | Declared at |"},
	} {
		at := 0
		for _, want := range wants {
			i := strings.Index(got[file], want)
			if i < 0 {
				t.Errorf("%s lacks %q:\n%s", file, want, got[file])
				continue
			}
			if i < at {
				t.Errorf("%s says %q out of arc42's order", file, want)
			}
			at = i
		}
	}
	if strings.Contains(got["12-glossary.generated.md"], "\n### ") {
		t.Error("the glossary is one table of terms, with no sub-sections")
	}
}

// The technical context names each channel across the system's edge: who or what is on the other side,
// which container, and over what.
func TestTheTechnicalContextNamesEachChannel(t *testing.T) {
	out := technicalContext(shop())
	if !regexp.MustCompile(`\| User \| reaches in to \| api \|`).MatchString(out) {
		t.Errorf("the user's channel into api is not there:\n%s", out)
	}
	if !regexp.MustCompile(`\| s3\.amazonaws\.com \| is reached by \| api \|`).MatchString(out) {
		t.Errorf("api's channel out to s3 is not there:\n%s", out)
	}
}

// A chapter the team writes asks its questions under arc42's sub-sections where the template has them:
// 1.1–1.3, one per concept in 8, 10.1–10.2. Chapter 11 is titled as arc42 titles it; its file keeps its
// name, so no repository's files move.
func TestTheTeamsChaptersAskUnderArc42sSubSections(t *testing.T) {
	m := shop()
	for section, wants := range map[int][]string{
		1:  {"### 1.1 Requirements Overview", "### 1.2 Quality Goals", "### 1.3 Stakeholders"},
		8:  {"### 8.1 Authentication and Authorisation", "### 8.2 Logging, Metrics and Tracing"},
		10: {"### 10.1 Quality Requirements Overview", "### 10.2 Quality Scenarios"},
	} {
		q := Questions(section, m)
		for _, want := range wants {
			if !strings.Contains(q, want) {
				t.Errorf("section %d lacks %q:\n%s", section, want, q)
			}
		}
	}
	if strings.Contains(Questions(2, m), "###") {
		t.Error("section 2 has no sub-sections in arc42, and gained one")
	}
	s := Sections()[10]
	if s.Title != "Risks and Technical Debts" || s.File() != "11-risks-and-technical-debt.md" {
		t.Errorf("section 11: %q in %s", s.Title, s.File())
	}
}

// The documentation credits the template it follows, with its version.
func TestTheIndexCreditsArc42(t *testing.T) {
	index := Index(shop(), Sections(), meta(), nil)
	if !strings.Contains(index, "[arc42](https://arc42.org)") || !strings.Contains(index, "version "+Arc42Version) ||
		!strings.Contains(index, "Dr. Peter Hruschka, Dr. Gernot Starke and contributors") {
		t.Errorf("the index does not credit arc42:\n%s", index)
	}
}
