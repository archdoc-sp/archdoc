package code

import (
	"go/ast"
	"go/printer"
	"go/token"
	"strconv"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A Go function's forks, as TypeScript's are read (forks.go): the bodies of its ifs, elses, switch
// cases and select cases are branches; a return under a branch or a loop, and a panic, are stops.
//
// An error handed on is not a stop of its own: if err != nil { return err } — or return it wrapped,
// or hand it to a call that logs or answers with it — says only that what was called can fail, which
// every call can. The stop is where an error is made, or answered without it: return ErrNotFound,
// http.Error(w, "no such order", http.StatusNotFound), reject(declined()).
//
// A stop fails when it ends in an error the code shows: a panic, an error the function returns that
// is not nil, an HTTP status of 400 or more it is given. Otherwise it only returns early.

// goForks reads the branches and stops of one function body; a function written inside it is its own.
func goForks(fset *token.FileSet, body *ast.BlockStmt, ft *ast.FuncType, at func(token.Pos) core.Provenance) (branches []core.Branch, stops []core.Stop) {
	text := func(e ast.Expr) string { return oneLine(exprText(fset, e)) }
	span := func(from, to token.Pos, when string) {
		if when != "" && from.IsValid() && to.IsValid() {
			branches = append(branches, core.Branch{When: shorten(when), From: at(from), To: at(to)})
		}
	}
	returnsError := false
	if ft != nil && ft.Results != nil && len(ft.Results.List) > 0 {
		if id, ok := ft.Results.List[len(ft.Results.List)-1].Type.(*ast.Ident); ok && id.Name == "error" {
			returnsError = true
		}
	}
	conds := map[*ast.BlockStmt]string{} // an if's body → its condition
	var stack []ast.Node
	ast.Inspect(body, func(c ast.Node) bool {
		if c == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if _, ok := c.(*ast.FuncLit); ok {
			return false // its own function
		}
		switch x := c.(type) {
		case *ast.IfStmt:
			cond := text(x.Cond)
			span(x.Body.Lbrace, x.Body.Rbrace, cond)
			conds[x.Body] = cond
			switch e := x.Else.(type) {
			case *ast.BlockStmt:
				span(e.Lbrace, e.Rbrace, negate(cond))
			case *ast.IfStmt:
				span(e.Pos(), e.End(), negate(cond))
			}
		case *ast.SwitchStmt:
			tag := ""
			if x.Tag != nil {
				tag = text(x.Tag)
			}
			cases(x.Body, tag, false, text, span)
		case *ast.TypeSwitchStmt:
			tag := ""
			var assert ast.Expr
			switch a := x.Assign.(type) {
			case *ast.AssignStmt:
				if len(a.Rhs) == 1 {
					assert = a.Rhs[0]
				}
			case *ast.ExprStmt:
				assert = a.X
			}
			if ta, ok := assert.(*ast.TypeAssertExpr); ok {
				tag = text(ta.X)
			}
			cases(x.Body, tag, true, text, span)
		case *ast.SelectStmt:
			for _, st := range x.Body.List {
				if cc, ok := st.(*ast.CommClause); ok {
					when := "select: default"
					if cc.Comm != nil {
						when = "select: " + oneLine(nodeText(fset, cc.Comm))
					}
					span(cc.Colon+1, cc.End(), when)
				}
			}
		case *ast.AssignStmt:
			// A function given a name runs when the name is called, not where it is written.
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 {
				if fl, ok := x.Rhs[0].(*ast.FuncLit); ok {
					if id, ok := x.Lhs[0].(*ast.Ident); ok {
						span(fl.Body.Lbrace, fl.Body.Rbrace, "in "+id.Name+"(…)")
					}
				}
			}
		case *ast.ReturnStmt:
			// Early when under a branch or a loop; the body's own last word is the function's end.
			var list []ast.Stmt
			cond, early := "", false
			for i := len(stack) - 1; i >= 0; i-- {
				switch a := stack[i].(type) {
				case *ast.BlockStmt:
					if list == nil {
						list, cond = a.List, conds[a]
					}
				case *ast.CaseClause:
					if list == nil {
						list = a.Body
					}
					early = true
				case *ast.CommClause:
					if list == nil {
						list = a.Body
					}
					early = true
				case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
					early = true
				}
			}
			if early {
				if st, ok := goStop(fset, list, x, cond, returnsError, at); ok {
					stops = append(stops, st)
				}
			}
		case *ast.CallExpr:
			if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "panic" {
				stops = append(stops, core.Stop{Fails: true, What: shorten(text(x)), Prov: at(x.Pos())})
			}
		}
		stack = append(stack, c)
		return true
	})
	return branches, stops
}

// cases reads a switch's cases as branches: the tag equal to a case's values, or a type switch's value of
// its types, or — a switch with no tag — the case's own conditions.
func cases(body *ast.BlockStmt, tag string, typed bool, text func(ast.Expr) string, span func(from, to token.Pos, when string)) {
	for _, s := range body.List {
		cc, ok := s.(*ast.CaseClause)
		if !ok {
			continue
		}
		when := "default"
		if tag != "" {
			when = "switch " + tag + ": default"
		}
		if cc.List != nil {
			var alts []string
			for _, e := range cc.List {
				switch {
				case typed:
					alts = append(alts, tag+" is "+text(e))
				case tag != "":
					alts = append(alts, tag+" == "+text(e))
				default:
					alts = append(alts, text(e))
				}
			}
			when = strings.Join(alts, " || ")
		}
		span(cc.Colon+1, cc.End(), when)
	}
}

// goStop reads the return r in the statements list, under the if whose condition is cond: what it does, and
// whether it fails. ok is false for an error handed on.
func goStop(fset *token.FileSet, list []ast.Stmt, r *ast.ReturnStmt, cond string, returnsError bool, at func(token.Pos) core.Provenance) (core.Stop, bool) {
	text := func(e ast.Node) string { return oneLine(nodeText(fset, e)) }
	errName := errChecked(cond)
	var before []*ast.CallExpr // the calls the block makes before it returns
	for _, st := range list {
		if st == r {
			break
		}
		if es, ok := st.(*ast.ExprStmt); ok {
			if c, ok := es.X.(*ast.CallExpr); ok {
				before = append(before, c)
			}
		}
	}
	// Handed on: under err != nil, it returns the error — whatever it closes first — or, returning
	// nothing, gives every call it makes the error.
	if errName != "" {
		on := true
		if n := len(r.Results); n > 0 {
			on = mentions(r.Results[n-1], errName)
		} else {
			for _, c := range before {
				on = on && mentions(c, errName)
			}
		}
		if on {
			return core.Stop{}, false
		}
	}
	s := core.Stop{Prov: at(r.Pos())}
	var failing *ast.CallExpr
	for _, c := range before {
		if failingCall(c) {
			s.Fails, failing = true, c
		}
	}
	if n := len(r.Results); returnsError && n > 0 && !zero(r.Results[n-1]) && !errVar(r.Results[n-1]) {
		s.Fails = true // an error it makes or names; a variable err holds what a call gave, maybe nil
	}
	switch {
	case failing != nil:
		s.What = text(failing) // the answer that shows the error
	case len(before) > 0:
		s.What = text(before[len(before)-1]) // what it answers or does, just before it returns
	case len(r.Results) > 0:
		var shown []string
		for _, e := range r.Results {
			if id, ok := e.(*ast.Ident); !ok || id.Name != "nil" {
				shown = append(shown, text(e))
			}
		}
		s.What = strings.TrimSpace("return " + strings.Join(shown, ", "))
	default:
		s.What = "return"
	}
	s.What = shorten(s.What)
	return s, true
}

// errVar reports a variable that holds an error a call gave: err, readErr.
func errVar(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && strings.HasSuffix(strings.ToLower(id.Name), "err")
}

// errChecked is the error a condition tests, when it tests only that: err != nil, err != nil &&
// !errors.Is(err, pgx.ErrNoRows).
func errChecked(cond string) string {
	name := ""
	for _, part := range strings.Split(cond, " && ") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "!errors.Is(") || strings.HasPrefix(part, "!errors.As(") {
			continue
		}
		x, ok := strings.CutSuffix(part, " != nil")
		if !ok || !strings.HasSuffix(strings.ToLower(x), "err") || strings.ContainsAny(x, " ()") {
			return ""
		}
		name = x
	}
	return name
}

