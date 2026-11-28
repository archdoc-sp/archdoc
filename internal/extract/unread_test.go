package extract

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// What archdoc couldn't read: every file of code no application's reading took in is reported, by
// folder and why — a language archdoc doesn't read, code outside the application it reads, and what
// was left out by design — and nothing it read is. An Android build is the phone app's native code,
// not a library, and a workspace root speaks for none of the code beside its packages.
func TestUnreadSaysWhatWasNotReadAndWhy(t *testing.T) {
	root := tree(t, map[string]string{
		"package.json":                               `{"name": "shop", "private": true}`,
		"pnpm-workspace.yaml":                        "packages:\n  - api\n  - libs/*\n",
		"api/package.json":                           `{"name": "api", "dependencies": {"express": "^4.19.0"}, "scripts": {"start": "node dist/index.js"}}`,
		"api/src/index.ts":                           "import express from 'express'\nconst app = express()\napp.get('/orders', (req, res) => res.json([]))\napp.listen(3000)\n",
		"api/src/index.spec.ts":                      "it('lists orders', () => {})\n",
		"api/src/queries/orders.sql":                 "select * from orders;\n",
		"api/eslint.config.mjs":                      "export default []\n",
		"api/scripts/seed.ts":                        "console.log('seed')\n",
		"libs/util/package.json":                     `{"name": "util", "main": "index.js", "exports": {".": "./index.js"}}`,
		"libs/util/index.ts":                         "export const id = (x: number) => x\n",
		"mobile/android/app/build.gradle":            "plugins {\n  id 'com.android.application'\n  id 'org.jetbrains.kotlin.android'\n}\n",
		"mobile/android/app/src/main/kotlin/Main.kt": "class Main\n",
		"deploy/main.tf":                             "terraform {}\n",
		"deploy/modules/net/vpc.tf":                  "resource \"x\" \"y\" {}\n",
		"install.sh":                                 "echo hi\n",
		"tests/e2e/flow.ts":                          "it('buys', () => {})\n",
	})
	fs, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	find := func(folder, lang string) *core.Unread {
		for i, u := range fs.Unread {
			if u.Folder == folder && u.Language == lang {
				return &fs.Unread[i]
			}
		}
		return nil
	}
	for _, c := range []struct {
		folder, lang string
		kind         core.UnreadKind
		why          string
	}{
		{"mobile/android/app", "Kotlin", core.UnreadLanguage, "Android code"},
		{"api/src/queries", "SQL", core.UnreadLanguage, "SQL archdoc doesn't read"},
		{"api/scripts", "TypeScript", core.UnreadOutside, "TypeScript outside api/src/, where archdoc reads api"},
		{"deploy", "Terraform", core.UnreadLanguage, "infrastructure as code"},
		{"deploy/modules", "Terraform", core.UnreadLanguage, "infrastructure as code"},
		{".", "shell scripts", core.UnreadLanguage, "shell scripts"},
		{"api/src", "TypeScript", core.UnreadTests, "tests"},
		{"tests/e2e", "TypeScript", core.UnreadTests, "tests"},
		{"api", "JavaScript", core.UnreadConfig, "configuration"},
		{"libs/util", "TypeScript", core.UnreadPassed, "a library"},
	} {
		u := find(c.folder, c.lang)
		if u == nil {
			t.Errorf("%s in %s is not reported; reported: %+v", c.lang, c.folder, fs.Unread)
			continue
		}
		if u.Kind != c.kind || !strings.Contains(u.Why, c.why) || u.Files != 1 {
			t.Errorf("%s in %s: %s, %d files, %q — want %s, 1 file, %q", c.lang, c.folder, u.Kind, u.Files, u.Why, c.kind, c.why)
		}
	}
	for _, u := range fs.Unread {
		for _, ex := range u.Examples {
			if ex == "api/src/index.ts" {
				t.Errorf("a file archdoc read is reported as not read: %+v", u)
			}
		}
	}
	for _, a := range fs.Apps {
		if a.Dir == "mobile/android/app" && (!a.Native || a.Role.Container()) {
			t.Errorf("the Android build: native %v, role %s — want native code, not run as a container", a.Native, a.Role)
		}
	}
}
