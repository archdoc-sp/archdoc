package serve

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/extract"
	"github.com/cruzambrociogl/archdoc/internal/model"
	"github.com/cruzambrociogl/archdoc/internal/render"
	"github.com/cruzambrociogl/archdoc/internal/store"
	"github.com/cruzambrociogl/archdoc/web"
)

// repo copies a fixture repository somewhere writable and gives it the history generate would:
// two versions, one run, a generated document and the human stubs.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	src := filepath.Join("..", "..", "testdata", "rules")
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(root, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(root, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}

	facts, err := extract.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	m := model.Derive(facts)

	h, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if _, _, err := h.Save(m, nil, "abc123", "test"); err != nil {
		t.Fatal(err)
	}
	grown := m
	grown.Nodes = append(append([]core.Node(nil), m.Nodes...), core.Node{
		ID: "svc:cache", Name: "cache", Kind: core.Datastore, Evidence: core.Declared,
		Prov: core.Provenance{File: "docker-compose.yml", Line: 99},
	})
	if _, _, err := h.Save(grown.Normalise(), nil, "def456", "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.SaveRun(store.Run{Status: "ok", EgressMode: "structure-only", Model: "claude-opus-5",
		Requests: 1, BytesSent: 12, Exchanges: []store.Exchange{{Method: "POST", URL: "https://api", Status: 200, Body: `{"x":1}`}}}); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(root, docsDir)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, render.IndexFile), []byte("# generated\n"), 0o644)
	for name, content := range render.Stubs(m, render.Sections(), render.Meta{}) {
		os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
		render.RecordStub(root, docsDir, name)
	}
	return root
}

