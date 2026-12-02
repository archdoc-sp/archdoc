package render

import (
	"regexp"
	"strings"
	"testing"
)

// shopExplained is what an explanation of the shop wrote: a thesis, two processes — ordering told along
// its flow, reporting along one the runtime view does not tell in full — a concept, two areas, an
// example of ordering, and a review with an observation and a question.
func shopExplained() *Explanation {
	return &Explanation{
		Model:  "claude-haiku-5-5",
		Thesis: Said{Text: "A shop: an API takes orders and ships them later.", Cites: []string{"svc:api", "tbl:orders"}},
		Features: []Process{
			{Name: "Placing an order", Says: "A customer orders at the checkout.", Starts: "A customer, at the checkout", Ends: "The order kept",
				Flow: "route:api POST /orders", Overview: Said{Text: "An order is kept and shipped later.", Cites: []string{"route:api POST /orders"}},
				Steps: []string{"The checkout sends the cart.", "The order is kept."}, Fails: Said{Text: "An empty cart is refused."}},
			{Name: "Reading the report", Says: "Staff read the day's orders.", Flow: "route:api GET /nowhere",
				Overview: Said{Text: "The report reads the orders.", Cites: []string{"route:api GET /report"}}, Steps: []string{"It reads the orders."}},
		},
		Concepts:  []Group{{Name: "Orders", Says: "What customers bought.", Members: []string{"tbl:orders", "tbl:shipments"}}},
		Areas:     []Group{{Name: "Ordering", Says: "Takes orders.", Members: []string{"cmp:api/orders"}}, {Name: "Shared", Says: "What every part uses.", Members: []string{"cmp:api/shared", "cmp:db/shared"}, Everywhere: true}},
		AreasOf:   "svc:api",
		Scenarios: []Walk{{Title: "Maya orders a lamp.", Moment: "Sunday evening, on her phone", Feature: "feature:1", Flow: "route:api POST /orders", Steps: []string{"Maya pays.", "Her order is kept."}}},
		Review: []Point{{Kind: "observation", Said: Said{Text: "Orders and shipments share one database.", Cites: []string{"tbl:orders", "tbl:shipments"}}},
			{Kind: "question", Said: Said{Text: "Is the nightly job safe to run twice?", Cites: []string{"job:api nightly"}}}},
	}
}

// The generated sections carry what the explanation wrote where they ask for it — the context the
// thesis, the building blocks the areas, the runtime view each process told above its flow and the
// rest after, the glossary the concepts — every block marked Written by AI and each sentence with what
// it rests on. Without an explanation, nothing of the AI's is written.
func TestTheSectionsCarryTheExplanation(t *testing.T) {
	ex := shopExplained()
	got := Arc42(shop(), fixtureFacts(), Sections(), meta(), ex)
	for file, wants := range map[string][]string{
		"03-context-and-scope.generated.md": {"### 3.1 Business Context", "### 3.2 Technical Context", "*◇ Written by AI (claude-haiku-5-5)",
			"A shop: an API takes orders and ships them later. — *rests on* `svc:api`, `tbl:orders`"},
		"05-building-block-view.generated.md": {"#### 5.2.1 White Box api", "**Its areas.** The parts of `svc:api`", "- **Ordering** — Takes orders. (1 part)",
			"- **Shared** — What every part uses. Nearly every other part uses it. (2 parts)"},
		"06-runtime-view.generated.md": {"**Placing an order** — An order is kept and shipped later. — *rests on* `route:api POST /orders`",
			"*An example: Maya orders a lamp* — Sunday evening, on her phone.", " The processes, as AI told them\n"},
		"12-glossary.generated.md": {"| Term | Definition | Declared at |",
			"| **Orders** | A concept of the domain — *What customers bought.* <sup>`model: claude-haiku-5-5`</sup> Kept in `orders`, `shipments`. | — |"},
	} {
		for _, want := range wants {
			if !strings.Contains(got[file], want) {
				t.Errorf("%s lacks %q:\n%s", file, want, got[file])
			}
		}
	}
	// The context opens with what the system is, before arc42's first sub-section.
	if ctx := got["03-context-and-scope.generated.md"]; strings.Index(ctx, "A shop: an API") > strings.Index(ctx, "### 3.1 Business Context") {
		t.Error("the thesis does not open the context")
	}
	runtime := got["06-runtime-view.generated.md"]
	if !regexp.MustCompile(`(?m)^#### 6\.\d+\.1 Reading the report$`).MatchString(runtime) {
		t.Errorf("a process not told above is not a numbered scenario after:\n%s", runtime)
	}
	if told, rest := strings.Index(runtime, "**Placing an order**"), strings.Index(runtime, " The processes, as AI told them"); told < 0 || told > rest ||
		regexp.MustCompile(`#### [\d.]+ Placing an order`).MatchString(runtime[rest:]) {
		t.Error("a process told above its own flow is not told again after")
	}
	for file, content := range Arc42(shop(), fixtureFacts(), Sections(), meta(), nil) {
		if strings.Contains(content, "Written by AI") || strings.Contains(content, "rests on") {
			t.Errorf("%s carries AI's words with no explanation", file)
		}
	}
}