// mentions reports an expression that uses a name.
func mentions(n ast.Node, name string) bool {
	found := false
	ast.Inspect(n, func(c ast.Node) bool {
		if id, ok := c.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// zero reports a value that carries nothing: nil, 0, "", false, an empty composite.
func zero(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name == "nil" || x.Name == "false"
	case *ast.BasicLit:
		return x.Value == "0" || x.Value == `""` || x.Value == "``"
	case *ast.CompositeLit:
		return len(x.Elts) == 0
	case *ast.UnaryExpr:
		if cl, ok := x.X.(*ast.CompositeLit); ok {
			return len(cl.Elts) == 0
		}
	}
	return false
}

// failingCall reports a call that answers with an error the code shows: http.Error, a status of 400
// or more — given, or in a value made in place for it — an error made in place, log.Fatal, os.Exit with
// a code.
func failingCall(c *ast.CallExpr) bool {
	if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			switch id.Name + "." + sel.Sel.Name {
			case "http.Error", "log.Fatal", "log.Fatalf", "log.Fatalln":
				return true
			case "os.Exit":
				return len(c.Args) == 1 && !zero(c.Args[0])
			}
		}
	}
	for _, a := range c.Args {
		if errorStatus(a) || madeError(a) {
			return true
		}
		// A value made in place that carries the status: &Rejection{"card", http.StatusPaymentRequired, …}.
		if u, ok := a.(*ast.UnaryExpr); ok {
			a = u.X
		}
		if cl, ok := a.(*ast.CompositeLit); ok {
			for _, e := range cl.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					e = kv.Value
				}
				if errorStatus(e) {
					return true
				}
			}
		}
	}
	return false
}

