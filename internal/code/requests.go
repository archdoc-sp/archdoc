package code

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A web app's own requests (the engine's decisions, "Forks and failures read from the code"): a call
// that sends a request to a path of its own server, written out — fetch('/api/albums'), or a request
// helper given { url: getBaseUrl() + '/assets', method: 'PUT' } — read with its path and method, so the
// route it reaches is started by a person in the app, not only by "a request".
//
// The path is the literal parts of the address in order, a value computed between them a parameter
// ({}), the base the address begins with and a query after it left out. A call with an options object
// counts when the object names a url; a call with the address first only when it is a request library's
// (fetch, axios). The method is the options' own, or — model, internal/model/api.go — the one the helper
// sends when it is not told: xhr.open(options.method || 'POST', url).

var httpMethods = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}

// requestOf reads the request a call makes, when it makes one to a path.
func requestOf(n, fn, args *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) (core.Request, bool) {
	callee := fn.Text(src)
	var url, opts *ts.Node
	for i := 0; i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.Type(l) == "object" {
			if v := pairValue(a, "url", l, src); v != nil && i == 0 {
				url, opts = v, a
				break
			}
			if i > 0 && url != nil {
				opts = a
			}
			continue
		}
		if i == 0 && httpCallee.MatchString(callee) {
			url = a
		}
	}
	if url == nil {
		return core.Request{}, false
	}
	p, ok := pathOf(url, l, src)
	if !ok {
		return core.Request{}, false
	}
	r := core.Request{Callee: callee, Path: p, Prov: at(n)}
	if opts != nil {
		if v := pairValue(opts, "method", l, src); v != nil {
			if m, ok := literal(v, l, src); ok && httpMethods[strings.ToUpper(m)] {
				r.Method = strings.ToUpper(m)
			}
		}
	}
	// axios.post(…): the method is the call's own.
	if i := strings.LastIndex(callee, "."); r.Method == "" && i >= 0 && httpMethods[strings.ToUpper(callee[i+1:])] {
		r.Method = strings.ToUpper(callee[i+1:])
	}
	// fetch('/events') sends GET when it is told no method, as do got, ky and axios called bare — but
	// only where nothing else could tell it one: no options at all, or options written out in full.
	if r.Method == "" && bareGets[callee] && untold(args, l, src) {
		r.Method = "GET"
	}
	return r, true
}

// bareGets are the request functions that send GET when they are not told a method.
var bareGets = map[string]bool{"fetch": true, "got": true, "ky": true, "axios": true}

// untold reports whether a request's arguments leave no room for a method: the address alone, or with
// an options object written out that names no method and spreads nothing in.
func untold(args *ts.Node, l *ts.Language, src []byte) bool {
	for i := 1; i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if a.Type(l) != "object" {
			return false // fetch(url, init): what init holds is not read
		}
		for j := 0; j < a.NamedChildCount(); j++ {
			p := a.NamedChild(j)
			if p.Type(l) == "spread_element" {
				return false
			}
			if p.Type(l) == "pair" && p.NamedChildCount() == 2 && unquote(p.NamedChild(0).Text(src)) == "method" {
				return false
			}
			if p.Type(l) == "shorthand_property_identifier" && p.Text(src) == "method" {
				return false
			}
		}
	}
	return true
}

// pairValue is the value an object literal gives a key.
func pairValue(obj *ts.Node, key string, l *ts.Language, src []byte) *ts.Node {
	for i := 0; i < obj.NamedChildCount(); i++ {
		p := obj.NamedChild(i)
		if p.Type(l) == "pair" && p.NamedChildCount() == 2 && unquote(p.NamedChild(0).Text(src)) == key {
			return p.NamedChild(1)
		}
	}
	return nil
}

// pathOf is the path an address names: '/albums', `${base}/assets/${id}`, base + '/assets' + query.
func pathOf(e *ts.Node, l *ts.Language, src []byte) (string, bool) {
	var parts []string // literal text, and "{}" for a value
	var flat func(n *ts.Node)
	flat = func(n *ts.Node) {
		switch n.Type(l) {
		case "parenthesized_expression":
			if n.NamedChildCount() == 1 {
				flat(n.NamedChild(0))
				return
			}
		case "binary_expression":
			if binaryOp(n, src) == "+" {
				flat(n.NamedChild(0))
				flat(n.NamedChild(1))
				return
			}
		case "string":
			if v, ok := literal(n, l, src); ok {
				parts = append(parts, v)
				return
			}
		case "template_string":
			for i := 0; i < n.NamedChildCount(); i++ {
				c := n.NamedChild(i)
				if c.Type(l) == "template_substitution" {
					parts = append(parts, "{}")
				} else {
					parts = append(parts, c.Text(src))
				}
			}
			return
		}
		parts = append(parts, "{}")
	}
	flat(e)
	path := strings.Join(parts, "")
	path = strings.TrimLeft(path, "{}") // the base it begins with
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i] // the query
	}
	if strings.HasSuffix(path, "{}") && !strings.HasSuffix(path, "/{}") {
		path = strings.TrimSuffix(path, "{}") // a query or suffix added after the path, not a parameter
	}
	if !strings.HasPrefix(path, "/") || len(strings.Trim(path, "/{}")) == 0 || strings.Contains(path, "://") {
		return "", false
	}
	return path, true
}

// sends is the HTTP method a request helper sends when not told: options.method || 'POST'.
func sends(m *ts.Node, l *ts.Language, src []byte) string {
	out := ""
	walk(m, func(n *ts.Node) {
		if out != "" || n.Type(l) != "binary_expression" || n.NamedChildCount() != 2 {
			return
		}
		if op := binaryOp(n, src); op != "||" && op != "??" {
			return
		}
		left := n.NamedChild(0).Text(src)
		if !strings.HasSuffix(left, ".method") && left != "method" {
			return
		}
		if v, ok := literal(n.NamedChild(1), l, src); ok && httpMethods[strings.ToUpper(v)] {
			out = strings.ToUpper(v)
		}
	})
	return out
}

// binaryOp is a binary expression's operator: the text between its two operands.
func binaryOp(n *ts.Node, src []byte) string {
	if n.NamedChildCount() != 2 {
		return ""
	}
	a, b := n.NamedChild(0), n.NamedChild(1)
	if b.StartByte() < a.EndByte() {
		return ""
	}
	return strings.TrimSpace(string(src[a.EndByte():b.StartByte()]))
}
