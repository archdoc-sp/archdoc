package code

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// imports indexes every import of a source by "file:line spec".
func imports(src core.Source) map[string]core.Import {
	out := map[string]core.Import{}
	for _, f := range src.Files {
		for _, i := range f.Imports {
			out[i.Prov.String()+" "+i.Spec] = i
		}
	}
	return out
}

func paths(src core.Source) []string {
	var out []string
	for _, f := range src.Files {
		out = append(out, f.Path)
	}
	return out
}

// Immich's server, in miniature: NestJS with ESM imports and a tsconfig paths alias.
func TestTypeScriptImports(t *testing.T) {
	root := tree(t, map[string]string{
		"server/tsconfig.json": `{
  // comments and trailing commas are allowed here
  "compilerOptions": { "paths": { "src/*": ["./src/*"], }, },
}`,
		"server/src/controllers/album.controller.ts": "import { Controller } from '@nestjs/common';\n" +
			"import { AlbumService } from 'src/services/album.service';\n" +
			"import { x } from './helpers.js';\n" +
			"import { readFile } from 'node:fs/promises';\n" +
			"import './missing';\n" +
			"import data from './data.json';\n",
		"server/src/controllers/helpers.ts":               "export const x = 1;\n",
		"server/src/controllers/data.json":                "{}",
		"server/src/controllers/album.controller.spec.ts": "import { AlbumController } from './album.controller';\n",
		"server/src/services/album.service.ts":            "export class AlbumService {}\nconst m = await import('../utils');\nconst r = require('lodash');\n",
		"server/src/utils/index.ts":                       "export {};\n",
		"server/src/types.d.ts":                           "declare module 'x';\n",
		"server/test/fixtures.ts":                         "import 'src/services/album.service';\n",
	})
	src, ok := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	if !ok || src.Root != "server/src" {
		t.Fatalf("read %v, root %q", ok, src.Root)
	}
	want := []string{"server/src/controllers/album.controller.ts", "server/src/controllers/helpers.ts",
		"server/src/services/album.service.ts", "server/src/utils/index.ts"}
	if got := paths(src); len(got) != len(want) {
		t.Fatalf("files %v, want %v (no tests, no declarations, nothing outside src)", got, want)
	}
	cases := map[string]core.Import{
		"server/src/controllers/album.controller.ts:1 @nestjs/common":             {How: core.ByPackage, Package: "@nestjs/common"},
		"server/src/controllers/album.controller.ts:2 src/services/album.service": {How: core.ByAlias, Target: "server/src/services/album.service.ts"},
		"server/src/controllers/album.controller.ts:3 ./helpers.js":               {How: core.ByPath, Target: "server/src/controllers/helpers.ts"},
		"server/src/controllers/album.controller.ts:4 node:fs/promises":           {How: core.ByPackage, Package: "node:fs"},
		"server/src/controllers/album.controller.ts:5 ./missing":                  {How: core.NoMatch},
		"server/src/services/album.service.ts:2 ../utils":                         {How: core.ByPath, Target: "server/src/utils/index.ts"},
		"server/src/services/album.service.ts:3 lodash":                           {How: core.ByPackage, Package: "lodash"},
	}
	got := imports(src)
	for key, w := range cases {
		g, ok := got[key]
		if !ok {
			t.Errorf("no import %s", key)
			continue
		}
		if g.How != w.How || g.Target != w.Target || g.Package != w.Package {
			t.Errorf("%s: %s %q %q, want %s %q %q", key, g.How, g.Target, g.Package, w.How, w.Target, w.Package)
		}
	}
	if _, ok := got["server/src/controllers/album.controller.ts:6 ./data.json"]; ok {
		t.Error("an import of JSON was kept as a dependency between parts of the code")
	}
}

// A SvelteKit component: imports are read from its <script> blocks, cited at their line in the
// .svelte file, and the framework's own modules are the framework's, not unresolved code.
func TestSvelteComponent(t *testing.T) {
	root := tree(t, map[string]string{
		"web/svelte.config.js":        "export default {};\n",
		"web/src/lib/api.ts":          "export const get = 1;\n",
		"web/src/lib/state.svelte.ts": "export const s = $state(0);\n",
		"web/src/lib/Thing.svelte":    "<p>x</p>\n",
		"web/src/routes/+page.svelte": "<script lang=\"ts\">\n" +
			"  import { get, type Options, put as update } from '$lib/api';\n" +
			"  import { goto } from '$app/navigation';\n" +
			"  import type { PageData } from './$types';\n" +
			"  import { s } from '$lib/state.svelte';\n" +
			"  import Thing from '$lib/Thing.svelte';\n" +
			"</script>\n\n<h1>{s}</h1>\n<Thing />\n",
	})
	src, ok := Read(root, core.App{Dir: "web", Language: "TypeScript", Framework: "SvelteKit"}, nil)
	if !ok {
		t.Fatal("not read")
	}
	got := imports(src)
	for key, w := range map[string]core.Import{
		"web/src/routes/+page.svelte:2 $lib/api":          {How: core.ByAlias, Target: "web/src/lib/api.ts"},
		"web/src/routes/+page.svelte:3 $app/navigation":   {How: core.ByPackage, Package: "@sveltejs/kit"},
		"web/src/routes/+page.svelte:4 ./$types":          {How: core.ByPackage, Package: "@sveltejs/kit"},
		"web/src/routes/+page.svelte:5 $lib/state.svelte": {How: core.ByAlias, Target: "web/src/lib/state.svelte.ts"},
		"web/src/routes/+page.svelte:6 $lib/Thing.svelte": {How: core.ByAlias, Target: "web/src/lib/Thing.svelte"},
	} {
		if g := got[key]; g.How != w.How || g.Target != w.Target || g.Package != w.Package {
			t.Errorf("%s: %+v, want %+v", key, g, w)
		}
	}
	// The names an import brings in, as the module exports them; a type runs nothing, a default
	// import names no export.
	for key, want := range map[string]string{
		"web/src/routes/+page.svelte:2 $lib/api":          "get put",
		"web/src/routes/+page.svelte:4 ./$types":          "",
		"web/src/routes/+page.svelte:6 $lib/Thing.svelte": "",
	} {
		if g := strings.Join(got[key].Names, " "); g != want {
			t.Errorf("%s brings in %q, want %q", key, g, want)
		}
	}
}

