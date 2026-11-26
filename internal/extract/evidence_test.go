package extract

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// What a repository's people wrote, read as evidence: the README's paragraphs under their headings, a
// document's title and opening — never a person's architecture chapters or archdoc's own files — the
// tests' names with the describes around them, a Go test's doc comment, a Python test's name in words;
// and the English words of a locale file by key.
func TestEvidenceIsWhatPeopleWrote(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "# Shop\n\n[![build](https://x/badge.svg)](https://x)\n\n> [!NOTE]\n> Shop sells the things people make, from their own **studio**.\n\n## Install\n\nRun the container and open the [web app](https://x) on port 8080.\n\n```sh\ndocker compose up\n```\n")
	write("docs/guide/orders.md", "---\ntitle: Placing an order\n---\n\nimport X from 'y'\n\nAn order is placed from the cart, paid by card, and shipped the next day.\n\nMore text.\n")
	write("docs/architecture/05-building-block-view.md", "# Ours\n\nA person's own chapter, which archdoc never reads for this.\n")
	write("docs/architecture/index.generated.md", "# Generated\n\nWhat archdoc wrote itself, not evidence of anything.\n")
	write("api/src/orders.spec.ts", "describe('OrderService', () => {\n  describe('place', () => {\n    it('rejects an empty cart', () => {})\n    it(\"ships the next day\", async () => {})\n  })\n  it.each([1])('counts %s', () => {})\n})\n")
	write("worker/ship_test.go", "package ship\n\n// A paid order is shipped once, however often the job runs.\nfunc TestShipOnce(t *testing.T) {}\n\nfunc TestRetryLater(t *testing.T) {}\n")
	write("ml/tests/test_predict.py", "class TestPredict:\n    def test_returns_a_label(self):\n        pass\n\ndef test_empty_image():\n    pass\n")
	write("web/src/lib/i18n/en.json", `{"upload": "Upload", "cart": {"empty": "Your cart is empty"}}`)

	written, tests, words := Evidence(root)
	var got []string
	for _, x := range written {
		got = append(got, x.Text+" @"+x.Prov.String())
	}
	want := []string{
		"Shop: Shop sells the things people make, from their own studio. @README.md:6",
		"Install: Run the container and open the web app on port 8080. @README.md:10",
		"Placing an order — An order is placed from the cart, paid by card, and shipped the next day. @docs/guide/orders.md:7",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("written\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
	got = nil
	for _, x := range tests {
		got = append(got, x.Text+" @"+x.Prov.String())
	}
	want = []string{
		"OrderService › place › rejects an empty cart @api/src/orders.spec.ts:3",
		"OrderService › place › ships the next day @api/src/orders.spec.ts:4",
		"OrderService › counts %s @api/src/orders.spec.ts:6",
		"Predict › returns a label @ml/tests/test_predict.py:2",
		"Empty image @ml/tests/test_predict.py:5",
		"A paid order is shipped once, however often the job runs. @worker/ship_test.go:4",
		"Retry later @worker/ship_test.go:6",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("tests\n %s\nwant\n %s", strings.Join(got, "\n "), strings.Join(want, "\n "))
	}
	if w := words["cart.empty"]; w.Value != "Your cart is empty" || w.Prov.File != "web/src/lib/i18n/en.json" {
		t.Errorf("cart.empty is %+v", w)
	}
	if words["upload"].Value != "Upload" {
		t.Errorf("upload is %+v", words["upload"])
	}
}