// madeError reports an error made in place: errors.New("…"), fmt.Errorf("…").
func madeError(e ast.Expr) bool {
	c, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && (id.Name == "errors" && sel.Sel.Name == "New" || id.Name == "fmt" && sel.Sel.Name == "Errorf")
}

// errorStatus reports an HTTP status of 400 or more, as a number or by net/http's name.
func errorStatus(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		if n, err := strconv.Atoi(x.Value); err == nil {
			return n >= 400 && n <= 599
		}
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok && id.Name == "http" && strings.HasPrefix(x.Sel.Name, "Status") {
			return !okStatus[x.Sel.Name]
		}
	}
	return false
}

// okStatus are net/http's statuses below 400.
var okStatus = map[string]bool{"StatusContinue": true, "StatusSwitchingProtocols": true, "StatusProcessing": true,
	"StatusEarlyHints": true, "StatusOK": true, "StatusCreated": true, "StatusAccepted": true,
	"StatusNonAuthoritativeInfo": true, "StatusNoContent": true, "StatusResetContent": true, "StatusPartialContent": true,
	"StatusMultiStatus": true, "StatusAlreadyReported": true, "StatusIMUsed": true, "StatusMultipleChoices": true,
	"StatusMovedPermanently": true, "StatusFound": true, "StatusSeeOther": true, "StatusNotModified": true,
	"StatusUseProxy": true, "StatusTemporaryRedirect": true, "StatusPermanentRedirect": true}

// nodeText is any node as written.
func nodeText(fset *token.FileSet, n ast.Node) string {
	var b strings.Builder
	if err := printer.Fprint(&b, fset, n); err != nil {
		return ""
	}
	return b.String()
}