// The FastAPI template's backend, in miniature: the package is the source root, absolute imports
// start from the directory holding it, and `from x import a, b` imports modules a and b.
func TestPythonImports(t *testing.T) {
	root := tree(t, map[string]string{
		"backend/pyproject.toml":             "[project]\nname = \"app\"\n",
		"backend/app/__init__.py":            "",
		"backend/app/main.py":                "from fastapi import FastAPI\nfrom app.api.routes import items, users\nfrom app.core.config import settings\n",
		"backend/app/api/__init__.py":        "",
		"backend/app/api/routes/__init__.py": "",
		"backend/app/api/routes/items.py":    "from ... import crud\nfrom ..deps import SessionDep\nimport app.models as m\nfrom app.nothing import x\n",
		"backend/app/api/routes/users.py":    "",
		"backend/app/api/deps.py":            "",
		"backend/app/core/__init__.py":       "",
		"backend/app/core/config.py":         "",
		"backend/app/crud.py":                "",
		"backend/app/models.py":              "",
		"backend/tests/test_items.py":        "from app import crud\n",
	})
	src, ok := Read(root, core.App{Dir: "backend", Name: "app", Language: "Python"}, nil)
	if !ok || src.Root != "backend/app" {
		t.Fatalf("read %v, root %q", ok, src.Root)
	}
	got := imports(src)
	for key, w := range map[string]core.Import{
		"backend/app/main.py:1 fastapi":                 {How: core.ByPackage, Package: "fastapi"},
		"backend/app/main.py:2 app.api.routes.items":    {How: core.ByModule, Target: "backend/app/api/routes/items.py"},
		"backend/app/main.py:2 app.api.routes.users":    {How: core.ByModule, Target: "backend/app/api/routes/users.py"},
		"backend/app/main.py:3 app.core.config":         {How: core.ByModule, Target: "backend/app/core/config.py"},
		"backend/app/api/routes/items.py:1 ...crud":     {How: core.ByPath, Target: "backend/app/crud.py"},
		"backend/app/api/routes/items.py:2 ..deps":      {How: core.ByPath, Target: "backend/app/api/deps.py"},
		"backend/app/api/routes/items.py:3 app.models":  {How: core.ByModule, Target: "backend/app/models.py"},
		"backend/app/api/routes/items.py:4 app.nothing": {How: core.NoMatch},
	} {
		g, ok := got[key]
		if !ok {
			t.Errorf("no import %s", key)
			continue
		}
		if g.How != w.How || g.Target != w.Target || g.Package != w.Package {
			t.Errorf("%s: %+v, want %+v", key, g, w)
		}
	}
	for _, p := range paths(src) {
		if p == "backend/tests/test_items.py" {
			t.Error("a test was read as part of the application")
		}
	}
}

// A package inside another application's directory is that package's code, not the host's.
func TestNestedApplicationsAreNotRead(t *testing.T) {
	root := tree(t, map[string]string{
		"mobile/lib/main.ts":          "import './screen';\n",
		"mobile/lib/screen.ts":        "",
		"mobile/packages/ui/index.ts": "",
	})
	src, _ := Read(root, core.App{Dir: "mobile", Language: "TypeScript"}, []string{"mobile", "mobile/packages/ui"})
	for _, p := range paths(src) {
		if p == "mobile/packages/ui/index.ts" {
			t.Error("a nested application was read as part of its host")
		}
	}
}

func TestLanguagesNotReadYet(t *testing.T) {
	if _, ok := Read(t.TempDir(), core.App{Dir: "svc", Language: "Go"}, nil); ok {
		t.Error("Go was read")
	}
}

// Dart: a package's own code is lib/, its own imports are package:<its name>/… or relative, and
// generated files are not read.
func TestDartImports(t *testing.T) {
	root := tree(t, map[string]string{
		"mobile/lib/main.dart":            "import 'dart:async';\nimport 'package:flutter/material.dart';\nimport 'package:phone/utils/hash.dart';\nimport 'pages/home.dart';\nimport 'package:phone/models/user.g.dart';\nimport 'package:phone/missing.dart';\n",
		"mobile/lib/utils/hash.dart":      "",
		"mobile/lib/pages/home.dart":      "export '../utils/hash.dart';\n",
		"mobile/lib/models/user.g.dart":   "",
		"mobile/test/hash_test.dart":      "",
		"mobile/lib/pages/home_test.dart": "",
	})
	src, ok := Read(root, core.App{Dir: "mobile", Name: "phone", Language: "Dart"}, nil)
	if !ok || src.Root != "mobile/lib" || len(src.Files) != 3 {
		t.Fatalf("read %v, root %q, files %v", ok, src.Root, paths(src))
	}
	got := imports(src)
	for key, w := range map[string]core.Import{
		"mobile/lib/main.dart:1 dart:async":                    {How: core.ByPackage, Package: "dart:async"},
		"mobile/lib/main.dart:2 package:flutter/material.dart": {How: core.ByPackage, Package: "flutter"},
		"mobile/lib/main.dart:3 package:phone/utils/hash.dart": {How: core.ByAlias, Target: "mobile/lib/utils/hash.dart"},
		"mobile/lib/main.dart:4 pages/home.dart":               {How: core.ByPath, Target: "mobile/lib/pages/home.dart"},
		"mobile/lib/main.dart:6 package:phone/missing.dart":    {How: core.NoMatch},
		"mobile/lib/pages/home.dart:1 ../utils/hash.dart":      {How: core.ByPath, Target: "mobile/lib/utils/hash.dart"},
	} {
		if g, ok := got[key]; !ok || g.How != w.How || g.Target != w.Target || g.Package != w.Package {
			t.Errorf("%s: %+v, want %+v", key, g, w)
		}
	}
	if len(got) != 6 {
		t.Errorf("%d imports, want 6 (an import of a generated file is not kept)", len(got))
	}
}

// A NestJS controller, in miniature: the class's decorators, what its constructor is given, its
// decorated methods with their summaries, and an enum member a decorator names.
func TestNestFacts(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/enum.ts": "export enum RouteKey {\n  Asset = 'assets',\n}\n",
		"server/src/controllers/asset.controller.ts": "import { RouteKey } from '../enum';\n" +
			"@Controller(RouteKey.Asset)\n" +
			"export class AssetController {\n" +
			"  constructor(private service: AssetService, private repo: Repository<Asset>) {}\n" +
			"  @Get(':id')\n" +
			"  @Endpoint({ summary: 'Get an asset' })\n" +
			"  get() {}\n" +
			"  helper() {}\n" +
			"}\n",
		"server/src/main.ts": "app.setGlobalPrefix('api', { exclude: [] });\n",
	})
	src, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	var ctl core.Class
	var consts []core.Constant
	var prefix *core.Literal
	for _, f := range src.Files {
		for _, c := range f.Classes {
			if c.Name == "AssetController" {
				ctl = c
			}
		}
		consts = append(consts, f.Constants...)
		if f.Prefix != nil {
			prefix = f.Prefix
		}
	}
	if len(ctl.Decorators) != 1 || ctl.Decorators[0].Name != "Controller" || ctl.Decorators[0].ArgExpr != "RouteKey.Asset" {
		t.Errorf("class decorators %+v", ctl.Decorators)
	}
	if len(ctl.Injects) != 2 || ctl.Injects[0].Value != "AssetService" || ctl.Injects[1].Value != "Repository" || ctl.Injects[0].Prov.Line != 4 {
		t.Errorf("injects %+v", ctl.Injects)
	}
	if len(ctl.Methods) != 2 || ctl.Methods[0].Name != "get" || ctl.Methods[1].Name != "helper" || len(ctl.Methods[1].Decorators) != 0 {
		t.Fatalf("methods %+v", ctl.Methods)
	}
	get := ctl.Methods[0].Decorators
	if get[0].Name != "Get" || get[0].Arg != ":id" || get[1].Summary != "Get an asset" || get[1].SummaryProv.Line != 6 {
		t.Errorf("route decorators %+v", get)
	}
	if len(consts) != 1 || consts[0].Name != "RouteKey.Asset" || consts[0].Value != "assets" {
		t.Errorf("constants %+v", consts)
	}
	if prefix == nil || prefix.Value != "api" || prefix.Prov.File != "server/src/main.ts" {
		t.Errorf("prefix %+v", prefix)
	}
}

