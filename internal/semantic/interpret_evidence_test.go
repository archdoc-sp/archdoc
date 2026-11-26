package semantic

import (
	"context"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// photosWithEvidence is photos with what its people wrote, and its upload's forks.
func photosWithEvidence() core.Model {
	p := func(f string, l int) core.Provenance { return core.Provenance{File: f, Line: l} }
	m := photos()
	m.Evidence = []core.Excerpt{
		{ID: "readme:1", Text: "Photos keeps your photos and videos, backed up from your phone.", Prov: p("README.md", 3)},
		{ID: "doc:1", Text: "Sharing — share an album with the people you choose.", Prov: p("docs/sharing.md", 1)},
		{ID: "test:1", Text: "AssetService › upload › rejects a file over the quota", Prov: p("server/src/asset/asset.service.spec.ts", 12)},
		{ID: "ui:1", Of: "page:web /albums", Text: "Create album", Prov: p("web/src/routes/albums/+page.svelte", 8)},
		{ID: "code:1", Of: "route:server POST /api/assets", Text: "AssetService.upload: Keeps an upload and queues its thumbnails.", Prov: p("server/src/asset/asset.service.ts", 9)},
	}
	for i, f := range m.Flows {
		if f.Entry == "route:server POST /api/assets" {
			m.Flows[i].Steps[2].When = "!duplicate"
			m.Flows[i].Exits = []core.Exit{{Before: 1, At: "AssetService", Depth: 1, Fails: true, When: "user.quota < size",
				What: "BadRequestException('Quota has been exceeded!')", Prov: p("server/src/asset/asset.service.ts", 11)}}
		}
	}
	return m
}

// Both requests carry the evidence its people wrote and how the flows fork: the grouping each seed's
// doc comments and failures, the pages' words and the tests; the writing all of it cited by ID; and a
// feature's own request its main flow step by step with its conditions and early stops, unnumbered so
// the steps keep their numbers. A claim that cites evidence keeps the citation.
func TestTheRequestsCarryTheEvidence(t *testing.T) {
	m := photosWithEvidence()
	plans := InterpretPlans(m)
	group, write := plans[0], plans[1]
	var feature Sized
	for _, p := range plans {
		if p.Stage == "feature" && strings.Contains(p.Prompt, "steps of route:server POST /api/assets") {
			feature = p
		}
	}
	for _, want := range []string{
		"## What its people wrote about it",
		"- Photos keeps your photos and videos, backed up from your phone.",
		"the code says: AssetService.upload: Keeps an upload and queues its thumbnails.",
		"fails with: BadRequestException('Quota has been exceeded!')",
		"page:web /albums: Create album",
		"- AssetService › upload › rejects a file over the quota (asset.service.spec.ts)",
	} {
		if !strings.Contains(group.Prompt, want) {
			t.Errorf("the grouping request does not carry %q:\n%s", want, group.Prompt)
		}
	}
	for _, want := range []string{
		"[readme:1] Photos keeps your photos and videos",
		"[doc:1] Sharing — share an album",
		"[test:1] AssetService › upload › rejects a file over the quota",
		"page:web /albums: [ui:1] Create album",
		"[code:1] AssetService.upload: Keeps an upload and queues its thumbnails. (route:server POST /api/assets)",
		"Fails with: BadRequestException('Quota has been exceeded!').",
	} {
		if !strings.Contains(write.Prompt, want) {
			t.Errorf("the writing request does not carry %q:\n%s", want, write.Prompt)
		}
	}
	for _, want := range []string{
		"[code:1] AssetService.upload: Keeps an upload and queues its thumbnails. (route:server POST /api/assets)",
		"1. AssetController -> AssetService: upload\n     ✕ fails when user.quota < size: BadRequestException('Quota has been exceeded!')\n2.   AssetService -> asset: writes\n3.   AssetService -> AssetThumbnail: queues (only when !duplicate)",
	} {
		if !strings.Contains(feature.Prompt, want) {
			t.Errorf("the upload's own request does not carry %q:\n%s", want, feature.Prompt)
		}
	}
	if !strings.Contains(writeSystem, "[readme:N]") || !strings.Contains(groupSystem, "its tests' names") {
		t.Error("the instructions do not say what the evidence is")
	}

	a := canned(t)
	a.write = strings.Replace(a.write, `"cites":["svc:server","AssetThumbnail","svc:nowhere"]`, `"cites":["svc:server","readme:1","test:1","test:99"]`, 1)
	got, err := Interpret(context.Background(), a.completer("group"), GroupModel, a.completer("write"), Haiku, Depth{}, m)
	if err != nil {
		t.Fatal(err)
	}
	if cites := strings.Join(got.Thesis.Cites, ","); cites != "svc:server,readme:1,test:1" {
		t.Errorf("thesis cites %s: evidence resolves, an excerpt that is not there does not", cites)
	}
}
