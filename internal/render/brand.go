package render

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// What a file someone downloads says of where it came from: archdoc's mark and name, what it promises,
// and the commit it was read from. Only downloads carry it — the files archdoc writes into a repository
// are the team's documentation, and stay as they are.

// Stamp is where a download was read from: its commit, and when.
type Stamp struct {
	Commit string
	At     time.Time
}

// line is the stamp in words: "commit abc1234 · 28 Nov 2026", or as much of it as is known.
func (s Stamp) line() string {
	var parts []string
	if s.Commit != "" {
		c := s.Commit
		if len(c) > 7 {
			c = c[:7]
		}
		parts = append(parts, "commit "+c)
	}
	if !s.At.IsZero() {
		parts = append(parts, s.At.UTC().Format("2 Jan 2006"))
	}
	return strings.Join(parts, " · ")
}

// brandBand is the height of the strip a downloaded picture gains at its foot.
const brandBand = 36

// The mark: archdoc's favicon — two boxes and the arrow between them, on ink.
const brandMark = `<rect width="16" height="16" rx="3" fill="#15201e"/>` +
	`<path d="M4 4h3.5v3.5H4z M8.5 8.5H12V12H8.5z M5.75 7.5v3h2.75" fill="none" stroke="#fbfcfc" stroke-width="1.2"/>`

var (
	svgOpen = regexp.MustCompile(`^<svg[^>]*>`)
	viewBox = regexp.MustCompile(`viewBox="0 0 ([0-9.]+) ([0-9.]+)"`)
	height  = regexp.MustCompile(` height="([0-9.]+)"`)
)

// Branded is a picture as it is downloaded: the same drawing, with a strip at its foot — a rule, the
// mark, "archdoc", what it promises, and the commit and day it was read from. A picture whose size
// it cannot read is returned as it is.
func Branded(svg string, s Stamp) string {
	open := svgOpen.FindString(svg)
	vb := viewBox.FindStringSubmatch(open)
	end := strings.LastIndex(svg, "</svg>")
	if open == "" || vb == nil || end < 0 {
		return svg
	}
	w, err1 := strconv.ParseFloat(vb[1], 64)
	h, err2 := strconv.ParseFloat(vb[2], 64)
	if err1 != nil || err2 != nil {
		return svg
	}
	tall := h + brandBand
	grown := viewBox.ReplaceAllString(open, `viewBox="0 0 `+num(w)+" "+num(tall)+`"`)
	grown = height.ReplaceAllString(grown, ` height="`+num(tall)+`"`)

	y := func(d float64) string { return num(h + d) }
	var b strings.Builder
	b.WriteString(`<g class="archdoc-brand">` + "\n")
	b.WriteString(`<rect x="0" y="` + num(h) + `" width="` + num(w) + `" height="` + num(brandBand) + `" fill="#ffffff"/>` + "\n")
	b.WriteString(`<line x1="16" y1="` + y(0.5) + `" x2="` + num(w-16) + `" y2="` + y(0.5) + `" stroke="#d8dedc" stroke-width="1"/>` + "\n")
	b.WriteString(`<g transform="translate(16 ` + y(11) + `)">` + brandMark + `</g>` + "\n")
	b.WriteString(`<text x="40" y="` + y(23.5) + `" fill="#15201e">` +
		`<tspan font-family="Spectral, Georgia, serif" font-size="14" font-weight="600">archdoc</tspan>` +
		`<tspan dx="10" font-family="Public Sans, Helvetica, Arial, sans-serif" font-size="11" fill="#46514f">Every box and arrow read from the code</tspan>` +
		`</text>` + "\n")
	if l := s.line(); l != "" {
		b.WriteString(`<text x="` + num(w-16) + `" y="` + y(23.5) + `" text-anchor="end" font-family="JetBrains Mono, Menlo, Consolas, monospace" font-size="10.5" fill="#46514f">` + esc(l) + `</text>` + "\n")
	}
	b.WriteString("</g>\n")
	return grown + svg[len(open):end] + b.String() + svg[end:]
}

// BrandedText is a diagram as text, as it is downloaded: the same text, with a comment at its head
// that says archdoc made it, and from which commit — in the comment each tool reads past.
func BrandedText(format, text string, s Stamp) string {
	say := "Made with archdoc: every element and relationship read from the code"
	if l := s.line(); l != "" {
		say += " · " + l
	}
	switch format {
	case "mermaid":
		return "%% " + say + "\n" + text
	case "structurizr":
		return "// " + say + "\n" + text
	case "plantuml":
		// PlantUML reads from @startuml: the comment goes just inside it.
		if first, rest, ok := strings.Cut(text, "\n"); ok && strings.HasPrefix(first, "@startuml") {
			return first + "\n' " + say + "\n" + rest
		}
		return "' " + say + "\n" + text
	}
	return text
}