// What the code says about the network: a URL literal, a host property's default, and calls —
// a literal target is a host, a computed one stays a call, unresolved.
func TestHostsAndCalls(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/config.ts": "export const ml = { urls: [process.env.ML_URL || 'http://immich-machine-learning:3003'] };\n" +
			"export const redis = { host: env.REDIS_HOSTNAME || 'redis', port: 6379 };\n" +
			"// http://in-a-comment:1 is not a literal\n",
		"server/src/client.ts": "await fetch('https://api.example.com/v1');\nawait fetch(new URL('predict', url));\nconst u = `http://ml:3003/${p}`;\n",
		"api/app/__init__.py":  "",
		"api/app/main.py":      "import requests\nrequests.get(\"http://search:9200/_count\")\nrequests.post(url)\nclient = Redis(host=\"cache\")\n",
	})
	src, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	hosts := map[string]core.HostRef{}
	var calls []core.Call
	for _, f := range src.Files {
		for _, h := range f.Hosts {
			hosts[h.Host] = h
		}
		calls = append(calls, f.Calls...)
	}
	if h := hosts["immich-machine-learning"]; h.Scheme != "http" || h.Port != "3003" || h.Prov.Line != 1 || h.Called {
		t.Errorf("ml %+v", h)
	}
	if h := hosts["redis"]; h.Scheme != "" || h.Prov.Line != 2 {
		t.Errorf("redis %+v", h)
	}
	if h := hosts["api.example.com"]; !h.Called {
		t.Errorf("a literal fetched is called: %+v", h)
	}
	if _, ok := hosts["ml"]; !ok {
		t.Error("a template string's literal start names its host")
	}
	if _, ok := hosts["in-a-comment"]; ok {
		t.Error("a URL in a comment was read as a host")
	}
	if len(calls) != 1 || calls[0].Callee != "fetch" || calls[0].Target != "new URL('predict', url)" || calls[0].Prov.Line != 2 {
		t.Errorf("calls %+v", calls)
	}

	py, _ := Read(root, core.App{Dir: "api", Name: "app", Language: "Python"}, nil)
	hosts = map[string]core.HostRef{}
	calls = nil
	for _, f := range py.Files {
		for _, h := range f.Hosts {
			hosts[h.Host] = h
		}
		calls = append(calls, f.Calls...)
	}
	if !hosts["search"].Called || hosts["cache"].Prov.Line != 4 {
		t.Errorf("python hosts %+v", hosts)
	}
	if len(calls) != 1 || calls[0].Callee != "requests.post" {
		t.Errorf("python calls %+v", calls)
	}
}

// FastAPI's route decorators are read as written; the routes themselves are the Python pack's.
func TestPythonDecorators(t *testing.T) {
	root := tree(t, map[string]string{
		"api/app/__init__.py": "",
		"api/app/items.py":    "@router.get(\"/items/{id}\", summary=\"Read an item\")\nasync def read(id: int):\n    pass\n",
	})
	src, _ := Read(root, core.App{Dir: "api", Name: "app", Language: "Python"}, nil)
	var m core.Method
	for _, f := range src.Files {
		for _, c := range f.Classes {
			if len(c.Methods) > 0 {
				m = c.Methods[0]
			}
		}
	}
	if m.Name != "read" || len(m.Decorators) != 1 || m.Decorators[0].Name != "router.get" || m.Decorators[0].Arg != "/items/{id}" || m.Decorators[0].Summary != "Read an item" {
		t.Errorf("%+v", m)
	}
}

// Table classes: a TypeScript field with its decorators, a relation's target, literal options;
// a Python class's bases, keyword arguments and fields with their defining calls.
func TestFieldFacts(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/album.table.ts": "@Table({ name: 'album' })\n" +
			"export class AlbumTable extends Base {\n" +
			"  @ForeignKeyColumn(() => AssetTable, { nullable: true, onDelete: 'SET NULL' })\n" +
			"  thumbnailId!: string | null;\n" +
			"  @Column({ type: 'text' }) description!: string;\n" +
			"}\n",
		"api/app/__init__.py": "",
		"api/app/models.py": "class Item(ItemBase, table=True):\n" +
			"    __tablename__ = \"items\"\n" +
			"    owner_id: uuid.UUID = Field(foreign_key=\"user.id\", nullable=False)\n" +
			"    owner: User | None = Relationship(back_populates=\"items\")\n",
	})
	ts, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	c := ts.Files[0].Classes[0]
	if c.Name != "AlbumTable" || len(c.Extends) != 1 || c.Extends[0] != "Base" || c.Decorators[0].Options["name"] != "album" {
		t.Errorf("class %+v", c)
	}
	if len(c.Fields) != 2 {
		t.Fatalf("fields %+v", c.Fields)
	}
	fk := c.Fields[0]
	if fk.Name != "thumbnailId" || fk.Type != "string | null" || fk.Decorators[0].Target != "AssetTable" || fk.Decorators[0].Options["nullable"] != "true" || fk.Prov.Line != 3 {
		t.Errorf("foreign key field %+v", fk)
	}
	if d := c.Fields[1]; d.Name != "description" || d.Decorators[0].Options["type"] != "text" {
		t.Errorf("column field %+v", d)
	}

	py, _ := Read(root, core.App{Dir: "api", Name: "app", Language: "Python"}, nil)
	var item core.Class
	for _, f := range py.Files {
		for _, cl := range f.Classes {
			if cl.Name == "Item" {
				item = cl
			}
		}
	}
	if len(item.Extends) != 1 || item.Extends[0] != "ItemBase" || item.Options["table"] != "True" {
		t.Errorf("class %+v", item)
	}
	fields := map[string]core.Field{}
	for _, f := range item.Fields {
		fields[f.Name] = f
	}
	if fields["__tablename__"].Value != "items" {
		t.Errorf("__tablename__ %+v", fields["__tablename__"])
	}
	if f := fields["owner_id"]; f.Type != "uuid.UUID" || f.Decorators[0].Name != "Field" || f.Decorators[0].Options["foreign_key"] != "user.id" || f.Decorators[0].Options["nullable"] != "False" {
		t.Errorf("owner_id %+v", f)
	}
	if f := fields["owner"]; f.Decorators[0].Name != "Relationship" {
		t.Errorf("owner %+v", f)
	}
}

// What a method does to its own object, and the tables its queries name — what a flow follows.
func TestMethodBodies(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/album.service.ts": "export class AlbumService extends BaseService {\n" +
			"  constructor(protected albumRepository: AlbumRepository, private logger: Logger) { super() }\n" +
			"  async getAll(id: string) {\n" +
			"    await this.requireAccess(id);\n" +
			"    const rows = await this.albumRepository.getAll(id);\n" +
			"    return this.db.selectFrom('album').where('id', '=', id).execute();\n" +
			"  }\n" +
			"}\n",
	})
	src, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	c := src.Files[0].Classes[0]
	if len(c.Params) != 2 || c.Params[0].Name != "albumRepository" || c.Params[0].Type != "AlbumRepository" {
		t.Errorf("params %+v", c.Params)
	}
	m := c.Methods[0]
	if m.Name != "getAll" || m.Prov.Line != 3 || m.EndLine != 7 {
		t.Errorf("method %s at %d–%d", m.Name, m.Prov.Line, m.EndLine)
	}
	if len(m.Invokes) != 2 || m.Invokes[0].Object != "" || m.Invokes[0].Method != "requireAccess" ||
		m.Invokes[1].Object != "albumRepository" || m.Invokes[1].Method != "getAll" || m.Invokes[1].Prov.Line != 5 {
		t.Errorf("invokes %+v", m.Invokes)
	}
	if len(m.Queries) != 1 || m.Queries[0].Table != "album" || m.Queries[0].Op != "reads" || m.Queries[0].Prov.Line != 6 {
		t.Errorf("queries %+v", m.Queries)
	}
}

