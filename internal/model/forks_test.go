package model

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

func pos(file string, line, col int) core.Provenance {
	return core.Provenance{File: file, Line: line, Column: col}
}

// A flow carries its forks: each step the condition it is made under, each method it follows where it stops
// early. A helper that leads nowhere is no step, but how it fails is how the call fails: its throw stays,
// as the caller's; its early returns go with it.
func TestFlowsCarryTheirForks(t *testing.T) {
	ctl, svc, repo := "server/src/controllers/album.controller.ts", "server/src/services/album.service.ts",
		"server/src/repositories/album.repository.ts"
	fs := immichLike()
	fs.Sources[0].Files = []core.SourceFile{
		{Path: ctl, Language: "TypeScript", Lines: 20, Classes: []core.Class{{
			Name: "AlbumController", Prov: cite(ctl, 4),
			Decorators: []core.Decorator{{Name: "Controller", Arg: "albums", HasArg: true, Prov: cite(ctl, 3)}},
			Params:     []core.Param{{Name: "service", Type: "AlbumService"}},
			Methods: []core.Method{{Name: "getAll", Prov: cite(ctl, 8), EndLine: 10,
				Decorators: []core.Decorator{{Name: "Get", Prov: cite(ctl, 7)}},
				Invokes:    []core.Invocation{{Object: "service", Method: "getAll", Prov: pos(ctl, 9, 5)}}}},
		}}},
		{Path: svc, Language: "TypeScript", Lines: 30, Classes: []core.Class{{
			Name: "AlbumService", Params: []core.Param{{Name: "albumRepository", Type: "AlbumRepository"}},
			Methods: []core.Method{
				{Name: "getAll", Prov: cite(svc, 10), EndLine: 20,
					Invokes: []core.Invocation{{Method: "validate", Prov: pos(svc, 11, 5)},
						{Object: "albumRepository", Method: "getAll", Prov: pos(svc, 14, 7)}},
					Branches: []core.Branch{{When: "!dto", From: pos(svc, 12, 15), To: pos(svc, 12, 40)},
						{When: "dto.shared", From: pos(svc, 13, 20), To: pos(svc, 15, 5)}},
					Exits: []core.Stop{{What: "return []", Prov: pos(svc, 12, 17)}}},
				{Name: "validate", Prov: cite(svc, 22), EndLine: 26,
					Branches: []core.Branch{{When: "!ok", From: pos(svc, 23, 14), To: pos(svc, 23, 50)},
						{When: "!dto.name", From: pos(svc, 24, 20), To: pos(svc, 24, 40)}},
					Exits: []core.Stop{{Fails: true, What: "BadRequestException('bad')", Prov: pos(svc, 23, 15)},
						{What: "return", Prov: pos(svc, 24, 22)}}},
			},
		}}},
		{Path: repo, Language: "TypeScript", Lines: 30, Classes: []core.Class{{Name: "AlbumRepository",
			Methods: []core.Method{{Name: "getAll", Prov: cite(repo, 5), EndLine: 9,
				Queries: []core.Query{{Table: "album", Op: "reads", Prov: pos(repo, 6, 5)}}}}}}},
	}
	m := Derive(fs)
	if len(m.Flows) != 1 {
		t.Fatalf("flows %+v", m.Flows)
	}
	f := m.Flows[0]
	var steps []string
	for _, s := range f.Steps {
		steps = append(steps, s.From+">"+s.To+":"+s.Call+" when "+s.When)
	}
	wantSteps := []string{"AlbumController>AlbumService:getAll when ", "AlbumService>AlbumRepository:getAll when dto.shared",
		"AlbumRepository>table:album:reads when "}
	if !sameList(steps, wantSteps) {
		t.Errorf("steps %q\nwant %q", steps, wantSteps)
	}
	var exits []string
	for _, x := range f.Exits {
		exits = append(exits, fmt.Sprintf("%d %s@%d %v %s when %s :%d", x.Before, x.At, x.Depth, x.Fails, x.What, x.When, x.Prov.Line))
	}
	wantExits := []string{"1 AlbumService@1 true BadRequestException('bad') when !ok :23", "1 AlbumService@1 false return [] when !dto :12"}
	if !sameList(exits, wantExits) {
		t.Errorf("exits %q\nwant %q", exits, wantExits)
	}
}

