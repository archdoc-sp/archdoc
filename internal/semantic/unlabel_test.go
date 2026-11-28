package semantic

import "testing"

// An explanation reads without the facts' labels, wherever the model wrote them — box-office's thesis
// as Haiku wrote it on 28 Nov — a feature named by number is named by name, other brackets stay, and
// a second pass changes nothing.
func TestUnlabel(t *testing.T) {
	it := &Interpretation{
		Thesis: Claim{Text: "Box office is a ticketing system built from a NestJS API (svc:api) that holds all the business rules, and a " +
			"PostgreSQL database (svc:db). Stripe (ext:stripe) takes payment. The main path is feature:1: seats are held for 30 minutes " +
			"(readme:3), Stripe's signed webhook marks the order paid (code:27), and background jobs issue and email the tickets (code:2, code:8).",
			Cites: []string{"svc:api"}},
		Features: []Group{{Name: "Buying tickets", Says: "A buyer picks seats (route:api POST /api/holds) and pays.",
			Process: &Process{Overview: Claim{Text: "A buyer holds seats (code:19), then pays."}, Steps: []ScenarioStep{{Text: "The hold expires (code:1)."}}}}},
		Scenarios:  []Scenario{{Steps: []ScenarioStep{{Text: "Maya buys two seats (test:4)."}}}},
		Review:     []Point{{Text: "Holds last 30 minutes (by default), set in one place (readme:3)."}},
		Supporting: []Support{{What: "A health check (svc:api) for the load balancer."}},
		LeftOut:    []LeftOut{{Text: "It refunds (code:26).", Now: "A buyer asks for a refund (code:26)."}},
	}
	it.Unlabel()
	for got, want := range map[string]string{
		it.Thesis.Text: "Box office is a ticketing system built from a NestJS API that holds all the business rules, and a PostgreSQL database. " +
			"Stripe takes payment. The main path is Buying tickets: seats are held for 30 minutes, Stripe's signed webhook marks the order paid, " +
			"and background jobs issue and email the tickets.",
		it.Features[0].Says:                            "A buyer picks seats and pays.",
		it.Features[0].Process.Overview.Text:           "A buyer holds seats, then pays.",
		it.Features[0].Process.Steps[0].Text:           "The hold expires.",
		it.Scenarios[0].Steps[0].Text:                  "Maya buys two seats.",
		it.Review[0].Text:                              "Holds last 30 minutes (by default), set in one place.",
		it.Supporting[0].What:                          "A health check for the load balancer.",
		it.LeftOut[0].Text + " / " + it.LeftOut[0].Now: "It refunds. / A buyer asks for a refund.",
	} {
		if got != want {
			t.Errorf("\n got %q\nwant %q", got, want)
		}
	}
	before := it.Thesis.Text
	it.Unlabel()
	if it.Thesis.Text != before {
		t.Error("a second pass changed it")
	}
}