// Kysely's common table expressions, in the forms Immich writes them: a CTE is not a table, but
// inside its own definition its name still means the table it is named after.
func TestCommonTableExpressionsAreNotTables(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/album.repository.ts": "export class AlbumRepository {\n" +
			"  getAll() {\n" +
			"    return this.db\n" +
			"      .with('album_user', (qb) => qb.selectFrom('album_user').selectAll())\n" + // 4: the table, kept
			"      .with('cte', (qb) => qb.selectFrom('asset').select('id'))\n" + // 5: asset
			"      .with('agg', (qb) => qb.selectFrom('cte').select('id'))\n" + // 6: a CTE inside another
			"      .with((m) => m('mapping').materialized(), (db) => db.selectFrom('person'))\n" + // 7: person
			"      .with('totals(id, n)', (qb) => qb.selectFrom('stack'))\n" + // 8: stack
			"      .selectFrom('album_user')\n" + // 9: the CTE
			"      .innerJoin('album', 'album.id', 'album_user.albumId')\n" +
			"      .selectFrom('mapping')\n" + // 11: the CTE
			"      .selectFrom('totals')\n" + // 12: the CTE
			"      .execute();\n" +
			"  }\n" +
			"  create(album) {\n" +
			"    return this.db.with('album', (db) => db.insertInto('album').values(album)).selectFrom('album').execute();\n" + // 16
			"  }\n" +
			"  tree() {\n" +
			"    return this.db.withRecursive('up', (qb) => qb.selectFrom('tag').union(qb.selectFrom('up'))).selectFrom('up').execute();\n" + // 19
			"  }\n" +
			"}\n",
	})
	src, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	var got []string
	for _, m := range src.Files[0].Classes[0].Methods {
		for _, q := range m.Queries {
			got = append(got, fmt.Sprintf("%d %s %s", q.Prov.Line, q.Op, q.Table))
		}
	}
	want := []string{"4 reads album_user", "5 reads asset", "7 reads person", "8 reads stack", "16 writes album", "19 reads tag"}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Errorf("queries\n got %v\nwant %v", got, want)
	}
}

// A registry lists what it imports for a framework to wire, as Immich's services/index.ts does. A
// re-exporting index is not one — its importers use what it re-exports — and neither is a file that
// does anything else, or lists anything it did not import.
func TestRegistriesAreRecognised(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/services/index.ts": "import { AlbumService } from 'src/services/album.service';\n" +
			"import { AssetService } from 'src/services/asset.service';\n\n" +
			"// every service, for the module to provide\n" +
			"export const services = [\n  AlbumService,\n  AssetService,\n];\n",
		"server/src/repositories/index.ts": "import { A } from './a';\nimport { B as Bee } from './b';\n" +
			"export const repositories = { A, b: Bee } as const;\n",
		"server/src/lib/index.ts":              "export * from './album';\nexport { Asset } from './asset';\n",
		"server/src/mixed.ts":                  "import { A } from './a';\nexport const all = [A];\nconsole.log(all);\n",
		"server/src/literal.ts":                "import { A } from './a';\nexport const all = [A, 'b'];\n",
		"server/src/function.ts":               "import { A } from './a';\nexport function make() { return new A(); }\n",
		"server/src/album.service.ts":          "export class AlbumService {}\n",
		"server/src/services/asset.service.ts": "export class AssetService {}\n",
	})
	src, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	got := map[string]int{}
	for _, f := range src.Files {
		if f.Registry != nil {
			got[strings.TrimPrefix(f.Path, "server/src/")] = f.Registry.Line
		}
	}
	want := map[string]int{"services/index.ts": 5, "repositories/index.ts": 3}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("registries %v, want %v", got, want)
	}
}

// FastAPI, in miniature: routers and what includes them, a prefix written as a setting, an include
// only made in development, and a docstring.
func TestFastAPIFacts(t *testing.T) {
	root := tree(t, map[string]string{
		"api/app/__init__.py":        "",
		"api/app/routes/__init__.py": "",
		"api/app/routes/items.py":    "router = APIRouter(prefix=\"/items\")\n\n@router.get(\"/{id}\")\ndef read_item(id: int):\n    \"\"\"\n    Get item by ID.\n    \"\"\"\n",
		"api/app/main.py":            "from app.routes import items\napi_router = APIRouter()\napi_router.include_router(items.router)\nif settings.ENV == \"dev\":\n    api_router.include_router(items.router)\napp = FastAPI()\napp.include_router(api_router, prefix=settings.API_V1_STR)\n",
	})
	src, _ := Read(root, core.App{Dir: "api", Name: "app", Language: "Python"}, nil)
	files := map[string]core.SourceFile{}
	for _, f := range src.Files {
		files[f.Path] = f
	}
	items := files["api/app/routes/items.py"]
	if len(items.Routers) != 1 || items.Routers[0].Var != "router" || items.Routers[0].Prefix != "/items" {
		t.Errorf("routers %+v", items.Routers)
	}
	m := items.Classes[0].Methods[0]
	if m.Doc != "Get item by ID" || m.DocProv.Line != 5 {
		t.Errorf("docstring %q at %d", m.Doc, m.DocProv.Line)
	}
	main := files["api/app/main.py"]
	if len(main.Routers) != 2 || main.Routers[1].Kind != "FastAPI" {
		t.Errorf("main routers %+v", main.Routers)
	}
	if len(main.Includes) != 3 || main.Includes[0].Child != "items.router" || main.Includes[1].Condition != `settings.ENV == "dev"` ||
		main.Includes[2].PrefixExpr != "settings.API_V1_STR" {
		t.Errorf("includes %+v", main.Includes)
	}
}

// Express routers, routes and includes; React Router's pages, as JSX and as route objects.
func TestExpressAndReactRouterFacts(t *testing.T) {
	root := tree(t, map[string]string{
		"srv/src/index.js": "const app = express();\nconst router = express.Router();\nrouter.get('/users/:id', getUser);\napp.use('/api', router);\nconst r = await axios.get(url);\n",
		"web/src/App.tsx":  "export const App = () => <Routes><Route path=\"/albums\" element={<Albums />} /></Routes>;\nconst router = createBrowserRouter([{ path: '/people', element: <People /> }]);\n",
	})
	srv, _ := Read(root, core.App{Dir: "srv", Language: "JavaScript"}, nil)
	f := srv.Files[0]
	if len(f.Routers) != 2 || f.Routers[0].Kind != "express" || f.Routers[1].Var != "router" {
		t.Errorf("routers %+v", f.Routers)
	}
	if len(f.Includes) != 1 || f.Includes[0].Parent != "app" || f.Includes[0].Child != "router" || f.Includes[0].Prefix != "/api" {
		t.Errorf("includes %+v", f.Includes)
	}
	var route core.Method
	for _, c := range f.Classes {
		for _, m := range c.Methods {
			if len(m.Decorators) > 0 {
				route = m
			}
		}
	}
	if route.Name != "getUser" || route.Decorators[0].Name != "router.get" || route.Decorators[0].Arg != "/users/:id" {
		t.Errorf("route %+v", route)
	}
	if len(f.Calls) != 1 || f.Calls[0].Callee != "axios.get" {
		t.Errorf("an HTTP client call was read as a route: %+v", f.Calls)
	}
	web, _ := Read(root, core.App{Dir: "web", Language: "TypeScript"}, nil)
	var pages []string
	for _, p := range web.Files[0].Pages {
		pages = append(pages, p.Value)
	}
	if len(pages) != 2 || pages[0] != "/albums" || pages[1] != "/people" {
		t.Errorf("pages %v", pages)
	}
}

