package model

import (
	"fmt"
	"path"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// evidence gathers what the repository's people wrote about it into the model, each excerpt with an ID
// an explanation can cite (the engine's decisions, "The evidence an explanation reads"):
//
//   - readme:N and doc:N — the README's paragraphs, each document's title and opening;
//   - test:N — the tests' names;
//   - ui:N — the words each page shows, its translation keys given their English words;
//   - code:N — the doc comments of each flow's handler and of the first method it calls.
//
// Read, never written; each bounded where it was read.

// shownPerPage is how many of a page's words are kept.
const shownPerPage = 12

func evidence(m *core.Model, f *core.FactSet) {
	var out []core.Excerpt
	count := map[string]int{}
	add := func(kind, of, text string, p core.Provenance) {
		count[kind]++
		out = append(out, core.Excerpt{ID: fmt.Sprintf("%s:%d", kind, count[kind]), Of: of, Text: text, Prov: p})
	}
	for _, x := range f.Written {
		kind := "doc"
		if !strings.Contains(x.Prov.File, "/") && strings.HasPrefix(strings.ToLower(x.Prov.File), "readme") {
			kind = "readme"
		}
		add(kind, "", x.Text, x.Prov)
	}
	for _, x := range f.Tests {
		add("test", "", x.Text, x.Prov)
	}

	files := map[string]core.SourceFile{}
	inDir := map[string][]string{}
	classes := map[string]core.Class{}
	funcs := map[string]core.Func{}
	for _, src := range f.Sources {
		for _, file := range src.Files {
			files[file.Path] = file
			inDir[path.Dir(file.Path)] = append(inDir[path.Dir(file.Path)], file.Path)
			for _, c := range file.Classes {
				if _, seen := classes[c.Name]; c.Name != "" && !seen {
					classes[c.Name] = c
				}
			}
			for _, fn := range file.Funcs {
				funcs[fn.Key] = fn
			}
		}
	}

	// The words each page shows: its own file and, beside a SvelteKit +page, the +page files with it.
	for _, e := range m.Entries {
		if e.Kind != "page" {
			continue
		}
		own := []string{e.Prov.File}
		if strings.HasPrefix(path.Base(e.Prov.File), "+page.") {
			for _, p := range inDir[path.Dir(e.Prov.File)] {
				if p != e.Prov.File && strings.HasPrefix(path.Base(p), "+page.") {
					own = append(own, p)
				}
			}
		}
		seen := map[string]bool{}
		n := 0
		for _, file := range own {
			for _, w := range files[file].Shown {
				text := w.Value
				if key, ok := strings.CutPrefix(text, "t:"); ok {
					words, found := f.Strings[key]
					if !found {
						continue // a key with no English words here: code, not what a person reads
					}
					text = words.Value
				}
				if seen[text] || n == shownPerPage {
					continue
				}
				seen[text] = true
				n++
				add("ui", e.ID, text, w.Prov)
			}
		}
	}

	// The doc comments of each flow's handler and of the first method it calls: the code describing what
	// the process is for, in its people's words.
	flowOf := map[string]core.Flow{}
	for _, fl := range m.Flows {
		flowOf[fl.Entry] = fl
	}
	method := func(cls, name, file string) (core.Method, bool) {
		if c, ok := classes[cls]; ok {
			for _, meth := range c.Methods {
				if meth.Name == name {
					return meth, true
				}
			}
		}
		for _, c := range files[file].Classes {
			if c.Name == "" {
				for _, meth := range c.Methods {
					if meth.Name == name {
						return meth, true
					}
				}
			}
		}
		return core.Method{}, false
	}
	for _, e := range m.Entries {
		if e.Kind == "page" {
			continue
		}
		said := map[string]bool{e.Summary: true}
		doc := func(who, text string, p core.Provenance) {
			if text == "" || said[text] {
				return
			}
			said[text] = true
			// A Go doc comment begins with its own name: "Sweep applies…" says who already.
			short := who[strings.LastIndex(who, ".")+1:]
			if !strings.HasPrefix(text, short+" ") {
				text = who + ": " + text
			}
			add("code", e.ID, text, p)
		}
		fl := flowOf[e.ID]
		if e.Func != "" { // Go: the handler's function, and the function its first step calls
			if fn, ok := funcs[e.Func]; ok {
				doc(callName(e.Func), fn.Doc, fn.Prov)
			}
			if len(fl.Steps) > 0 {
				s := fl.Steps[0]
				for _, key := range []string{s.To + "." + s.Call, s.To + "#" + s.Call} {
					if fn, ok := funcs[key]; ok {
						doc(callName(key), fn.Doc, fn.Prov)
						break
					}
				}
			}
			continue
		}
		cls, name := splitHandler(e.Handler)
		if meth, ok := method(cls, name, e.Prov.File); ok {
			doc(e.Handler, meth.Doc, meth.DocProv)
		}
		if len(fl.Steps) > 0 && fl.Steps[0].Depth == 0 {
			s := fl.Steps[0]
			if meth, ok := method(s.To, s.Call, ""); ok {
				doc(s.To+"."+s.Call, meth.Doc, meth.DocProv)
			}
		}
	}
	m.Evidence = out
}
