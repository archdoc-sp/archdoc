package code

import (
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The words a page or a component shows a person — evidence of what it is for, in the words its users
// read (the engine's decisions, "The evidence an explanation reads"): a title, a heading, a button's or a
// label's text, an attribute a person reads; and the keys it asks a translation for, $t('upload'), kept
// as "t:upload" and given their words from the locale file where the model is derived.

var (
	shownTag  = regexp.MustCompile(`(?s)<(title|h1|h2|h3|h4|button|label|legend|summary|th|option|a)\b[^>]*>\s*([^<>{}]{2,80}?)\s*</`)
	shownAttr = regexp.MustCompile(`\b(title|aria-label|placeholder|alt|label|heading)=["']([^"'{}<>]{3,80})["']`)
	shownKey  = regexp.MustCompile(`(?:\$t|\$_|\bt|i18n\.t|\$i18n\.t)\(\s*['"]([A-Za-z][A-Za-z0-9_.\-]{1,80})['"]`)
)

// maxShown is how many of a file's words are kept.
const maxShown = 40

// shows reports a file whose markup a person sees.
func shows(file string) bool {
	switch path.Ext(file) {
	case ".svelte", ".tsx", ".jsx", ".vue", ".html":
		return true
	}
	return false
}

// shownWords reads the words a file shows, each once, in file order.
func shownWords(src []byte, file string) []core.Literal {
	type found struct {
		at   int
		text string
	}
	var all []found
	text := string(src)
	for _, m := range shownTag.FindAllStringSubmatchIndex(text, -1) {
		all = append(all, found{m[4], text[m[4]:m[5]]})
	}
	for _, m := range shownAttr.FindAllStringSubmatchIndex(text, -1) {
		all = append(all, found{m[4], text[m[4]:m[5]]})
	}
	for _, m := range shownKey.FindAllStringSubmatchIndex(text, -1) {
		all = append(all, found{m[2], "t:" + text[m[2]:m[3]]})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].at < all[j].at })
	seen := map[string]bool{}
	var out []core.Literal
	for _, f := range all {
		w := strings.Join(strings.Fields(f.text), " ")
		if w == "" || seen[w] || !strings.HasPrefix(w, "t:") && !wordy(w) {
			continue
		}
		seen[w] = true
		out = append(out, core.Literal{Value: w, Prov: core.Provenance{File: file, Line: 1 + strings.Count(text[:f.at], "\n")}})
		if len(out) == maxShown {
			break
		}
	}
	return out
}

// wordy reports words a person reads, not code or a class name: letters, mostly, and not one token
// with no space that looks like an identifier.
func wordy(s string) bool {
	letters := 0
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r > 127 {
			letters++
		}
	}
	if letters*2 < len(s) || strings.ContainsAny(s, "=;()$&|") {
		return false
	}
	if !strings.Contains(s, " ") && (strings.ContainsAny(s, "_.-/") || strings.ToLower(s) != s && strings.ToUpper(s[:1]) != s[:1]) {
		return false
	}
	return true
}
