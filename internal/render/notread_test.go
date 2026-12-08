package render

import (
	"slices"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The report's lines: one folder for one reason is one line whatever its languages; a folder inside
// another for the same reason folds into it, but never into the repository's top; small folders of
// one language are gathered; what was left out by design is apart, each folder named once.
func TestNotReadLines(t *testing.T) {
	lang := func(folder, language string, files int, why string) core.Unread {
		return core.Unread{Folder: folder, Kind: core.UnreadLanguage, Language: language, Files: files, Examples: []string{folder + "/x"}, Why: why}
	}
	android := "Android code"
	tf := "infrastructure as code"
	sh := "shell scripts: archdoc doesn't read them"
	nr, lo := notRead([]core.Unread{
		lang("mobile/android/app", "Kotlin", 35, android),
		lang("mobile/android/app", "Java", 1, android),
		lang("deploy/modules", "Terraform", 13, tf),
		lang("deploy", "Terraform", 1, tf),
		lang(".", "shell scripts", 1, sh),
		lang("ops", "shell scripts", 2, sh),
		lang("tools", "shell scripts", 1, sh),
		{Folder: "e2e", Kind: core.UnreadTests, Language: "TypeScript", Files: 70, Why: "tests"},
		{Folder: "e2e", Kind: core.UnreadTests, Language: "JavaScript", Files: 1, Why: "tests"},
		{Folder: "web", Kind: core.UnreadTests, Language: "TypeScript", Files: 5, Why: "tests"},
	})
	type line struct {
		folders  []string
		language string
		files    int
	}
	var got []line
	for _, n := range nr {
		got = append(got, line{n.Folders, n.Language, n.Files})
	}
	want := []line{
		{[]string{"mobile/android/app"}, "Kotlin and Java", 36},
		{[]string{"deploy"}, "Terraform", 14},
		{[]string{".", "ops", "tools"}, "shell scripts", 4},
	}
	if len(got) != len(want) {
		t.Fatalf("lines: %+v, want %+v", got, want)
	}
	for i := range want {
		if !slices.Equal(got[i].folders, want[i].folders) || got[i].language != want[i].language || got[i].files != want[i].files {
			t.Errorf("line %d: %+v, want %+v", i, got[i], want[i])
		}
	}
	if len(lo) != 1 || lo[0].Files != 76 || !slices.Equal(lo[0].Folders, []string{"e2e", "web"}) {
		t.Errorf("left out on purpose: %+v — want the tests once, 76 files in e2e and web", lo)
	}
}

// The first sentence says what was read, what could not be — the three largest, then how many more —
// and what was read only in part or couldn't be followed.
func TestTheReportsFirstSentence(t *testing.T) {
	r := CoverageReport{
		Code: []CodeRead{{Read: true, Files: 1200, Partial: []string{"a", "b"}}, {Read: true, Files: 561}},
		NotRead: []NotRead{
			{Folders: []string{"mobile/android/app"}, Language: "Kotlin and Java"},
			{Folders: []string{"server/src/queries"}, Language: "SQL"},
			{Folders: []string{".", "ops"}, Language: "shell scripts"},
			{Folders: []string{"deploy"}, Language: "Terraform"},
		},
		Unresolved: []core.Unresolved{{What: "fetch(url)"}},
	}
	want := "archdoc read 2 applications: 1,761 files of code. It couldn't read the Kotlin and Java in mobile/android/app, " +
		"the SQL in server/src/queries and the shell scripts in 2 folders, and 1 more. 2 files were read only in part and " +
		"1 call goes to an address known only at run time."
	if got := summary(r); got != want {
		t.Errorf("summary:\n got %s\nwant %s", got, want)
	}
	if got := summary(CoverageReport{Code: []CodeRead{{Read: true, Files: 3}}}); got != "archdoc read 1 application: 3 files of code. It read all the code it found, but for what it left out by design." {
		t.Errorf("all read: %s", got)
	}
}
