package code

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A method's forks, in TypeScript and JavaScript (the engine's decisions, "Forks and failures read from
// the code"): where its code runs only under a condition, and where it stops early. A fact about the
// code, read where it is written — never the model's.
//
// A branch is the body of an if (its condition), of an else (the condition negated), of a switch case
// (the value equal to its labels), of a catch. A stop is a throw — anywhere in the method, a callback's
// included, since it ends the work the method was doing — or a return under a branch, in the method's
// own code: a callback's return is the callback's. A throw of a bare name — throw error in a catch —
// passes on what was thrown, and is not a stop of its own.

// functionTypes are the nodes that begin a function of their own.
var functionTypes = map[string]bool{"function_declaration": true, "function_expression": true, "arrow_function": true,
	"method_definition": true, "generator_function_declaration": true, "generator_function": true, "function": true}

// forks reads the branches and the stops of the method or function at m.
func forks(m *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) (branches []core.Branch, stops []core.Stop) {
	// own is the function the method is: m itself, or the function a declarator holds.
	own := m
	if !functionTypes[m.Type(l)] {
		if v := declaredFunction(m, l, src); v != nil {
			own = v
		}
	}
	same := func(a, b *ts.Node) bool {
		return a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte() && a.Type(l) == b.Type(l)
	}
	end := func(n *ts.Node) core.Provenance {
		p := at(n)
		p.Line += int(n.EndPoint().Row - n.StartPoint().Row)
		if n.EndPoint().Row == n.StartPoint().Row {
			p.Column += int(n.EndPoint().Column - n.StartPoint().Column)
		} else {
			p.Column = int(n.EndPoint().Column) + 1
		}
		return p
	}
	span := func(n *ts.Node, when string) {
		if n != nil && when != "" {
			branches = append(branches, core.Branch{When: when, From: at(n), To: end(n)})
		}
	}
	// branched reports a node under a branch of its own function, below the function's body.
	branched := func(n *ts.Node) bool {
		for p := n.Parent(); p != nil && !same(p, m); p = p.Parent() {
			switch p.Type(l) {
			case "if_statement", "else_clause", "switch_case", "switch_default", "catch_clause",
				"for_statement", "for_in_statement", "while_statement", "do_statement":
				return true
			}
			if functionTypes[p.Type(l)] {
				return false
			}
		}
		return false
	}
	// ownCode reports a node in the method's own code, not in a function written inside it.
	ownCode := func(n *ts.Node) bool {
		for p := n.Parent(); p != nil; p = p.Parent() {
			if functionTypes[p.Type(l)] {
				return same(p, own)
			}
			if same(p, m) {
				return true
			}
		}
		return true
	}
	walk(m, func(n *ts.Node) {
		switch n.Type(l) {
		case "if_statement":
			cond := condition(n.ChildByFieldName("condition", l), src)
			span(n.ChildByFieldName("consequence", l), cond)
			if alt := n.ChildByFieldName("alternative", l); alt != nil {
				span(alt, negate(cond))
			}
		case "switch_statement":
			value := condition(n.ChildByFieldName("value", l), src)
			body := n.ChildByFieldName("body", l)
			if body == nil {
				return
			}
			var labels []string // the labels of the empty cases that fall into the next
			var every []string
			for i := 0; i < body.NamedChildCount(); i++ {
				c := body.NamedChild(i)
				switch c.Type(l) {
				case "switch_case":
					v := c.ChildByFieldName("value", l)
					if v == nil {
						continue
					}
					label := oneLine(v.Text(src))
					labels = append(labels, label)
					every = append(every, label)
					if c.NamedChildCount() < 2 {
						continue // empty: falls into the next
					}
					var eq []string
					for _, lb := range labels {
						eq = append(eq, value+" === "+lb)
					}
					labels = nil
					from := at(c.NamedChild(1))
					branches = append(branches, core.Branch{When: strings.Join(eq, " || "), From: from, To: end(c)})
				case "switch_default":
					if c.NamedChildCount() > 0 {
						when := "switch (" + value + "): default"
						branches = append(branches, core.Branch{When: shorten(when), From: at(c.NamedChild(0)), To: end(c)})
					}
				}
			}
		case "variable_declarator":
			// A function given a name in the method runs when the name is called, not where it is written.
			if same(n, m) {
				return
			}
			if v := n.ChildByFieldName("value", l); v != nil && (v.Type(l) == "arrow_function" || v.Type(l) == "function_expression") {
				if name := n.ChildByFieldName("name", l); name != nil && name.Type(l) == "identifier" {
					span(v, "in "+name.Text(src)+"(…)")
				}
			}
		case "catch_clause":
			when := "catch"
			if p := n.ChildByFieldName("parameter", l); p != nil {
				when += " (" + oneLine(p.Text(src)) + ")"
			}
			span(n.ChildByFieldName("body", l), when)
		case "throw_statement":
			if n.NamedChildCount() == 0 {
				return
			}
			x := n.NamedChild(0)
			if x.Type(l) == "identifier" {
				return // throw error: what was thrown, passed on
			}
			what := strings.TrimPrefix(oneLine(x.Text(src)), "new ")
			stops = append(stops, core.Stop{Fails: true, What: shorten(what), Prov: at(n)})
		case "return_statement":
			if !ownCode(n) || !branched(n) {
				return
			}
			what := "return"
			if n.NamedChildCount() > 0 {
				what += " " + oneLine(n.NamedChild(0).Text(src))
			}
			stops = append(stops, core.Stop{What: shorten(what), Prov: at(n)})
		}
	})
	return branches, stops
}