// A Prisma schema's models are table classes: scalar fields are columns, a relation's fields carry
// the foreign key, @@map renames the table.
func TestPrismaSchema(t *testing.T) {
	root := tree(t, map[string]string{
		"api/src/index.ts":         "export {};\n",
		"api/prisma/schema.prisma": "model User {\n  id    Int    @id\n  posts Post[]\n}\n\nmodel Post {\n  id       Int     @id @default(autoincrement())\n  title    String? // optional\n  authorId Int\n  author   User    @relation(fields: [authorId], references: [id])\n  @@map(\"posts\")\n}\n",
	})
	src, _ := Read(root, core.App{Dir: "api", Language: "TypeScript"}, nil)
	if len(src.Schemas) != 1 || len(src.Schemas[0].Classes) != 2 {
		t.Fatalf("schemas %+v", src.Schemas)
	}
	post := src.Schemas[0].Classes[1]
	if post.Name != "Post" || post.Decorators[0].Arg != "posts" || len(post.Fields) != 3 || post.Prov.Line != 6 {
		t.Fatalf("post %+v", post)
	}
	if f := post.Fields[0]; f.Name != "id" || f.Decorators[0].Options["primary"] != "true" {
		t.Errorf("id %+v", f)
	}
	if f := post.Fields[1]; f.Decorators[0].Options["nullable"] != "true" || f.Decorators[0].Options["type"] != "String" {
		t.Errorf("title %+v", f)
	}
	if f := post.Fields[2]; f.Name != "authorId" || f.Decorators[0].Target != "User" || f.Prov.Line != 9 {
		t.Errorf("authorId %+v", f)
	}
}

// SQLAlchemy's classic style: the type and the foreign key are arguments of Column.
func TestSQLAlchemyColumns(t *testing.T) {
	root := tree(t, map[string]string{
		"api/app/__init__.py": "",
		"api/app/models.py":   "class Item(Base):\n    __tablename__ = \"items\"\n    id = Column(Integer, primary_key=True)\n    owner_id = Column(Integer, ForeignKey(\"users.id\"), nullable=True)\n",
	})
	src, _ := Read(root, core.App{Dir: "api", Name: "app", Language: "Python"}, nil)
	var item core.Class
	for _, f := range src.Files {
		for _, c := range f.Classes {
			if c.Name == "Item" {
				item = c
			}
		}
	}
	fields := map[string]core.Field{}
	for _, f := range item.Fields {
		fields[f.Name] = f
	}
	if d := fields["owner_id"].Decorators; len(d) != 1 || d[0].Options["foreign_key"] != "users.id" || d[0].Target != "Integer" {
		t.Errorf("owner_id %+v", fields["owner_id"])
	}
	if d := fields["id"].Decorators; len(d) != 1 || d[0].Options["primary_key"] != "True" {
		t.Errorf("id %+v", fields["id"])
	}
}

// A URL records the property that holds it — through a default, a choice or a list — and whether
// the code only starts it: what tells a configured endpoint from a link being built.
func TestURLKeys(t *testing.T) {
	root := tree(t, map[string]string{
		"srv/src/config.ts": "export const c = {\n  versionCheck: { url: isProd ? 'https://version.app.io/v' : 'https://dev.app.io/v' },\n  releaseUrl: `https://code.host.io/tag/${v}`,\n};\nconst note = 'see https://docs.app.io/x';\n",
	})
	src, _ := Read(root, core.App{Dir: "srv", Language: "TypeScript"}, nil)
	hosts := map[string]core.HostRef{}
	for _, h := range src.Files[0].Hosts {
		hosts[h.Host] = h
	}
	if h := hosts["version.app.io"]; h.Key != "url" || h.Built {
		t.Errorf("version %+v", h)
	}
	if h := hosts["dev.app.io"]; h.Key != "url" {
		t.Errorf("dev %+v", h)
	}
	if h := hosts["code.host.io"]; h.Key != "releaseUrl" || !h.Built {
		t.Errorf("release %+v", h)
	}
	if h := hosts["docs.app.io"]; h.Key != "" {
		t.Errorf("a URL in a sentence has no key: %+v", h)
	}
}

// What a method starts out of line: the event an emit names — one, or either of two — and the job
// an object literal is named after, but not the name in the decorator above the method.
func TestEventsAndQueuedJobsAreRead(t *testing.T) {
	root := tree(t, map[string]string{
		"server/src/asset.service.ts": "export class AssetService {\n" +
			"  @OnJob({ name: JobName.AssetDelete, queue: QueueName.Background })\n" +
			"  async remove(force: boolean) {\n" +
			"    await this.eventRepository.emit('AssetDelete', { id });\n" +
			"    await this.eventRepository.emit(force ? 'AssetDeleteAll' : 'AssetTrashAll', { ids });\n" +
			"    await this.jobRepository.queue({ name: JobName.FileDelete, data: { files } });\n" +
			"    jobs.push({ name: 'SidecarWrite', data: { id } });\n" +
			"  }\n" +
			"  private async onDone(item: JobItem) {\n" +
			"    switch (item.name) {\n" +
			"      case JobName.SidecarCheck:\n" +
			"      case 'SidecarWrite': {\n" +
			"        await this.jobRepository.queue({ name: JobName.AssetExtractMetadata, data: item.data });\n" +
			"        break;\n" +
			"      }\n" +
			"      case JobName.SmartSearch:\n" +
			"        log();\n" +
			"        jobs.push({ name: JobName.AssetDetectDuplicates });\n" +
			"    }\n" +
			"  }\n" +
			"}\n",
	})
	src, _ := Read(root, core.App{Dir: "server", Language: "TypeScript"}, nil)
	m := src.Files[0].Classes[0].Methods[0]
	if len(m.Invokes) != 3 || len(m.Invokes[0].Args) != 1 || m.Invokes[0].Args[0] != "AssetDelete" ||
		len(m.Invokes[1].Args) != 2 || m.Invokes[1].Args[1] != "AssetTrashAll" || len(m.Invokes[2].Args) != 0 {
		t.Errorf("invokes %+v", m.Invokes)
	}
	if len(m.Named) != 2 || m.Named[0].Expr != "JobName.FileDelete" || m.Named[0].Prov.Line != 6 || m.Named[1].Value != "SidecarWrite" {
		t.Errorf("named %+v", m.Named)
	}
	if len(m.Named[0].Case) != 0 {
		t.Errorf("a job queued outside a switch has a case: %v", m.Named[0].Case)
	}
	// A job queued in a switch case says which case: its label, and the empty one that falls into it.
	done := src.Files[0].Classes[0].Methods[1].Named
	if len(done) != 2 || strings.Join(done[0].Case, " ") != "JobName.SidecarCheck SidecarWrite" ||
		strings.Join(done[1].Case, " ") != "JobName.SmartSearch" || done[1].Expr != "JobName.AssetDetectDuplicates" {
		t.Errorf("named in a switch %+v", done)
	}
}