// Four of the person's chapters get a draft beside them — introduction and goals, solution strategy,
// cross-cutting concepts, risks — in a file of archdoc's own that names the chapter it is for; the
// index says where each is. Constraints, decisions and quality requirements get none, and nothing
// without an explanation.
func TestDraftsSitBesideFourChapters(t *testing.T) {
	drafts := Drafts(Sections(), meta(), shopExplained())
	var names []string
	for _, n := range sortedKeys(drafts) {
		names = append(names, n)
	}
	if strings.Join(names, ",") != "01-introduction-and-goals.draft.generated.md,04-solution-strategy.draft.generated.md,08-cross-cutting-concepts.draft.generated.md,11-risks-and-technical-debt.draft.generated.md" {
		t.Fatalf("drafts %v", names)
	}
	for file, wants := range map[string][]string{
		"01-introduction-and-goals.draft.generated.md": {"# Draft — 1. Introduction and Goals", "[1. Introduction and Goals](01-introduction-and-goals.md), which is yours",
			"- **Placing an order** — A customer orders at the checkout. Starts: A customer, at the checkout.",
			"### 1.1 Requirements Overview", "### 1.2 Quality Goals", "### 1.3 Stakeholders"},
		"04-solution-strategy.draft.generated.md":      {"### How `svc:api` is organised", "- **Ordering** — Takes orders."},
		"08-cross-cutting-concepts.draft.generated.md": {"### 8.1 What every part relies on", "**Shared** — What every part uses.", "### 8.2 The domain's concepts", "- **Orders** — What customers bought."},
		"11-risks-and-technical-debt.draft.generated.md": {"### What the code shows\n\n- Orders and shipments share one database. — *rests on*",
			"### What it cannot settle\n\n- Is the nightly job safe to run twice?"},
	} {
		for _, want := range wants {
			if !strings.Contains(drafts[file], want) {
				t.Errorf("%s lacks %q:\n%s", file, want, drafts[file])
			}
		}
		if !strings.Contains(drafts[file], "<!-- Generated by archdoc") {
			t.Errorf("%s is not stamped as archdoc's", file)
		}
	}
	index := Index(shop(), Sections(), meta(), drafts)
	if !strings.Contains(index, "| 11 | [Risks and Technical Debts](11-risks-and-technical-debt.md) | you | never changed · [a draft by AI](11-risks-and-technical-debt.draft.generated.md) beside it |") {
		t.Errorf("the index does not say where the drafts are:\n%s", index)
	}
	if len(Drafts(Sections(), meta(), nil)) != 0 {
		t.Error("drafts with no explanation")
	}
	noAreas := shopExplained()
	noAreas.Areas = nil
	if _, ok := Drafts(Sections(), meta(), noAreas)["04-solution-strategy.draft.generated.md"]; ok {
		t.Error("a strategy draft with no areas only says the thesis again")
	}
}
