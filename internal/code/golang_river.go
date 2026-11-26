package code

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// River's periodic jobs: river.NewPeriodicJob(schedule, func() (river.JobArgs, *river.InsertOpts) {
// return jobs.Recheck{}, nil }, …) runs the job Recheck's arguments name on the schedule — a fact the
// program states, so the job's start is said: "every hour".
//
// The schedule and the job are read where they are written: in the call itself, or — the call made in
// a helper, every := func(d time.Duration, args river.JobArgs, …) — at each call of the helper,
// every(time.Hour, Recheck{}, …), through the parameters the helper hands on. Only within the file.

// goPeriodic is a job the file schedules: its arguments' type, and when.
type goPeriodic struct {
	args goName
	when string
	prov core.Provenance
}

// riverPeriodic reads the periodic jobs a file declares.
func riverPeriodic(f *ast.File, fset *token.FileSet, river string, at func(token.Pos) core.Provenance) []goPeriodic {
	text := func(e ast.Expr) string { return oneLine(exprText(fset, e)) }
	// helper is a function that makes a periodic job of what it is given: by its name, the index of
	// the parameter that is the job's arguments, and the schedule as written, with the parameter it
	// takes the interval from, if any.
	type helper struct {
		args  int
		sched ast.Expr
		param string
		index int
	}
	helpers := map[string]helper{}
	var out []goPeriodic
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "NewPeriodicJob" {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); !ok || id.Name != river {
			return true
		}
		made := returned(call.Args[1])
		if made == nil {
			return true
		}
		if t, ok := typeOfValue(made); ok {
			out = append(out, goPeriodic{args: t, when: scheduleWords(call.Args[0], nil, text), prov: at(call.Pos())})
			return true
		}
		// Made in a helper: the arguments are one of its parameters.
		id, ok := made.(*ast.Ident)
		if !ok {
			return true
		}
		name, params := enclosingHelper(stack)
		for i, p := range params {
			if p != id.Name {
				continue
			}
			h := helper{args: i, sched: call.Args[0], index: -1}
			ast.Inspect(call.Args[0], func(c ast.Node) bool {
				if pid, ok := c.(*ast.Ident); ok {
					for j, q := range params {
						if q == pid.Name {
							h.param, h.index = q, j
						}
					}
				}
				return true
			})
			if name != "" {
				helpers[name] = h
			}
		}
		return true
	})
	if len(helpers) == 0 {
		return out
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok {
			return true
		}
		h, ok := helpers[id.Name]
		if !ok || h.args >= len(call.Args) {
			return true
		}
		t, ok := typeOfValue(call.Args[h.args])
		if !ok {
			return true
		}
		var given ast.Expr
		if h.index >= 0 && h.index < len(call.Args) {
			given = call.Args[h.index]
		}
		sub := func(e ast.Expr) string {
			if pid, ok := e.(*ast.Ident); ok && pid.Name == h.param && given != nil {
				return text(given)
			}
			return ""
		}
		out = append(out, goPeriodic{args: t, when: scheduleWords(h.sched, sub, text), prov: at(call.Pos())})
		return true
	})
	return out
}

// returned is what a function literal returns first, when it is one with a single return.
func returned(e ast.Expr) ast.Expr {
	fl, ok := e.(*ast.FuncLit)
	if !ok {
		return nil
	}
	var first ast.Expr
	n := 0
	ast.Inspect(fl.Body, func(c ast.Node) bool {
		if _, ok := c.(*ast.FuncLit); ok {
			return false
		}
		if r, ok := c.(*ast.ReturnStmt); ok && len(r.Results) > 0 {
			n++
			first = r.Results[0]
		}
		return true
	})
	if n != 1 {
		return nil
	}
	return first
}

// enclosingHelper is the function a node is in, by the name it can be called by — a declared
// function, or a literal assigned to a name — and its parameters' names in order.
func enclosingHelper(stack []ast.Node) (string, []string) {
	names := func(ft *ast.FuncType) []string {
		var out []string
		if ft.Params != nil {
			for _, f := range ft.Params.List {
				if len(f.Names) == 0 {
					out = append(out, "")
				}
				for _, n := range f.Names {
					out = append(out, n.Name)
				}
			}
		}
		return out
	}
	for i := len(stack) - 1; i >= 0; i-- {
		switch x := stack[i].(type) {
		case *ast.FuncLit:
			if i > 0 {
				if as, ok := stack[i-1].(*ast.AssignStmt); ok && len(as.Lhs) == 1 && len(as.Rhs) == 1 && as.Rhs[0] == x {
					if id, ok := as.Lhs[0].(*ast.Ident); ok {
						return id.Name, names(x.Type)
					}
				}
			}
			if i > 0 {
				if vs, ok := stack[i-1].(*ast.ValueSpec); ok && len(vs.Names) == 1 && len(vs.Values) == 1 && vs.Values[0] == x {
					return vs.Names[0].Name, names(x.Type)
				}
			}
			// A literal that is not named, called in place — the constructor itself: look further out.
		case *ast.FuncDecl:
			if x.Recv != nil {
				return "", nil
			}
			return x.Name.Name, names(x.Type)
		}
	}
	return "", nil
}

// scheduleWords says a schedule in words where it is River's interval: river.PeriodicInterval(time.Hour)
// is "every hour", (24 * time.Hour) "every 24 hours". Any other schedule — a cron expression — as
// written. sub gives what a helper's parameter was given, at the call that gave it.
func scheduleWords(e ast.Expr, sub func(ast.Expr) string, text func(ast.Expr) string) string {
	written := func(x ast.Expr) string {
		if sub != nil {
			if s := sub(x); s != "" {
				return s
			}
		}
		return text(x)
	}
	if call, ok := e.(*ast.CallExpr); ok && len(call.Args) == 1 {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "PeriodicInterval" {
			return "every " + duration(written(call.Args[0]))
		}
		if lit, ok := stringLit(call.Args[0]); ok {
			return lit // a cron expression, parsed by a library: as written
		}
	}
	return shorten(written(e))
}

// duration says a Go duration as written in words: time.Hour is "hour", 24 * time.Hour "24 hours",
// 15*time.Minute "15 minutes". Anything else, as written.
func duration(s string) string {
	units := map[string]string{"time.Nanosecond": "nanosecond", "time.Microsecond": "microsecond", "time.Millisecond": "millisecond",
		"time.Second": "second", "time.Minute": "minute", "time.Hour": "hour"}
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "("), ")"))
	if u, ok := units[s]; ok {
		return u
	}
	n, unit, ok := strings.Cut(s, "*")
	if !ok {
		return s
	}
	n, unit = strings.TrimSpace(n), strings.TrimSpace(unit)
	if _, err := strconv.Atoi(n); err != nil {
		n, unit = unit, n // time.Hour * 24
	}
	u, known := units[unit]
	if _, err := strconv.Atoi(n); err != nil || !known {
		return s
	}
	if n == "1" {
		return u
	}
	return n + " " + u + "s"
}