// A Python class: its methods, what __init__ says its fields are, calls through self, and calls
// on a local whose class the code states.
func TestPythonClassMethods(t *testing.T) {
	root := tree(t, map[string]string{
		"api/pyproject.toml":  "[project]\nname = \"api\"\n",
		"api/app/__init__.py": "",
		"api/app/service.py": "class UserService(Base):\n" +
			"    def __init__(self, repo: UserRepository, size: int):\n" +
			"        self.repo = repo\n" +
			"        self.cache = Cache(size)\n" +
			"\n" +
			"    def create(self, name):\n" +
			"        self.check(name)\n" +
			"        return self.repo.add(name)\n" +
			"\n" +
			"def handler(service: UserService, session):\n" +
			"    mailer = Mailer()\n" +
			"    service.create('a')\n" +
			"    mailer.send()\n" +
			"    session.commit()\n",
	})
	src, _ := Read(root, core.App{Name: "api", Dir: "api", Language: "Python"}, nil)
	var cls, module core.Class
	for _, f := range src.Files {
		for _, c := range f.Classes {
			if c.Name == "UserService" {
				cls = c
			} else if c.Name == "" {
				module = c
			}
		}
	}
	if len(cls.Params) != 2 || cls.Params[0].Name != "repo" || cls.Params[0].Type != "UserRepository" || cls.Params[1].Type != "Cache" {
		t.Errorf("fields from __init__ %+v", cls.Params)
	}
	if len(cls.Methods) != 2 || cls.Methods[1].Name != "create" {
		t.Fatalf("methods %+v", cls.Methods)
	}
	inv := cls.Methods[1].Invokes
	if len(inv) != 2 || !inv[0].Self || inv[0].Object != "" || inv[0].Method != "check" || !inv[1].Self || inv[1].Object != "repo" || inv[1].Method != "add" {
		t.Errorf("calls through self %+v", inv)
	}
	if len(module.Methods) != 1 || module.Methods[0].Name != "handler" {
		t.Fatalf("module functions %+v — a method is not a module's function", module.Methods)
	}
	byObject := map[string]core.Invocation{}
	for _, i := range module.Methods[0].Invokes {
		byObject[i.Object] = i
	}
	if byObject["service"].Type != "UserService" || byObject["mailer"].Type != "Mailer" || byObject["session"].Type != "" || byObject["service"].Self {
		t.Errorf("locals %+v", module.Methods[0].Invokes)
	}
}

// SQL migrations, folded in file order into the schema they leave — for an application in a
// language whose code is not read, too. The way back is not applied, and neither is a temporary
// table, a comment, or a semicolon inside a function's body.
func TestSQLMigrations(t *testing.T) {
	root := tree(t, map[string]string{
		"api/go.mod": "module api\n",
		"api/migrations/001_init.up.sql": "-- users first\n" +
			"CREATE TABLE users (\n" +
			"  id serial PRIMARY KEY,\n" +
			"  email varchar(255) NOT NULL UNIQUE,\n" +
			"  legacy text\n" +
			");\n" +
			"CREATE TABLE IF NOT EXISTS \"public\".\"posts\" (\n" +
			"  id uuid NOT NULL,\n" +
			"  author_id integer NOT NULL REFERENCES users (id) ON DELETE CASCADE,\n" +
			"  price numeric(10, 2) DEFAULT 0,\n" +
			"  CONSTRAINT posts_pkey PRIMARY KEY (id)\n" +
			");\n" +
			"CREATE TEMP TABLE scratch (id int);\n" +
			"CREATE TABLE drafts (id int);\n",
		"api/migrations/001_init.down.sql": "DROP TABLE users;\nDROP TABLE posts;\n",
		"api/migrations/002_more.up.sql": "CREATE FUNCTION touch() RETURNS trigger AS $$ BEGIN NEW.at = now(); RETURN NEW; END; $$ LANGUAGE plpgsql;\n" +
			"ALTER TABLE users ADD COLUMN team_id int, DROP COLUMN legacy;\n" +
			"/* teams\n   came later */\n" +
			"CREATE TABLE teams (id int PRIMARY KEY, name text);\n" +
			"ALTER TABLE ONLY users ADD CONSTRAINT users_team FOREIGN KEY (team_id) REFERENCES teams(id);\n" +
			"ALTER TABLE posts RENAME TO articles;\n" +
			"ALTER TABLE articles ALTER COLUMN price SET NOT NULL, RENAME COLUMN author_id TO writer_id;\n" +
			"DROP TABLE IF EXISTS drafts CASCADE;\n" +
			"-- +goose Down\n" +
			"DROP TABLE teams;\n",
	})
	src, ok := Read(root, core.App{Name: "api", Dir: "api", Language: "Go"}, nil)
	if !ok || len(src.Files) != 0 {
		t.Fatalf("ok %v, %d code files — want only the schema read", ok, len(src.Files))
	}
	tables := map[string]core.Class{}
	var order []string
	for _, f := range src.Schemas {
		for _, c := range f.Classes {
			tables[c.Name] = c
			order = append(order, c.Name)
		}
	}
	if strings.Join(order, " ") != "users articles teams" {
		t.Fatalf("tables %v, want users, articles (renamed), teams — not scratch, not drafts", order)
	}
	column := func(table, name string) core.Decorator {
		for _, f := range tables[table].Fields {
			if f.Name == name {
				d := f.Decorators[0]
				d.Prov = f.Prov
				return d
			}
		}
		t.Errorf("%s has no column %s: %+v", table, name, tables[table].Fields)
		return core.Decorator{}
	}
	if len(tables["users"].Fields) != 3 || tables["users"].Prov.Line != 2 {
		t.Errorf("users: %d columns at line %d, want id, email, team_id at line 2", len(tables["users"].Fields), tables["users"].Prov.Line)
	}
	if id := column("users", "id"); id.Options["primary"] != "true" || id.Options["type"] != "serial" || id.Options["nullable"] != "" {
		t.Errorf("users.id %+v", id)
	}
	if e := column("users", "email"); e.Options["type"] != "varchar(255)" || e.Options["nullable"] != "" || e.Prov.Line != 4 {
		t.Errorf("users.email %+v", e)
	}
	if team := column("users", "team_id"); team.Target != "teams" || team.Options["nullable"] != "true" || team.Prov.File != "api/migrations/002_more.up.sql" || team.Prov.Line != 2 {
		t.Errorf("users.team_id %+v", team)
	}
	if id := column("articles", "id"); id.Options["primary"] != "true" {
		t.Errorf("articles.id is not the primary key its constraint names: %+v", id)
	}
	if w := column("articles", "writer_id"); w.Target != "users" {
		t.Errorf("articles.writer_id %+v", w)
	}
	if p := column("articles", "price"); p.Options["type"] != "numeric(10, 2)" || p.Options["nullable"] != "" {
		t.Errorf("articles.price %+v", p)
	}
}

// A call to a name that holds a URL is a call to that URL, in Python and in JavaScript; a page
// with no manifest is read with its title; and a script says where it is run from.
func TestSmallProjectsAreRead(t *testing.T) {
	root := tree(t, map[string]string{
		"report.py": "import requests\n\nAPI = \"https://api.example.com/latest\"\n\ndef main():\n    return requests.get(API)\n\nif __name__ == \"__main__\":\n    main()\n",
	})
	src, ok := Read(root, core.App{Name: "x", Dir: ".", Language: "Python", Loose: true}, nil)
	if !ok || len(src.Files) != 1 {
		t.Fatalf("script: ok %v, %d files", ok, len(src.Files))
	}
	f := src.Files[0]
	if len(f.Hosts) != 1 || !f.Hosts[0].Called || f.Hosts[0].Host != "api.example.com" || len(f.Calls) != 0 {
		t.Errorf("hosts %+v, unresolved calls %+v — the named URL is what was called", f.Hosts, f.Calls)
	}
	if f.Main == nil || f.Main.Line != 8 {
		t.Errorf("run directly at %+v, want line 8", f.Main)
	}

	root = tree(t, map[string]string{
		"index.html": "<!doctype html>\n<html><head>\n<title>My todos</title></head><body>\n<script>\n  fetch('https://inline.example.com/hits')\n</script>\n<script src=\"src/app.js\"></script></body></html>\n",
		"src/app.js": "const API = 'https://todos.example.com/api'\nconst other = somewhere()\nfetch(API)\nfetch(other)\n",
	})
	src, ok = Read(root, core.App{Name: "x", Dir: ".", Language: "JavaScript", Loose: true}, nil)
	if !ok || src.Root != "." || len(src.Files) != 2 {
		t.Fatalf("page: ok %v, root %q, %d files — with no manifest, src/ is not a convention to assume, and the page is read too", ok, src.Root, len(src.Files))
	}
	// The page's own <script> block is its code: what it calls is read, at its line in the page.
	if page := src.Files[0]; page.Path != "index.html" || page.Language != "HTML" || len(page.Hosts) != 1 ||
		page.Hosts[0].Host != "inline.example.com" || !page.Hosts[0].Called || page.Hosts[0].Prov.Line != 5 {
		t.Errorf("the page's inline script: %+v", src.Files[0])
	}
	f = src.Files[1]
	if len(f.Hosts) != 1 || !f.Hosts[0].Called || len(f.Calls) != 1 || f.Calls[0].Target != "other" {
		t.Errorf("hosts %+v, unresolved calls %+v", f.Hosts, f.Calls)
	}
	if len(src.Documents) != 1 || src.Documents[0].Value != "My todos" || src.Documents[0].Prov.Line != 3 {
		t.Errorf("documents %+v", src.Documents)
	}
}

