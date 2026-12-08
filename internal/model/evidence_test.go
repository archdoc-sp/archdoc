package model

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The evidence in the model, each excerpt citable by its ID: the README's paragraphs and the documents'
// openings, the tests' names, the words each page shows — a translation key given its English words, a
// key with none left out — and the doc comments of a flow's handler and of the method it calls first.
func TestEvidenceIsCitedInTheModel(t *testing.T) {
	ctl, svc, page := "server/src/controllers/album.controller.ts", "server/src/services/album.service.ts", "web/src/routes/albums/+page.svelte"
	fs := immichLike()
	fs.Written = []core.Excerpt{{Text: "Shop sells what people make.", Prov: cite("README.md", 3)},
		{Text: "Orders — how an order is placed.", Prov: cite("docs/orders.md", 1)}}
	fs.Tests = []core.Excerpt{{Text: "AlbumService › getAll › lists the albums shared with you", Prov: cite("server/src/services/album.service.spec.ts", 9)}}
	fs.Strings = map[string]core.Literal{"albums": {Value: "Albums", Prov: cite("i18n/en.json", 4)}}
	fs.Sources[0].Files = []core.SourceFile{
		{Path: ctl, Language: "TypeScript", Lines: 20, Classes: []core.Class{{
			Name: "AlbumController", Prov: cite(ctl, 4),
			Decorators: []core.Decorator{{Name: "Controller", Arg: "albums", HasArg: true, Prov: cite(ctl, 3)}},
			Params:     []core.Param{{Name: "service", Type: "AlbumService"}},
			Methods: []core.Method{{Name: "getAll", Prov: cite(ctl, 8), EndLine: 10, Doc: "Lists the albums.", DocProv: cite(ctl, 6),
				Decorators: []core.Decorator{{Name: "Get", Prov: cite(ctl, 7)}},
				Invokes:    []core.Invocation{{Object: "service", Method: "getAll", Prov: cite(ctl, 9)}}}},
		}}},
		{Path: svc, Language: "TypeScript", Lines: 30, Classes: []core.Class{{Name: "AlbumService",
			Methods: []core.Method{{Name: "getAll", Prov: cite(svc, 10), EndLine: 12, Doc: "Every album the user owns or was given.", DocProv: cite(svc, 9),
				Queries: []core.Query{{Table: "album", Op: "reads", Prov: cite(svc, 11)}}}}}}},
	}
	fs.Apps = append(fs.Apps, core.App{Name: "web", Dir: "web", Manifest: "web/package.json", Role: core.RoleWeb, Framework: "SvelteKit",
		Language: "TypeScript", FrameworkProv: cite("web/package.json", 4), Prov: cite("web/package.json", 1)})
	fs.Sources = append(fs.Sources, core.Source{App: "web", Root: "web/src", Framework: "SvelteKit", Files: []core.SourceFile{
		{Path: page, Language: "Svelte", Lines: 30, Shown: []core.Literal{
			{Value: "t:albums", Prov: cite(page, 3)}, {Value: "t:missing_key", Prov: cite(page, 4)}, {Value: "New album", Prov: cite(page, 8)}}},
	}})
	m := Derive(fs)
	var got []string
	for _, x := range m.Evidence {
		got = append(got, x.ID+" "+x.Of+" | "+x.Text+" @"+x.Prov.String())
	}
	want := []string{
		"readme:1  | Shop sells what people make. @README.md:3",
		"doc:1  | Orders — how an order is placed. @docs/orders.md:1",
		"test:1  | AlbumService › getAll › lists the albums shared with you @server/src/services/album.service.spec.ts:9",
		"ui:1 page:web /albums | Albums @" + page + ":3",
		"ui:2 page:web /albums | New album @" + page + ":8",
		"code:1 route:server GET /albums | AlbumController.getAll: Lists the albums. @" + ctl + ":6",
		"code:2 route:server GET /albums | AlbumService.getAll: Every album the user owns or was given. @" + svc + ":9",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("evidence\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
}