func server(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	root := repo(t)
	s, err := New(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	return ts, root
}

func get(t *testing.T, ts *httptest.Server, path string) (int, []byte) {
	t.Helper()
	req, _ := http.NewRequest("GET", ts.URL+path, nil)
	req.Host = "localhost"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func TestSummaryAndVersions(t *testing.T) {
	ts, _ := server(t)

	code, b := get(t, ts, "/api/summary")
	if code != 200 {
		t.Fatalf("summary: %d %s", code, b)
	}
	var sum map[string]any
	json.Unmarshal(b, &sum)
	if sum["versions"].(float64) != 2 || sum["runs"].(float64) != 1 {
		t.Errorf("summary: %s", b)
	}

	if code, b := get(t, ts, "/api/versions"); code != 200 || !strings.Contains(string(b), "def456") {
		t.Errorf("versions: %d %s", code, b)
	}
}

// The canvas is the committed SVG, drawn by the same code. Every element is a group with its id,
// which is what the page attaches clicks to.
func TestCanvasIsTheEngineSVG(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/svg?view=container")
	if code != 200 || !strings.HasPrefix(string(b), "<svg") {
		t.Fatalf("svg: %d %.80s", code, b)
	}
	if !strings.Contains(string(b), `<g id="svc:api">`) {
		t.Error("an element is not addressable by its id")
	}
	if code, _ := get(t, ts, "/api/svg?view=nonsense"); code != 404 {
		t.Errorf("an unknown view was accepted: %d", code)
	}
}

// The scene is the view and the layout the SVG is drawn from: every element the view holds has a
// box, so the app can draw exactly what is committed.
func TestSceneCarriesTheLayout(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/scene?view=container")
	if code != 200 {
		t.Fatalf("scene: %d %s", code, b)
	}
	var sc struct {
		View   string      `json:"view"`
		Model  core.Model  `json:"model"`
		Layout core.Layout `json:"layout"`
	}
	if err := json.Unmarshal(b, &sc); err != nil {
		t.Fatal(err)
	}
	if sc.View != "container" || len(sc.Model.Nodes) == 0 {
		t.Fatalf("scene: view %q with %d elements", sc.View, len(sc.Model.Nodes))
	}
	boxes := map[string]bool{}
	for _, bx := range sc.Layout.Boxes {
		boxes[bx.ID] = true
	}
	for _, n := range sc.Model.Nodes {
		if !boxes[n.ID] {
			t.Errorf("%s has no box in the layout", n.ID)
		}
	}
	if code, _ := get(t, ts, "/api/scene?view=nonsense"); code != 404 {
		t.Errorf("an unknown view was accepted: %d", code)
	}
}

func TestDiffBetweenVersions(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/diff?from=1&to=2")
	if code != 200 {
		t.Fatalf("diff: %d %s", code, b)
	}
	if !strings.Contains(string(b), `"structural": true`) || !strings.Contains(string(b), "svc:cache") {
		t.Errorf("the added element is not in the diff: %s", b)
	}
}

func TestRunsShowExactlyWhatWasSent(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/runs/1")
	if code != 200 || !strings.Contains(string(b), `{\"x\":1}`) {
		t.Errorf("run: %d %s", code, b)
	}
	if code, _ := get(t, ts, "/api/runs/99"); code != 404 {
		t.Errorf("a missing run: %d", code)
	}
}

func TestRulesShowWhatTheyDid(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/rules")
	if code != 200 {
		t.Fatalf("rules: %d %s", code, b)
	}
	if !strings.Contains(string(b), `"set_name"`) || !strings.Contains(string(b), "rules.yaml") {
		t.Errorf("the compiled operations are missing: %.300s", b)
	}
}

// OUT-03 in the app: generated documents are served, human sections are refused — not read.
func TestHumanSectionsAreNeverRead(t *testing.T) {
	ts, root := server(t)

	if code, b := get(t, ts, "/api/docs/"+render.IndexFile); code != 200 || !strings.Contains(string(b), "generated") {
		t.Errorf("a generated document was not served: %d", code)
	}

	secret := "This sentence is mine."
	os.WriteFile(filepath.Join(root, docsDir, "01-introduction-and-goals.md"), []byte(secret), 0o644)
	code, b := get(t, ts, "/api/docs/01-introduction-and-goals.md")
	if code != 403 {
		t.Errorf("a human section was served: %d", code)
	}
	if strings.Contains(string(b), secret) {
		t.Error("the content of a human section left the server")
	}

	if code, _ := get(t, ts, "/api/docs/..%2Fdocker-compose.yml"); code == 200 {
		t.Error("a path outside the documentation directory was served")
	}

	// AI's draft beside a human section is archdoc's own file: listed and served, the section still not.
	draft := "# Draft — 1. Introduction and Goals"
	os.WriteFile(filepath.Join(root, docsDir, "01-introduction-and-goals.draft.generated.md"), []byte(draft), 0o644)
	if _, b := get(t, ts, "/api/docs"); !strings.Contains(string(b), "01-introduction-and-goals.draft.generated.md") {
		t.Errorf("the draft is not listed: %s", b)
	}
	if code, b := get(t, ts, "/api/docs/01-introduction-and-goals.draft.generated.md"); code != 200 || string(b) != draft {
		t.Errorf("the draft was not served: %d", code)
	}
}

// The PDF of the whole documentation carries the team's own chapters: the one read of them, on
// request, of the seven files archdoc created and nothing else — never a link out of the folder,
// never written.
func TestTeamChaptersAreReadOnlyForThePDF(t *testing.T) {
	ts, root := server(t)
	dir := filepath.Join(root, docsDir)

	mine := "# 1. Introduction and Goals\n\nThis sentence is mine.\n"
	file := filepath.Join(dir, "01-introduction-and-goals.md")
	os.WriteFile(file, []byte(mine), 0o644)
	before, _ := os.Stat(file)
	code, b := get(t, ts, "/api/yours/01-introduction-and-goals.md")
	if code != 200 || string(b) != mine {
		t.Errorf("the team's chapter was not read for the PDF: %d %q", code, b)
	}
	if after, _ := os.Stat(file); !after.ModTime().Equal(before.ModTime()) {
		t.Error("reading the team's chapter changed it")
	}

	// Only the seven chapters a person writes: not a generated one, not any other file.
	for _, p := range []string{"/api/yours/03-context-and-scope.generated.md", "/api/yours/README.md", "/api/yours/..%2Fdocker-compose.yml"} {
		if code, _ := get(t, ts, p); code == 200 {
			t.Errorf("%s was served", p)
		}
	}

	// A link is not followed, wherever it leads.
	link := filepath.Join(dir, "02-architecture-constraints.md")
	os.Remove(link)
	if err := os.Symlink(filepath.Join(root, "docker-compose.yml"), link); err != nil {
		t.Fatal(err)
	}
	if code, b := get(t, ts, "/api/yours/02-architecture-constraints.md"); code == 200 || strings.Contains(string(b), "services:") {
		t.Errorf("a link was followed: %d %.80s", code, b)
	}

	// Gone is not found; too long is refused, not cut.
	os.Remove(filepath.Join(dir, "04-solution-strategy.md"))
	if code, _ := get(t, ts, "/api/yours/04-solution-strategy.md"); code != 404 {
		t.Errorf("a missing chapter: %d", code)
	}
	os.WriteFile(filepath.Join(dir, "08-cross-cutting-concepts.md"), bytes.Repeat([]byte("x"), maxYours+1), 0o644)
	if code, _ := get(t, ts, "/api/yours/08-cross-cutting-concepts.md"); code != 400 {
		t.Errorf("a chapter over the limit: %d", code)
	}
}

// The questions for a human section come from the model, so they can be shown without opening the
// file a person owns. A generated section has none.
func TestQuestionsComeFromTheModel(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/questions?section=1")
	if code != 200 {
		t.Fatalf("questions: %d %s", code, b)
	}
	var q struct {
		Markdown string `json:"markdown"`
	}
	if err := json.Unmarshal(b, &q); err != nil || !strings.Contains(q.Markdown, "- ") {
		t.Errorf("no questions for section 1: %s", b)
	}
	if code, _ := get(t, ts, "/api/questions?section=3"); code != 400 {
		t.Errorf("a generated section was given questions: %d", code)
	}
}

// Coverage is served as generate wrote it, and its absence says what to do rather than failing.
func TestCoverageIsServedAsWritten(t *testing.T) {
	ts, root := server(t)
	if code, b := get(t, ts, "/api/coverage"); code != 404 || !strings.Contains(string(b), "generate") {
		t.Errorf("no report yet: %d %s", code, b)
	}
	os.MkdirAll(filepath.Join(root, ".archdoc"), 0o755)
	os.WriteFile(filepath.Join(root, ".archdoc", render.CoverageJSONFile), []byte(`{"items":3,"complete":2}`), 0o644)
	if code, b := get(t, ts, "/api/coverage"); code != 200 || !strings.Contains(string(b), `"items":3`) {
		t.Errorf("report: %d %s", code, b)
	}
}

func TestCompletenessReportsSections(t *testing.T) {
	ts, root := server(t)
	os.WriteFile(filepath.Join(root, docsDir, "04-solution-strategy.md"), []byte("written\n"), 0o644)

	code, b := get(t, ts, "/api/completeness")
	if code != 200 {
		t.Fatalf("completeness: %d %s", code, b)
	}
	s := string(b)
	if !strings.Contains(s, `"not started"`) || !(strings.Contains(s, `"written"`) || strings.Contains(s, `"may be stale"`)) {
		t.Errorf("states: %s", s)
	}
}

// A web page elsewhere can make a browser call localhost. Checking the Host header is what stops
// it reading the model through a rebound DNS name.
func TestOnlyThisMachineIsServed(t *testing.T) {
	ts, _ := server(t)
	req, _ := http.NewRequest("GET", ts.URL+"/api/summary", nil)
	req.Host = "evil.example"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("a request for another host was served: %d", resp.StatusCode)
	}
}

func TestNoHistoryIsAClearError(t *testing.T) {
	if _, err := New(t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "no archdoc history") || !strings.Contains(err.Error(), "run 'archdoc ") {
		t.Errorf("got %v", err)
	}
}

// The model is sent gzipped to a client that asks, and plain to one that does not.
func TestTextIsSentCompressed(t *testing.T) {
	ts, _ := server(t)
	for _, enc := range []string{"gzip", ""} {
		req, _ := http.NewRequest("GET", ts.URL+"/api/summary", nil)
		req.Header.Set("Accept-Encoding", enc) // set by hand, so the client does not decompress
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if got := res.Header.Get("Content-Encoding"); got != enc {
			t.Errorf("asked for %q, sent Content-Encoding %q", enc, got)
		}
		if enc == "gzip" {
			zr, err := gzip.NewReader(bytes.NewReader(body))
			if err != nil {
				t.Fatalf("not gzip: %v", err)
			}
			body, _ = io.ReadAll(zr)
		}
		if !json.Valid(body) {
			t.Errorf("with Accept-Encoding %q the summary is not JSON: %.80s", enc, body)
		}
	}
}

// The page runs under the Content-Security-Policy whether or not this build carries the web app:
// only its own scripts, and it cannot be framed. Outside the dev build, which proxies to Vite.
func TestThePageRunsUnderThePolicy(t *testing.T) {
	if web.DevServer() != "" {
		t.Skip("the dev build proxies the page to Vite")
	}
	rec := httptest.NewRecorder()
	frontend().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"script-src 'self'", "object-src 'none'", "base-uri 'none'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("the page's policy %q lacks %q", csp, want)
		}
	}
	if strings.Contains(csp, "script-src 'self' 'unsafe-inline'") || strings.Contains(csp, "unsafe-eval") {
		t.Errorf("the policy allows inline or evaluated script: %q", csp)
	}
}