// A URL that is a field of one record among many is data the code holds — a page's list of
// companies — and is marked so; two records alike are still settings. Code a framework serves as
// it is, and minified code, is someone else's and is not read.
func TestRowsAndCopiedCode(t *testing.T) {
	root := tree(t, map[string]string{
		"web/package.json": `{"name": "web"}`,
		"web/src/participants.ts": "export const participants = [\n" +
			"  { company: 'A', url: 'https://a.io' },\n  { company: 'B', url: 'https://b.io' },\n  { company: 'C', url: 'https://c.io' },\n]\n",
		"web/src/servers.ts":          "export const servers = [{ url: 'https://eu.api.io' }, { url: 'https://us.api.io' }]\n",
		"web/public/monaco/worker.js": "fetch('https://copied.io/x')\n",
		"web/src/lib/editor.min.js":   "fetch('https://minified.io/x')\n",
		"web/src/lib/index.ts":        "fetch('https://own.io/x')\n",
	})
	src, _ := Read(root, core.App{Dir: "web", Language: "TypeScript"}, nil)
	hosts := map[string]core.HostRef{}
	for _, f := range src.Files {
		for _, h := range f.Hosts {
			hosts[h.Host] = h
		}
	}
	for _, h := range []string{"a.io", "b.io", "c.io"} {
		if !hosts[h].Row || hosts[h].Key != "url" {
			t.Errorf("%s is a field of one of three records: %+v", h, hosts[h])
		}
	}
	if hosts["eu.api.io"].Row {
		t.Error("two servers to try were read as rows of data")
	}
	for _, h := range []string{"copied.io", "minified.io"} {
		if _, ok := hosts[h]; ok {
			t.Errorf("%s: code copied in was read as the application's", h)
		}
	}
	if !hosts["own.io"].Called {
		t.Error("the application's own code was not read")
	}
}

// Java: imports resolve by package path, the module's own base package is where its parts start,
// annotations are decorators, what the constructor and the fields hold is recorded by name, calls
// through a field are kept, and an HTTP client's literal address is a call. Its settings name hosts.
func TestJavaReader(t *testing.T) {
	root := tree(t, map[string]string{
		"pom.xml": "<project/>",
		"src/main/java/com/acme/shop/owner/OwnerResource.java": "package com.acme.shop.owner;\n" +
			"import com.acme.shop.vet.VetClient;\nimport org.springframework.web.bind.annotation.*;\nimport com.acme.shop.missing.Gone;\n" +
			"@RestController\n@RequestMapping(\"/owners\")\nclass OwnerResource {\n" +
			"  private final OwnerRepository owners;\n" +
			"  @Value(\"${vets.url:http://vets-service:8080}\") String vetsUrl;\n" +
			"  OwnerResource(OwnerRepository owners) { this.owners = owners; }\n" +
			"  @GetMapping(value = \"/{id}\") Owner find(@PathVariable int id) { restTemplate.getForObject(\"http://visits-service/x\", String.class); return owners.findById(id); }\n" +
			"}\n",
		"src/main/java/com/acme/shop/owner/OwnerRepository.java": "package com.acme.shop.owner;\ninterface OwnerRepository extends JpaRepository<Owner, Integer> {}\n",
		"src/main/java/com/acme/shop/vet/VetClient.java":         "package com.acme.shop.vet;\npublic class VetClient {}\n",
		"src/main/resources/application.yml":                     "spring:\n  datasource:\n    url: jdbc:mysql://db:3306/shop\neureka:\n  client:\n    serviceUrl:\n      defaultZone: http://discovery:8761/eureka/\n",
		"src/main/resources/application-docker.properties":       "spring.data.redis.host=cache\n# a comment\nai.endpoint=https://api.example.ai/v1\n",
	})
	src, ok := Read(root, core.App{Dir: ".", Name: "shop", Language: "Java"}, nil)
	if !ok || src.Root != "src/main/java/com/acme/shop" {
		t.Fatalf("root %q, want the base package", src.Root)
	}
	imps := imports(src)
	owner := "src/main/java/com/acme/shop/owner/OwnerResource.java"
	if i := imps[owner+":2 com.acme.shop.vet.VetClient"]; i.Target != "src/main/java/com/acme/shop/vet/VetClient.java" {
		t.Errorf("own import: %+v", i)
	}
	if i := imps[owner+":3 org.springframework.web.bind.annotation.*"]; i.How != core.ByPackage || i.Package != "org.springframework.web.bind.annotation" {
		t.Errorf("package import: %+v", i)
	}
	if i := imps[owner+":4 com.acme.shop.missing.Gone"]; i.How != core.NoMatch {
		t.Errorf("an import of the module's own package that matches no file: %+v", i)
	}
	var res, repo core.Class
	hosts := map[string]core.HostRef{}
	for _, f := range src.Files {
		for _, c := range f.Classes {
			switch c.Name {
			case "OwnerResource":
				res = c
			case "OwnerRepository":
				repo = c
			}
		}
		for _, h := range f.Hosts {
			hosts[h.Host] = h
		}
	}
	if len(res.Decorators) != 2 || res.Decorators[1].Name != "RequestMapping" || res.Decorators[1].Arg != "/owners" {
		t.Errorf("class annotations %+v", res.Decorators)
	}
	if len(res.Injects) != 1 || res.Injects[0].Value != "OwnerRepository" {
		t.Errorf("injects %+v", res.Injects)
	}
	m := res.Methods[0]
	if m.Decorators[0].Name != "GetMapping" || m.Decorators[0].Arg != "/{id}" || len(m.Invokes) != 2 || m.Invokes[1].Object != "owners" || m.Invokes[1].Method != "findById" {
		t.Errorf("method %+v", m)
	}
	if !repo.Interface || repo.Options["entity"] != "Owner" || repo.Extends[0] != "JpaRepository" {
		t.Errorf("repository %+v", repo)
	}
	if h := hosts["vets-service"]; h.Key != "url" || h.Port != "8080" {
		t.Errorf("@Value default: %+v", h)
	}
	if !hosts["visits-service"].Called {
		t.Error("a RestTemplate's literal address is a call")
	}

	settings := map[string]core.HostRef{}
	for _, f := range src.Settings {
		for _, h := range f.Hosts {
			settings[h.Host] = h
		}
	}
	if h := settings["db"]; h.Scheme != "mysql" || h.Key != "spring.datasource.url" || h.Prov.Line != 3 {
		t.Errorf("a jdbc URL in application.yml: %+v", h)
	}
	if h := settings["discovery"]; h.Key != "eureka.client.serviceUrl.defaultZone" || h.Prov.Line != 7 {
		t.Errorf("a nested YAML key: %+v", h)
	}
	if h := settings["cache"]; h.Scheme != "" || h.Prov.File != "src/main/resources/application-docker.properties" || h.Prov.Line != 1 {
		t.Errorf("a host property in a profile's properties: %+v", h)
	}
}