// Outside its pages, an application's own code calls routes too: a client's function in a component, and
// a request a helper sends to a path — its method the helper's own when the call does not say it. Each is
// a caller of the route it reaches; a request that could be several routes is none of them.
func TestAnApplicationsOwnCallsAreCallersOfRoutes(t *testing.T) {
	ctl := "server/src/controllers/album.controller.ts"
	page, comp, upload, utils := "web/src/routes/albums/+page.svelte", "web/src/lib/AlbumCard.svelte",
		"web/src/lib/upload.ts", "web/src/lib/utils.ts"
	fs := immichLike()
	methods := &fs.Sources[0].Files[1].Classes[0].Methods
	*methods = append(*methods,
		core.Method{Name: "create", Prov: cite(ctl, 12), Decorators: []core.Decorator{{Name: "Post", Prov: cite(ctl, 11)}}},
		core.Method{Name: "remove", Prov: cite(ctl, 16), Decorators: []core.Decorator{{Name: "Delete", Arg: ":id", HasArg: true, Prov: cite(ctl, 15)}}},
		core.Method{Name: "update", Prov: cite(ctl, 20), Decorators: []core.Decorator{{Name: "Put", Arg: ":id", HasArg: true, Prov: cite(ctl, 19)}}})
	fs.Apps = append(fs.Apps,
		core.App{Name: "web", Dir: "web", Manifest: "web/package.json", Role: core.RoleWeb, Framework: "SvelteKit", Language: "TypeScript",
			FrameworkProv: cite("web/package.json", 4), Prov: cite("web/package.json", 1),
			Requires: []core.Requirement{{Name: "@x/sdk", Prov: cite("web/package.json", 6)}}},
		core.App{Name: "@x/sdk", Dir: "packages/sdk", Manifest: "packages/sdk/package.json", Role: core.RoleLibrary, Prov: cite("packages/sdk/package.json", 1)})
	fs.APIs = []core.API{{File: "open-api/spec.json", Prov: cite("open-api/spec.json", 3),
		Operations: []core.Operation{
			{Method: "GET", Path: "/albums", ID: "getAllAlbums", Prov: cite("open-api/spec.json", 7)},
			{Method: "POST", Path: "/albums", ID: "createAlbum", Prov: cite("open-api/spec.json", 12)},
			{Method: "DELETE", Path: "/albums/{id}", ID: "deleteAlbum", Prov: cite("open-api/spec.json", 20)}},
		Clients: []core.APIClient{{App: "packages/sdk", Dir: "packages/sdk/src", How: "its code names 3 of the 3 paths", Prov: cite("packages/sdk/src/client.ts", 1)}}}}
	sdk := func(file string, line int, names ...string) core.Import {
		return core.Import{Spec: "@x/sdk", Package: "@x/sdk", How: core.ByPackage, Names: names, Prov: cite(file, line)}
	}
	fs.Sources = append(fs.Sources, core.Source{App: "web", Root: "web/src", Framework: "SvelteKit", Files: []core.SourceFile{
		{Path: comp, Language: "TypeScript", Lines: 9, Imports: []core.Import{sdk(comp, 2, "deleteAlbum")},
			Classes: []core.Class{{Methods: []core.Method{{Name: "remove", Prov: cite(comp, 5), EndLine: 7,
				Invokes: []core.Invocation{{Method: "deleteAlbum", Free: true, Prov: cite(comp, 6)}}}}}}},
		{Path: page, Language: "TypeScript", Lines: 30, Imports: []core.Import{sdk(page, 2, "getAllAlbums")},
			Classes: []core.Class{{Methods: []core.Method{{Name: "load", Prov: cite(page, 8), EndLine: 10,
				Invokes: []core.Invocation{{Method: "getAllAlbums", Free: true, Prov: cite(page, 9)}}}}}}},
		{Path: upload, Language: "TypeScript", Lines: 20,
			Imports: []core.Import{{Spec: "$lib/utils", Target: utils, How: core.ByAlias, Names: []string{"send"}, Prov: cite(upload, 1)}},
			Requests: []core.Request{{Callee: "send", Path: "/albums", Prov: cite(upload, 5)},
				{Callee: "fetch", Path: "/albums/{}", Method: "PUT", Prov: cite(upload, 9)},
				{Callee: "fetch", Path: "/albums/{}", Prov: cite(upload, 12)}}},
		{Path: utils, Language: "TypeScript", Lines: 20,
			Classes: []core.Class{{Methods: []core.Method{{Name: "send", Sends: "POST", Prov: cite(utils, 3), EndLine: 9}}}}},
	}})
	m := Derive(fs)
	callers := map[string][]string{}
	for _, e := range m.Entries {
		for _, c := range e.Callers {
			callers[e.ID] = append(callers[e.ID], c.Container+" "+c.Call+" "+c.Prov.String()+" — "+c.Note)
		}
	}
	want := map[string][]string{
		"route:server DELETE /api/albums/:id": {"app:web deleteAlbum " + comp + ":6 — operation deleteAlbum, called through @x/sdk"},
		"route:server POST /api/albums":       {"app:web send " + upload + ":5 — a request to /albums, send sends POST when not told"},
		"route:server PUT /api/albums/:id":    {"app:web fetch " + upload + ":9 — a request to /albums/{}, its method stated"},
	}
	for id, w := range want {
		if !sameList(callers[id], w) {
			t.Errorf("%s: callers %q\nwant %q", id, callers[id], w)
		}
	}
	// The page's own call is its flow's, not a caller; the request with no method could be two routes.
	if len(callers) != len(want) {
		t.Errorf("callers of %s", strings.Join(keysOfCallers(callers), ", "))
	}
}

func keysOfCallers(m map[string][]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sameList(a, b []string) bool {
	return strings.Join(a, "\x00") == strings.Join(b, "\x00") && len(a) == len(b)
}