// The explanation is served for the version whose architecture it explains, and for no other: a
// version that changed since reads without AI rather than with another architecture's explanation.
func TestTheExplanationIsServedOnlyForItsArchitecture(t *testing.T) {
	ts, root := server(t)
	if code, _ := get(t, ts, "/api/interpretation"); code != http.StatusNotFound {
		t.Errorf("no explanation: %d, want 404", code)
	}
	h, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	latest, _ := h.Latest()
	h.Close()
	write := func(fingerprint string) {
		b, _ := json.Marshal(map[string]any{"thesis": map[string]any{"text": "A shop."}, "fingerprint": fingerprint})
		if err := os.WriteFile(filepath.Join(root, ".archdoc", interpretationFile), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(latest.Fingerprint)
	if code, b := get(t, ts, "/api/interpretation"); code != http.StatusOK || !strings.Contains(string(b), "A shop.") {
		t.Errorf("the latest version's explanation: %d %s", code, b)
	}
	if code, _ := get(t, ts, "/api/interpretation?version=1"); code != http.StatusNotFound {
		t.Errorf("an older version, of another architecture: %d, want 404", code)
	}
	write("another architecture")
	if code, _ := get(t, ts, "/api/interpretation"); code != http.StatusNotFound {
		t.Errorf("an explanation of another architecture: %d, want 404", code)
	}
}

// The overview is served laid out for the app to draw — its boxes placed, its arrows routed, and the
// logos it carries — and as the figure generate commits; the summary says there is one.
func TestTheOverviewIsServedToDrawAndToKeep(t *testing.T) {
	ts, _ := server(t)
	code, b := get(t, ts, "/api/overview")
	if code != 200 {
		t.Fatalf("overview: %d %s", code, b)
	}
	var got struct {
		Title   string
		Drawing struct {
			Boxes  []struct{ ID string }
			Arrows []struct{ Points []any }
		}
		Marks map[string]struct{ Path string }
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.Title, "Overview of ") || len(got.Drawing.Boxes) == 0 {
		t.Errorf("overview: %s", b)
	}
	for _, a := range got.Drawing.Arrows {
		if len(a.Points) < 2 {
			t.Errorf("an arrow with no route: %s", b)
		}
	}
	if code, b := get(t, ts, "/api/overview?format=svg"); code != 200 || !strings.HasPrefix(string(b), "<svg") || !strings.Contains(string(b), "Overview of ") {
		t.Errorf("overview as svg: %d %.80s", code, b)
	}
	if _, b := get(t, ts, "/api/summary"); !strings.Contains(string(b), `"overview": true`) {
		t.Errorf("the summary does not say there is an overview: %s", b)
	}
	if code, _ := get(t, ts, "/api/overview?version=999"); code == 200 {
		t.Error("a version that does not exist has an overview")
	}
}

// The tab's icons (docs/brand.md) are linked from the page relative to it, and found wherever the page
// is: at the root, at a repository's page and deeper, where the app asks for them under that path.
// The SVG keeps its own light and dark, so it follows the browser's theme. Only in a build that
// carries the web app.
func TestTheTabIconsAreFoundFromEveryPage(t *testing.T) {
	if web.DevServer() != "" {
		t.Skip("the dev build proxies the page to Vite")
	}
	if _, built := web.Assets(); !built {
		t.Skip("this build carries no web app")
	}
	fetch := func(p string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		frontend().ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		return rec
	}
	page := fetch("/").Body.String()
	links := map[string]string{}
	for _, rel := range []string{`rel="icon" type="image/svg+xml"`, `rel="icon" type="image/png" sizes="32x32"`, `rel="apple-touch-icon" sizes="180x180"`} {
		_, after, ok := strings.Cut(page, "<link "+rel+` href="`)
		if !ok {
			t.Fatalf("the page has no <link %s>", rel)
		}
		href, _, _ := strings.Cut(after, `"`)
		if !strings.HasPrefix(href, "./assets/") {
			t.Errorf("<link %s> names %q, not a file beside the page", rel, href)
		}
		links[rel] = strings.TrimPrefix(href, "./")
	}
	for rel, file := range links {
		for _, dir := range []string{"/", "/repos/", "/repos/shop/", "/repos/shop/architecture/containers/", "/systems/acme/"} {
			rec := fetch(dir + file)
			ct := rec.Header().Get("Content-Type")
			if rec.Code != http.StatusOK || !strings.HasPrefix(ct, "image/") {
				t.Errorf("%s from %s: %d %s, want the image", rel, dir, rec.Code, ct)
			}
		}
	}
	if svg := fetch("/" + links[`rel="icon" type="image/svg+xml"`]).Body.String(); !strings.Contains(svg, "prefers-color-scheme:dark") {
		t.Errorf("the tab's SVG lost its dark colouring: %.120s", svg)
	}
}