// C#: a file uses another when it names a type the other declares — a namespace is not a file;
// a using of a namespace the project does not declare is a package. Attributes are decorators;
// minimal APIs are routers with prefixes; a Razor page's code-behind is a page; a connection string
// names its server.
func TestCSharpReader(t *testing.T) {
	root := tree(t, map[string]string{
		"src/Api/Api.csproj": "<Project/>",
		"src/Api/Controllers/OrdersController.cs": "using Microsoft.AspNetCore.Mvc;\nusing Shop.Api.Services;\nnamespace Shop.Api.Controllers;\n" +
			"[ApiController]\n[Route(\"api/[controller]\")]\npublic class OrdersController(IOrderService orders) : ControllerBase\n{\n" +
			"    [HttpGet(\"{id}\")]\n    public Order Get(int id) => orders.Find(id);\n}\n",
		"src/Api/Services/OrderService.cs": "namespace Shop.Api.Services;\npublic interface IOrderService { Order Find(int id); }\n" +
			"public class OrderService : IOrderService\n{\n    private readonly HttpClient _http;\n    public Order Find(int id) { _http.GetAsync(\"http://payments:8080/x\"); return null; }\n}\n",
		"src/Api/Models/Order.cs": "namespace Shop.Api.Models;\npublic class Order { public int Id { get; set; } public int Total => 0; }\n",
		"src/Api/Endpoints.cs": "public static class Endpoints {\n    public static void Map(this IEndpointRouteBuilder app) {\n" +
			"        var api = app.MapGroup(\"/api/catalog\");\n        api.MapGet(\"/items/{id}\", GetItem);\n    }\n}\n",
		"src/Api/Pages/Basket/Checkout.cshtml.cs": "public class CheckoutModel : PageModel { }\n",
		"src/Api/obj/Debug/Generated.cs":          "public class Generated {}\n",
		"src/Api/appsettings.Docker.json":         "{\n  \"ConnectionStrings\": {\n    \"Catalog\": \"Server=sqlserver,1433;Database=Catalog;\"\n  },\n  \"Payments\": { \"BaseUrl\": \"http://payments:8080\" }\n}\n",
	})
	src, ok := Read(root, core.App{Dir: "src/Api", Name: "Api", Language: "C#"}, nil)
	if !ok {
		t.Fatal("nothing read")
	}
	files := map[string]core.SourceFile{}
	for _, f := range src.Files {
		files[strings.TrimPrefix(f.Path, "src/Api/")] = f
	}
	if _, read := files["obj/Debug/Generated.cs"]; read {
		t.Error("the build's output was read as code")
	}
	targets := map[string]core.Import{}
	for _, i := range files["Controllers/OrdersController.cs"].Imports {
		targets[i.Spec] = i
	}
	if i := targets["IOrderService"]; i.How != core.ByName || i.Target != "src/Api/Services/OrderService.cs" {
		t.Errorf("a type the controller names: %+v", i)
	}
	if i := targets["Order"]; i.Target != "src/Api/Models/Order.cs" {
		t.Errorf("a type the controller names: %+v", i)
	}
	if i := targets["Microsoft.AspNetCore.Mvc"]; i.How != core.ByPackage {
		t.Errorf("a namespace from outside: %+v", i)
	}
	if _, ok := targets["Shop.Api.Services"]; ok {
		t.Error("a using of the project's own namespace was kept as an import")
	}
	ctl := files["Controllers/OrdersController.cs"].Classes[0]
	if ctl.Decorators[1].Name != "Route" || ctl.Decorators[1].Arg != "api/[controller]" || ctl.Injects[0].Value != "IOrderService" ||
		ctl.Methods[0].Decorators[0].Name != "HttpGet" || ctl.Methods[0].Decorators[0].Arg != "{id}" || ctl.Methods[0].Invokes[0].Object != "orders" {
		t.Errorf("controller %+v", ctl)
	}
	if svc := files["Services/OrderService.cs"]; !svc.Classes[0].Interface || svc.Classes[1].Extends[0] != "IOrderService" || !svc.Hosts[0].Called {
		t.Errorf("service %+v", svc.Classes)
	}
	if order := files["Models/Order.cs"].Classes[0]; len(order.Fields) != 1 || order.Fields[0].Name != "Id" {
		t.Errorf("a computed property was taken for a stored one: %+v", order.Fields)
	}
	ep := files["Endpoints.cs"]
	if len(ep.Routers) != 2 || ep.Routers[1].Var != "api" || ep.Routers[1].Prefix != "/api/catalog" || ep.Includes[0].Parent != "app" ||
		ep.Classes[1].Methods[0].Decorators[0].Name != "api.get" || ep.Classes[1].Methods[0].Name != "GetItem" {
		t.Errorf("minimal API: routers %+v, includes %+v, classes %+v", ep.Routers, ep.Includes, ep.Classes)
	}
	if p := files["Pages/Basket/Checkout.cshtml.cs"].Pages; len(p) != 1 || p[0].Value != "/Basket/Checkout" {
		t.Errorf("razor page %+v", p)
	}
	var hosts []core.HostRef
	for _, f := range src.Settings {
		hosts = append(hosts, f.Hosts...)
	}
	if len(hosts) != 2 || hosts[0].Host != "sqlserver" || hosts[0].Scheme != "sqlserver" || hosts[0].Prov.Line != 3 || hosts[1].Key != "BaseUrl" {
		t.Errorf("appsettings hosts %+v", hosts)
	}
}

// A unique column is read three ways: inline, as a constraint on one column, and as a unique index of
// its own — and a constraint over several columns makes none of them unique alone. A unique foreign key
// is what makes a relationship one-to-one.
func TestSQLUniqueColumns(t *testing.T) {
	root := tree(t, map[string]string{
		"api/go.mod": "module api\n",
		"api/migrations/001.sql": "CREATE TABLE orders (id uuid PRIMARY KEY, code text UNIQUE, a int, b int, UNIQUE (a, b));\n" +
			"CREATE TABLE refunds (id uuid PRIMARY KEY, order_id uuid NOT NULL, email text, CONSTRAINT one_each UNIQUE (order_id));\n" +
			"CREATE UNIQUE INDEX refunds_email ON refunds (email);\n",
	})
	src, _ := Read(root, core.App{Name: "api", Dir: "api", Language: "Go"}, nil)
	unique := map[string]bool{}
	for _, f := range src.Schemas {
		for _, c := range f.Classes {
			for _, fd := range c.Fields {
				unique[c.Name+"."+fd.Name] = fd.Decorators[0].Options["unique"] == "true"
			}
		}
	}
	for col, want := range map[string]bool{"orders.code": true, "orders.a": false, "orders.b": false, "refunds.order_id": true, "refunds.email": true, "refunds.id": false} {
		if unique[col] != want {
			t.Errorf("%s unique %v, want %v", col, unique[col], want)
		}
	}
}