// condition is a condition as written, on one line, its outer parentheses taken off.
func condition(n *ts.Node, src []byte) string {
	if n == nil {
		return ""
	}
	s := oneLine(n.Text(src))
	for strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") && balanced(s[1:len(s)-1]) {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	return shorten(s)
}

// negate is a condition's opposite, as code would write it: !ready, !(a > 1); !ready's is ready.
func negate(cond string) string {
	if cond == "" {
		return ""
	}
	if strings.HasPrefix(cond, "!") && simple(cond[1:]) {
		return cond[1:]
	}
	if c, ok := flipped(cond); ok {
		return c
	}
	if simple(cond) {
		return "!" + cond
	}
	return "!(" + cond + ")"
}

// flipped is a single comparison turned around: err != nil is err == nil, len(b) > n is len(b) <= n.
func flipped(cond string) (string, bool) {
	ops := []struct{ op, not string }{{" !== ", " === "}, {" === ", " !== "}, {" != ", " == "}, {" == ", " != "},
		{" >= ", " < "}, {" <= ", " > "}, {" > ", " <= "}, {" < ", " >= "}}
	if strings.Contains(cond, "&&") || strings.Contains(cond, "||") || strings.Contains(cond, "?") {
		return "", false
	}
	found, at, with := 0, -1, ""
	depth := 0
	for i := 0; i < len(cond); i++ {
		switch cond[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ' ':
			if depth != 0 {
				continue
			}
			for _, o := range ops {
				if strings.HasPrefix(cond[i:], o.op) {
					found++
					at, with = i, o.not
					i += len(o.op) - 2
					break
				}
			}
		}
	}
	if found != 1 {
		return "", false
	}
	for _, o := range ops {
		if strings.HasPrefix(cond[at:], o.op) {
			return cond[:at] + with + cond[at+len(o.op):], true
		}
	}
	return "", false
}

// simple reports an expression that needs no parentheses to be negated: a name, a member, a call.
func simple(s string) bool {
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ' ', '!', '&', '|', '=', '<', '>', '?', '+', '-', '*', '/', '%':
			if depth == 0 {
				return false
			}
		}
	}
	return s != ""
}

// balanced reports parentheses that close in order: (a) && (b) is not one parenthesised whole.
func balanced(s string) bool {
	depth := 0
	for _, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// oneLine is code as written, its whitespace closed up to single spaces.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
