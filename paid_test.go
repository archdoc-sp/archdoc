package archdoc

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/semantic"
)

// What a run is shown before it sends prices each request on its own, as it will be charged: 155 small
// requests on Haiku are not one long prompt.
func TestTheEstimatePricesEachRequest(t *testing.T) {
	small := semantic.Planned{Prompt: strings.Repeat("x", 2_500)} // about 1,000 tokens
	plans := make([]Plan, 155)
	for i := range plans {
		plans[i] = small
	}
	usd, known := estimate(semantic.Haiku, plans, 250*155)
	in := float64(small.Bytes()) / bytesPerToken * 155
	if want := (in*0.10 + 250*155*0.50) / 1e6; !known || usd < want*0.999 || usd > want*1.001 {
		t.Errorf("155 small requests: $%f, want $%f", usd, want)
	}
}
