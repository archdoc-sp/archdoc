package code

import (
	"regexp"
	"strings"
	"unicode/utf8"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// facts is everything one file says, before its imports are resolved.
type facts struct {
	imports []rawImport
	classes []core.Class
	hosts   []core.HostRef
	env     []core.Literal // the environment variables it names (F-62)
	calls   []core.Call
	prefix  *core.Literal
	consts  []core.Constant
	routers []core.Router
	incs    []core.Include
	exports []core.Literal
	pages   []core.Literal
	cmds    []core.Command
	reqs    []core.Request
	main    *core.Provenance // where a Python file says it is run directly
	// registry is where a file's export lists what it imports, when that is all the file does.
	registry *core.Provenance
	// C#: the types a file names, the types it declares, and the namespaces it declares them in.
	refs       []rawImport
	declares   []string
	namespaces []string
}

func (f *facts) add(g facts) {
	f.imports = append(f.imports, g.imports...)
	f.classes = append(f.classes, g.classes...)
	f.hosts = append(f.hosts, g.hosts...)
	f.env = append(f.env, g.env...)
	f.calls = append(f.calls, g.calls...)
	f.consts = append(f.consts, g.consts...)
	f.routers = append(f.routers, g.routers...)
	f.incs = append(f.incs, g.incs...)
	f.exports = append(f.exports, g.exports...)
	f.pages = append(f.pages, g.pages...)
	f.cmds = append(f.cmds, g.cmds...)
	f.reqs = append(f.reqs, g.reqs...)
	if f.prefix == nil {
		f.prefix = g.prefix
	}
}

// A URL with a host: what a configured endpoint looks like in code.
var urlLiteral = regexp.MustCompile(`^(https?|wss?|redis|rediss|postgres|postgresql|mysql|mariadb|sqlserver|mongodb|amqp|amqps|nats|grpc)://(?:[^@/\s]*@)?([A-Za-z0-9_.-]+)(?::(\d+))?`)

// A key that names a host: host, hostname, redisHost, DB_HOSTNAME.
var hostKey = regexp.MustCompile(`(?i)(^|_|[a-z])host(name)?$`)

// Express's routing methods.
var expressVerbs = map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true, "all": true}

// A bare host name, as a host property's value holds one.
var hostName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// httpCallee names the functions that make an HTTP request, as they are called.
var httpCallee = regexp.MustCompile(`^(fetch|got|ky|axios|(axios|got|ky|http|https|this\.http|this\.httpService|httpService|request)\.(get|post|put|patch|delete|head|request))$`)

// scriptFacts reads a TypeScript or JavaScript file in one walk: imports, classes and their
// decorators, the hosts its literals name, and the HTTP calls it makes. offset places a script
// embedded in a Svelte component at its line in the file.
func scriptFacts(src []byte, file, lang string, offset int) (out facts, partial bool) {
	at := func(n *ts.Node) core.Provenance {
		p := n.StartPoint()
		return core.Provenance{File: file, Line: int(p.Row) + 1 + offset, Column: int(p.Column) + 1}
	}
	called := map[core.Provenance]bool{}
	// A call to a name that holds a URL — const API = 'https://…'; fetch(API) — is a call to that
	// URL: resolved within the file, by the name, once everything has been read.
	held := map[string]core.Provenance{} // a name → the literal it is given
	var byName []namedCall

	// A module's own functions gather under a class with no name, as a Python module's do.
	module := core.Class{Prov: core.Provenance{File: file, Line: 1 + offset}}
	defer func() {
		if len(module.Methods) > 0 {
			out.classes = append(out.classes, module)
		}
	}()
	partial = parse(lang, src, func(root *ts.Node, l *ts.Language) {
		text := func(n *ts.Node) string { return n.Text(src) }
		walk(root, func(n *ts.Node) {
			if name, ok := scriptEnv(n, l, src); ok {
				out.env = append(out.env, core.Literal{Value: name, Prov: at(n)})
			}
			switch n.Type(l) {
			case "import_statement", "export_statement":
				for i := 0; i < n.ChildCount(); i++ {
					c := n.Child(i)
					switch c.Type(l) {
					case "string":
						p := at(c)
						imp := rawImport{spec: unquote(text(c)), line: p.Line, column: p.Column}
						if n.Type(l) == "import_statement" {
							imp.names = importedNames(n, l, src)
						}
						out.imports = append(out.imports, imp)
					case "function_declaration", "generator_function_declaration":
						if c.NamedChildCount() > 0 {
							out.exports = append(out.exports, core.Literal{Value: text(c.NamedChild(0)), Prov: at(c)})
						}
					case "lexical_declaration", "variable_declaration":
						for j := 0; j < c.NamedChildCount(); j++ {
							if v := c.NamedChild(j); v.Type(l) == "variable_declarator" && v.NamedChildCount() > 0 {
								out.exports = append(out.exports, core.Literal{Value: text(v.NamedChild(0)), Prov: at(v)})
							}
						}
					}
				}
			case "class_declaration", "abstract_class_declaration":
				out.classes = append(out.classes, classOf(n, l, src, at))
			case "function_declaration", "generator_function_declaration":
				if topLevel(n, l) && n.NamedChildCount() > 0 {
					module.Methods = append(module.Methods, functionOf(n.NamedChild(0).Text(src), n, l, src, at))
				}
			case "enum_declaration":
				var name string
				for i := 0; i < n.ChildCount(); i++ {
					c := n.Child(i)
					switch c.Type(l) {
					case "identifier":
						name = text(c)
					case "enum_body":
						for j := 0; j < c.NamedChildCount(); j++ {
							a := c.NamedChild(j)
							if a.Type(l) != "enum_assignment" || a.NamedChildCount() < 2 {
								continue
							}
							if v, ok := literal(a.NamedChild(1), l, src); ok {
								out.consts = append(out.consts, core.Constant{Name: name + "." + text(a.NamedChild(0)), Value: v, Prov: at(a)})
							}
						}
					}
				}
			case "binary_expression":
				// await request<T>({ url }), read by the parser as a comparison: the request it makes.
				if fn := misreadGenericCall(n, l); fn != nil {
					if r, ok := requestOf(n, fn, n.Child(2), l, src, at); ok {
						out.reqs = append(out.reqs, r)
					}
				}
			case "call_expression":
				if n.ChildCount() < 2 {
					return
				}
				fn, args := n.Child(0), n.Child(1)
				if a := n.ChildByFieldName("arguments", l); a != nil {
					args = a // past a call's type arguments: request<T>(…)
				}
				if args.Type(l) != "arguments" {
					return
				}
				var first *ts.Node
				if args.NamedChildCount() > 0 {
					first = args.NamedChild(0)
				}
				callee := text(fn)
				if r, ok := requestOf(n, fn, args, l, src, at); ok {
					out.reqs = append(out.reqs, r)
				}
				switch {
				case fn.Type(l) == "import" || callee == "require":
					if first != nil && first.Type(l) == "string" {
						p := at(first)
						out.imports = append(out.imports, rawImport{spec: unquote(text(first)), line: p.Line, column: p.Column})
					}
				case callee == "createFileRoute":
					if first != nil && first.Type(l) == "string" {
						out.pages = append(out.pages, core.Literal{Value: unquote(text(first)), Prov: at(first)})
					}
				case strings.HasSuffix(callee, "setGlobalPrefix"):
					if first != nil && first.Type(l) == "string" {
						out.prefix = &core.Literal{Value: unquote(text(first)), Prov: at(first)}
					}
				case fn.Type(l) == "member_expression" && fn.NamedChildCount() == 2 && text(fn.NamedChild(1)) == "command" && first != nil && first.Type(l) == "string":
					// commander: program.command('upload <paths...>').description('Upload assets').
					name, _, _ := strings.Cut(unquote(text(first)), " ")
					cmd := core.Command{Name: name, Prov: at(first)}
					for p, hops := n, 0; hops < 8; hops++ {
						member := p.Parent()
						if member == nil || member.Type(l) != "member_expression" || member.Parent() == nil || member.Parent().Type(l) != "call_expression" {
							break
						}
						p = member.Parent()
						if text(member.NamedChild(member.NamedChildCount()-1)) == "description" && p.ChildCount() > 1 && p.Child(1).NamedChildCount() > 0 {
							if v, ok := literal(p.Child(1).NamedChild(0), l, src); ok {
								cmd.Summary, cmd.SummaryProv = v, at(p.Child(1).NamedChild(0))
							}
							break
						}
					}
					out.cmds = append(out.cmds, cmd)
				case callee == "createBrowserRouter" || callee == "createHashRouter" || callee == "createMemoryRouter":
					// React Router's route objects: every { path: "/x" } in the call is a page.
					walk(args, func(p *ts.Node) {
						if p.Type(l) == "pair" && p.NamedChildCount() == 2 && unquote(text(p.NamedChild(0))) == "path" {
							if v, ok := literal(p.NamedChild(1), l, src); ok {
								out.pages = append(out.pages, core.Literal{Value: v, Prov: at(p)})
							}
						}
					})
				case httpCallee.MatchString(callee) && first != nil:
					if v, ok := literal(first, l, src); ok && urlLiteral.MatchString(v) {
						called[at(first)] = true
						return
					}
					if first.Type(l) == "identifier" {
						byName = append(byName, namedCall{text(first), len(out.calls)})
					}
					out.calls = append(out.calls, core.Call{Callee: callee, Target: shorten(text(first)), Prov: at(n)})
				case fn.Type(l) == "member_expression" && fn.NamedChildCount() == 2 && fn.NamedChild(0).Type(l) == "identifier" && first != nil:
					// Express: app.get("/path", handler), app.use("/prefix", router). Kept as the
					// module's routes and includes; whether app is an Express application is decided
					// where the routers are known.
					owner, verb := text(fn.NamedChild(0)), text(fn.NamedChild(1))
					v, isPath := literal(first, l, src)
					last := args.NamedChild(args.NamedChildCount() - 1)
					switch {
					case verb == "use":
						inc := core.Include{Parent: owner, Child: text(last), Prov: at(n)}
						if isPath && args.NamedChildCount() > 1 {
							inc.Prefix = v
						}
						if last.Type(l) == "identifier" {
							out.incs = append(out.incs, inc)
						}
					case expressVerbs[verb] && isPath && strings.HasPrefix(v, "/"):
						name := "handler"
						if last.Type(l) == "identifier" || last.Type(l) == "member_expression" {
							name = text(last)
						}
						module.Methods = append(module.Methods, core.Method{Name: name, Prov: at(n),
							Decorators: []core.Decorator{{Name: owner + "." + verb, Arg: v, HasArg: true, Prov: at(n)}}})
					}
				}
			case "jsx_self_closing_element", "jsx_opening_element":
				// React Router: <Route path="/albums" element={…} /> is a page.
				if n.NamedChildCount() == 0 || text(n.NamedChild(0)) != "Route" {
					return
				}
				for i := 1; i < n.NamedChildCount(); i++ {
					a := n.NamedChild(i)
					if a.Type(l) == "jsx_attribute" && a.NamedChildCount() == 2 && text(a.NamedChild(0)) == "path" {
						if v, ok := literal(a.NamedChild(1), l, src); ok {
							out.pages = append(out.pages, core.Literal{Value: v, Prov: at(a)})
						}
					}
				}
			case "string", "template_string":
				if v, ok := urlPrefix(n, l, src); ok {
					if h, ok := hostOf(v); ok {
						h.Prov = at(n)
						_, whole := literal(n, l, src)
						h.Built = !whole
						// The property it is the value of, through a default, a choice or a list:
						// url: isProd ? 'https://a' : 'https://b', urls: [env.X || 'http://ml:3003'].
						for p, hops := n.Parent(), 0; p != nil && hops < 4; p, hops = p.Parent(), hops+1 {
							switch p.Type(l) {
							case "ternary_expression", "binary_expression", "array", "parenthesized_expression":
								continue
							case "pair":
								if p.NamedChildCount() > 0 {
									h.Key = unquote(text(p.NamedChild(0)))
								}
								h.Row = row(p, l)
							}
							break
						}
						out.hosts = append(out.hosts, h)
					}
				}
			case "pair", "variable_declarator":
				if n.Type(l) == "variable_declarator" && n.NamedChildCount() >= 2 && n.NamedChild(0).Type(l) == "identifier" {
					if v := n.NamedChild(n.NamedChildCount() - 1); v.Type(l) == "string" || v.Type(l) == "template_string" {
						held[text(n.NamedChild(0))] = at(v)
					}
				}
				if n.NamedChildCount() < 2 {
					return
				}
				// const app = express(), const router = express.Router(): an Express application or router.
				if v := n.NamedChild(n.NamedChildCount() - 1); n.Type(l) == "variable_declarator" && v.Type(l) == "call_expression" && v.ChildCount() > 0 {
					switch text(v.Child(0)) {
					case "express":
						out.routers = append(out.routers, core.Router{Var: text(n.NamedChild(0)), Kind: "express", Prov: at(n)})
					case "express.Router", "Router":
						out.routers = append(out.routers, core.Router{Var: text(n.NamedChild(0)), Kind: "Router", Prov: at(n)})
					}
				}
				// const mapAsset = (…) => { … } at the top of a module is a function of the module.
				if decl := n.Parent(); n.Type(l) == "variable_declarator" && decl != nil && topLevel(decl, l) {
					if declaredFunction(n, l, src) != nil {
						module.Methods = append(module.Methods, functionOf(n.NamedChild(0).Text(src), n, l, src, at))
					}
				}
				key, value := n.NamedChild(0), n.NamedChild(n.NamedChildCount()-1)
				if !hostKey.MatchString(unquote(text(key))) {
					return
				}
				// host: 'redis', or host: env.REDIS_HOSTNAME || 'redis' — the default is the literal.
				if value.Type(l) == "binary_expression" && value.ChildCount() == 3 {
					if op := text(value.Child(1)); op == "||" || op == "??" {
						value = value.Child(2)
					}
				}
				if v, ok := literal(value, l, src); ok && hostName.MatchString(v) {
					out.hosts = append(out.hosts, core.HostRef{Host: v, Value: v, Prov: at(value)})
				}
			}
		})
		out.registry = registryOf(root, l, src, at)
	})
	out.calls = resolveNamed(out.calls, byName, held, out.hosts, called)
	for i := range out.hosts {
		out.hosts[i].Called = called[out.hosts[i].Prov]
	}
	return out, partial
}

// namedCall is an HTTP call whose target is a name, and where that call is in the list.
type namedCall struct {
	name  string
	index int
}

// resolveNamed turns a call to a name that holds a URL literal into a call to that URL: the
// literal is marked called, and the call is no longer one whose target is unknown.
func resolveNamed(calls []core.Call, byName []namedCall, held map[string]core.Provenance, hosts []core.HostRef, called map[core.Provenance]bool) []core.Call {
	isHost := map[core.Provenance]bool{}
	for _, h := range hosts {
		isHost[h.Prov] = true
	}
	resolved := map[int]bool{}
	for _, c := range byName {
		if at, ok := held[c.name]; ok && isHost[at] {
			called[at] = true
			resolved[c.index] = true
		}
	}
	if len(resolved) == 0 {
		return calls
	}
	var kept []core.Call
	for i, c := range calls {
		if !resolved[i] {
			kept = append(kept, c)
		}
	}
	return kept
}

// classOf reads a class: its decorators — written before it, inside an export statement, or on
// the declaration itself — what its constructor takes, and its decorated methods.
func classOf(n *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) core.Class {
	c := core.Class{Prov: at(n)}
	var decorators []core.Decorator
	if parent := n.Parent(); parent != nil && parent.Type(l) == "export_statement" {
		for i := 0; i < parent.ChildCount(); i++ {
			if d := parent.Child(i); d.Type(l) == "decorator" {
				decorators = append(decorators, decoratorOf(d, l, src, at))
			}
		}
	}
	for i := 0; i < n.ChildCount(); i++ {
		ch := n.Child(i)
		switch ch.Type(l) {
		case "decorator":
			decorators = append(decorators, decoratorOf(ch, l, src, at))
		case "type_identifier", "identifier":
			if c.Name == "" {
				c.Name = ch.Text(src)
			}
		case "class_heritage":
			walk(ch, func(h *ts.Node) {
				if h.Type(l) == "extends_clause" && h.NamedChildCount() > 0 {
					c.Extends = append(c.Extends, h.NamedChild(0).Text(src))
				}
			})
		case "class_body":
			var pending []core.Decorator
			doc, docAt := "", core.Provenance{}
			for j := 0; j < ch.ChildCount(); j++ {
				m := ch.Child(j)
				switch m.Type(l) {
				case "comment":
					// The comment just above a method, before or among its decorators, is its doc.
					if len(pending) == 0 {
						doc, docAt = commentSentence(m.Text(src)), at(m)
					}
					continue
				case "decorator":
					pending = append(pending, decoratorOf(m, l, src, at))
				case "method_definition":
					name := ""
					for k := 0; k < m.ChildCount(); k++ {
						if t := m.Child(k).Type(l); t == "property_identifier" || t == "private_property_identifier" {
							name = m.Child(k).Text(src)
							break
						}
					}
					if name == "constructor" {
						c.Injects = injected(m, l, src, at)
						c.Params = params(m, l, src, at)
					} else {
						meth := core.Method{Name: name, Decorators: pending, Prov: at(m), EndLine: at(m).Line + int(m.EndPoint().Row-m.StartPoint().Row)}
						meth.Invokes, meth.Queries, meth.Named = body(m, l, src, at)
						meth.Branches, meth.Exits = forks(m, l, src, at)
						if doc != "" {
							meth.Doc, meth.DocProv = doc, docAt
						}
						c.Methods = append(c.Methods, meth)
					}
					pending = nil
					doc = ""
				case "public_field_definition":
					f := core.Field{Prov: at(m), Decorators: pending}
					for k := 0; k < m.ChildCount(); k++ {
						part := m.Child(k)
						switch part.Type(l) {
						case "decorator":
							f.Decorators = append(f.Decorators, decoratorOf(part, l, src, at))
						case "property_identifier":
							f.Name = part.Text(src)
						case "type_annotation":
							if part.NamedChildCount() > 0 {
								f.Type = part.NamedChild(0).Text(src)
							}
						}
					}
					if len(f.Decorators) > 0 {
						c.Fields = append(c.Fields, f)
					}
					pending = nil
					doc = ""
				case "{", "}", ";":
				default:
					pending = nil
					doc = ""
				}
			}
		}
	}
	c.Decorators = decorators
	return c
}

// injected lists the types a constructor takes: constructor(private service: AlbumService).
func injected(ctor *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) []core.Literal {
	var out []core.Literal
	for i := 0; i < ctor.ChildCount(); i++ {
		params := ctor.Child(i)
		if params.Type(l) != "formal_parameters" {
			continue
		}
		for j := 0; j < params.NamedChildCount(); j++ {
			p := params.NamedChild(j)
			for k := 0; k < p.ChildCount(); k++ {
				ann := p.Child(k)
				if ann.Type(l) != "type_annotation" {
					continue
				}
				for t := 0; t < ann.NamedChildCount(); t++ {
					ty := ann.NamedChild(t)
					name := ty.Text(src)
					if ty.Type(l) == "generic_type" && ty.NamedChildCount() > 0 {
						name = ty.NamedChild(0).Text(src)
					}
					out = append(out, core.Literal{Value: name, Prov: at(ty)})
					break
				}
			}
		}
	}
	return out
}

// importedNames are the names an import brings in, as the module exports them: import { a, b as c }
// brings a and b. `import type` and `type X` bring in nothing that runs, so they are left out; so are a
// default import and a namespace, which name nothing the module exports by that name.
func importedNames(n *ts.Node, l *ts.Language, src []byte) []string {
	var out []string
	for i := 0; i < n.ChildCount(); i++ {
		clause := n.Child(i)
		if clause.Type(l) == "type" {
			return nil
		}
		if clause.Type(l) != "import_clause" {
			continue
		}
		walk(clause, func(s *ts.Node) {
			if s.Type(l) != "import_specifier" || s.NamedChildCount() == 0 {
				return
			}
			for j := 0; j < s.ChildCount(); j++ {
				if s.Child(j).Type(l) == "type" {
					return
				}
			}
			out = append(out, s.NamedChild(0).Text(src))
		})
	}
	return out
}

// topLevel reports a declaration at the top of a module, exported or not.
func topLevel(n *ts.Node, l *ts.Language) bool {
	p := n.Parent()
	if p != nil && p.Type(l) == "export_statement" {
		p = p.Parent()
	}
	return p != nil && p.Type(l) == "program"
}

// functionOf reads a module-level function as a method is read: what it calls, the tables it names.
func functionOf(name string, n *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) core.Method {
	m := core.Method{Name: name, Prov: at(n), EndLine: at(n).Line + int(n.EndPoint().Row-n.StartPoint().Row)}
	m.Invokes, m.Queries, m.Named = body(n, l, src, at)
	m.Branches, m.Exits = forks(n, l, src, at)
	m.Sends = sends(n, l, src)
	return m
}

// params lists a constructor's parameters by name and type: (private service: AlbumService).
func params(ctor *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) []core.Param {
	var out []core.Param
	for i := 0; i < ctor.ChildCount(); i++ {
		ps := ctor.Child(i)
		if ps.Type(l) != "formal_parameters" {
			continue
		}
		for j := 0; j < ps.NamedChildCount(); j++ {
			p := ps.NamedChild(j)
			var name, typ string
			for k := 0; k < p.ChildCount(); k++ {
				switch ch := p.Child(k); ch.Type(l) {
				case "identifier":
					name = ch.Text(src)
				case "type_annotation":
					if ch.NamedChildCount() > 0 {
						ty := ch.NamedChild(0)
						typ = ty.Text(src)
						if ty.Type(l) == "generic_type" && ty.NamedChildCount() > 0 {
							typ = ty.NamedChild(0).Text(src)
						}
					}
				}
			}
			if name != "" && typ != "" {
				out = append(out, core.Param{Name: name, Type: typ, Prov: at(p)})
			}
		}
	}
	return out
}

// Query builders' table methods: Kysely's, and the verb each one is.
var queryOps = map[string]string{"selectFrom": "reads", "insertInto": "writes", "updateTable": "updates", "deleteFrom": "deletes", "mergeInto": "writes"}

// body reads what a method does to its own object, and which tables its queries name.
func body(m *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) (invokes []core.Invocation, queries []core.Query, named []core.Mention) {
	// arg is what a call's first argument can be, where that is written out: a string literal, or
	// a choice between two.
	arg := func(call *ts.Node) []string {
		for i := 1; i < call.ChildCount(); i++ {
			args := call.Child(i)
			if args.Type(l) != "arguments" || args.NamedChildCount() == 0 {
				continue
			}
			first := args.NamedChild(0)
			if v, ok := literal(first, l, src); ok {
				return []string{v}
			}
			if first.Type(l) == "ternary_expression" && first.NamedChildCount() == 3 {
				a, okA := literal(first.NamedChild(1), l, src)
				b, okB := literal(first.NamedChild(2), l, src)
				if okA && okB {
					return []string{a, b}
				}
			}
		}
		return nil
	}
	ctes := commonTables(m, l, src)
	walk(m, func(n *ts.Node) {
		if n.Type(l) == "pair" && n.NamedChildCount() == 2 && n.NamedChild(0).Text(src) == "name" {
			// { name: JobName.AssetDelete, data: … } — in the body, not in a decorator above it.
			for p := n.Parent(); p != nil && p != m; p = p.Parent() {
				if p.Type(l) == "decorator" {
					return
				}
			}
			value := n.NamedChild(1)
			if v, ok := literal(value, l, src); ok {
				named = append(named, core.Mention{Value: v, Case: caseOf(n, m, l, src), Prov: at(n)})
			} else if value.Type(l) == "member_expression" {
				named = append(named, core.Mention{Expr: value.Text(src), Case: caseOf(n, m, l, src), Prov: at(n)})
			}
			return
		}
		if fn := misreadGenericCall(n, l); fn != nil {
			// await this.predict<T>(…), read by the parser as (await this.predict) < T > (…).
			if fn.Type(l) == "member_expression" && fn.NamedChildCount() == 2 {
				prop, obj := fn.NamedChild(1).Text(src), fn.NamedChild(0)
				switch {
				case obj.Type(l) == "this":
					invokes = append(invokes, core.Invocation{Method: prop, Prov: at(n)})
				case obj.Type(l) == "member_expression" && obj.NamedChildCount() == 2 && obj.NamedChild(0).Type(l) == "this":
					invokes = append(invokes, core.Invocation{Object: obj.NamedChild(1).Text(src), Method: prop, Prov: at(n)})
				}
			}
			return
		}
		if n.Type(l) != "call_expression" || n.ChildCount() < 2 {
			return
		}
		fn := n.Child(0)
		if fn.Type(l) == "identifier" {
			// A plain function call: followed only if the name turns out to be a function of this
			// code, so a library's — fetch, require, a framework helper — costs nothing to record.
			invokes = append(invokes, core.Invocation{Method: fn.Text(src), Free: true, Prov: at(n)})
			return
		}
		if fn.Type(l) != "member_expression" || fn.NamedChildCount() < 2 {
			return
		}
		prop := fn.NamedChild(fn.NamedChildCount() - 1).Text(src)
		if op, ok := queryOps[prop]; ok {
			if args := n.Child(1); args.NamedChildCount() > 0 {
				if t, ok := literal(args.NamedChild(0), l, src); ok {
					t, _, _ = strings.Cut(t, " as ") // 'album_user as au': the alias is the query's, not the table's
					if t = strings.TrimSpace(t); !ctes.names(t, n) {
						queries = append(queries, core.Query{Table: t, Op: op, Prov: at(n)})
					}
				}
			}
			return
		}
		obj := fn.NamedChild(0)
		switch {
		case obj.Type(l) == "this":
			invokes = append(invokes, core.Invocation{Method: prop, Args: arg(n), Prov: at(n)})
		case obj.Type(l) == "member_expression" && obj.NamedChildCount() == 2 && obj.NamedChild(0).Type(l) == "this":
			invokes = append(invokes, core.Invocation{Object: obj.NamedChild(1).Text(src), Method: prop, Args: arg(n), Prov: at(n)})
		}
	})
	return invokes, queries, named
}

// caseOf is the labels of the switch case a node is written in, within a method: its own, and those of
// the empty cases just before it, which fall into it. A literal label is its value; any other, as written.
func caseOf(n, m *ts.Node, l *ts.Language, src []byte) []string {
	var c *ts.Node
	for p := n.Parent(); p != nil && p != m; p = p.Parent() {
		if p.Type(l) == "switch_case" {
			c = p
			break
		}
	}
	if c == nil || c.NamedChildCount() == 0 {
		return nil
	}
	label := func(c *ts.Node) string {
		if v, ok := literal(c.NamedChild(0), l, src); ok {
			return v
		}
		return c.NamedChild(0).Text(src)
	}
	out := []string{label(c)}
	for p := c.PrevSibling(); p != nil; p = p.PrevSibling() {
		if p.Type(l) == "comment" {
			continue
		}
		if p.Type(l) != "switch_case" || p.NamedChildCount() != 1 {
			break
		}
		out = append([]string{label(p)}, out...)
	}
	return out
}

// registryOf reports a file whose top level only lists what it imports: imports, and exports whose
// values are arrays or objects of imported names alone — NestJS's export const services =
// [ActivityService, AlbumService, …]. It cites the export. A re-exporting index is not one: through
// it, its importers do use what it re-exports, and that chain is kept.
func registryOf(root *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) *core.Provenance {
	imported := map[string]bool{}
	var listed *ts.Node
	// names reports whether a value is a collection made of imported names and nothing else.
	names := func(v *ts.Node) bool {
		for v != nil && (v.Type(l) == "as_expression" || v.Type(l) == "satisfies_expression") && v.NamedChildCount() > 0 {
			v = v.NamedChild(0)
		}
		if v == nil || (v.Type(l) != "array" && v.Type(l) != "object") || v.NamedChildCount() == 0 {
			return false
		}
		for i := 0; i < v.NamedChildCount(); i++ {
			e := v.NamedChild(i)
			switch e.Type(l) {
			case "comment":
				continue
			case "spread_element", "pair":
				e = e.NamedChild(e.NamedChildCount() - 1)
			}
			if t := e.Type(l); (t != "identifier" && t != "shorthand_property_identifier") || !imported[e.Text(src)] {
				return false
			}
		}
		return true
	}
	for i := 0; i < root.NamedChildCount(); i++ {
		n := root.NamedChild(i)
		switch n.Type(l) {
		case "comment":
		case "import_statement":
			walk(n, func(c *ts.Node) {
				if c.Type(l) == "identifier" {
					imported[c.Text(src)] = true
				}
			})
		case "export_statement":
			decl := n.ChildByFieldName("declaration", l)
			if decl == nil || decl.Type(l) != "lexical_declaration" {
				return nil
			}
			for j := 0; j < decl.NamedChildCount(); j++ {
				d := decl.NamedChild(j)
				if d.Type(l) != "variable_declarator" || !names(d.ChildByFieldName("value", l)) {
					return nil
				}
			}
			listed = n
		default:
			return nil
		}
	}
	if listed == nil {
		return nil
	}
	p := at(listed)
	return &p
}

// cte is a common table expression a query declares: .with('cte', (qb) => …).
type cte struct {
	name      string
	def       *ts.Node // its definition, where the name still means a table of the database
	recursive bool     // .withRecursive: the name means the CTE inside its own definition too
}

type ctes []cte

// commonTables finds the CTEs a method's queries declare, in both of Kysely's forms: a name —
// .with('cte', …), with or without a column list — or a callback that names it —
// .with((cte) => cte('mapping').materialized(), …).
func commonTables(m *ts.Node, l *ts.Language, src []byte) ctes {
	var out ctes
	walk(m, func(n *ts.Node) {
		if n.Type(l) != "call_expression" || n.ChildCount() < 2 {
			return
		}
		fn, args := n.Child(0), n.Child(1)
		if fn.Type(l) != "member_expression" || fn.NamedChildCount() < 2 || args.Type(l) != "arguments" || args.NamedChildCount() < 2 {
			return
		}
		method := fn.NamedChild(fn.NamedChildCount() - 1).Text(src)
		if method != "with" && method != "withRecursive" {
			return
		}
		first, def := args.NamedChild(0), args.NamedChild(1)
		var names []string
		if v, ok := literal(first, l, src); ok {
			v, _, _ = strings.Cut(v, "(") // 'cte(id, name)': the columns are the CTE's, not its name
			names = append(names, strings.TrimSpace(v))
		} else if first.Type(l) == "arrow_function" {
			param := ""
			if p := first.Child(0); p != nil && p.Type(l) == "identifier" {
				param = p.Text(src)
			} else if ps := first.ChildByFieldName("parameters", l); ps != nil && ps.NamedChildCount() > 0 {
				param = ps.NamedChild(0).Text(src)
			}
			walk(first, func(c *ts.Node) {
				if param == "" || c.Type(l) != "call_expression" || c.ChildCount() < 2 || c.Child(0).Text(src) != param {
					return
				}
				if a := c.Child(1); a.NamedChildCount() > 0 {
					if v, ok := literal(a.NamedChild(0), l, src); ok {
						names = append(names, strings.TrimSpace(v))
					}
				}
			})
		}
		for _, name := range names {
			out = append(out, cte{name: name, def: def, recursive: method == "withRecursive"})
		}
	})
	return out
}

// names reports whether a query's table at n is a CTE rather than a table. A CTE may share a
// table's name — .with('album_user', (qb) => qb.selectFrom('album_user')…) — and inside its own
// definition the name is still the table: that read is real, and kept.
func (cs ctes) names(table string, n *ts.Node) bool {
	found := false
	for _, c := range cs {
		if c.name != table {
			continue
		}
		found = true
		if !c.recursive && n.StartByte() >= c.def.StartByte() && n.EndByte() <= c.def.EndByte() {
			return false
		}
	}
	return found
}

// misreadGenericCall recognises a call with type arguments that the parser read as two
// comparisons — `await this.predict<T>(a, b)` as `(await this.predict) < T > (a, b)` — a known
// gap in the TypeScript grammar's runtime (docs/decisions.md, 5 Oct), and returns the function the
// call names. A real comparison is never followed by a parenthesised argument list.
func misreadGenericCall(n *ts.Node, l *ts.Language) *ts.Node {
	if n.Type(l) != "binary_expression" || n.ChildCount() != 3 || n.Child(1).Type(l) != ">" {
		return nil
	}
	if n.Child(2).Type(l) != "parenthesized_expression" {
		return nil
	}
	left := n.Child(0)
	if left.Type(l) != "binary_expression" || left.ChildCount() != 3 || left.Child(1).Type(l) != "<" {
		return nil
	}
	fn := left.Child(0)
	if fn.Type(l) == "await_expression" && fn.NamedChildCount() > 0 {
		fn = fn.NamedChild(0)
	}
	return fn
}

// jsdocLink is an inline {@link Name} — kept as the name.
var jsdocLink = regexp.MustCompile(`\{@link\s+([^}\s]+)[^}]*\}`)

// commentSentence is a doc comment's first sentence, its markers and tags taken off: /** Uploads an
// asset. @param … */ is "Uploads an asset."
func commentSentence(c string) string {
	var words []string
	for _, line := range strings.Split(c, "\n") {
		t := strings.TrimSpace(line)
		t = strings.TrimPrefix(t, "/**")
		t = strings.TrimPrefix(t, "/*")
		t = strings.TrimSuffix(t, "*/")
		t = strings.TrimPrefix(t, "//")
		t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "*"))
		if strings.HasPrefix(t, "@") || strings.HasPrefix(t, "eslint") || strings.HasPrefix(t, "TODO") {
			break
		}
		if t != "" {
			words = append(words, t)
		}
	}
	text := jsdocLink.ReplaceAllString(strings.Join(words, " "), "$1")
	for i := 0; i+1 < len(text); i++ {
		if text[i] == '.' && text[i+1] == ' ' {
			return shorten(text[:i+1])
		}
	}
	if len(strings.Fields(text)) < 3 {
		return "" // a label, not a sentence
	}
	return shorten(text)
}

// declaredFunction is the function a declarator gives its name: const f = (…) => …, or one the parser
// misreads — const f = async <T>(…) => …, read as async < T > ((…) => …) — the arrow on the right.
func declaredFunction(n *ts.Node, l *ts.Language, src []byte) *ts.Node {
	if n.NamedChildCount() < 2 {
		return nil
	}
	v := n.NamedChild(n.NamedChildCount() - 1)
	switch v.Type(l) {
	case "arrow_function", "function_expression":
		return v
	case "binary_expression":
		right := v.NamedChild(v.NamedChildCount() - 1)
		if t := strings.TrimSpace(v.Text(src)); right != nil && right.Type(l) == "arrow_function" &&
			(strings.HasPrefix(t, "async <") || strings.HasPrefix(t, "<")) {
			return right
		}
	}
	return nil
}

// decoratorOf reads @Name, @Name('arg'), @Name({ path: 'arg', summary: '…' }).
func decoratorOf(d *ts.Node, l *ts.Language, src []byte, at func(*ts.Node) core.Provenance) core.Decorator {
	out := core.Decorator{Prov: at(d)}
	if d.NamedChildCount() == 0 {
		return out
	}
	e := d.NamedChild(0)
	if e.Type(l) != "call_expression" {
		out.Name = e.Text(src)
		return out
	}
	out.Name = e.Child(0).Text(src)
	if e.ChildCount() < 2 {
		return out
	}
	args := e.Child(1)
	for i := 0; i < args.NamedChildCount(); i++ {
		a := args.NamedChild(i)
		if i == 0 {
			if v, ok := literal(a, l, src); ok {
				out.Arg, out.HasArg = v, true
			} else if a.Type(l) == "arrow_function" {
				// () => AssetTable: the class at a relation's other end.
				if body := a.NamedChild(a.NamedChildCount() - 1); body != nil && body.Type(l) == "identifier" {
					out.Target = body.Text(src)
				}
			} else if a.Type(l) != "object" {
				out.ArgExpr = a.Text(src)
			}
		}
		if a.Type(l) != "object" {
			continue
		}
		for j := 0; j < a.NamedChildCount(); j++ {
			pair := a.NamedChild(j)
			if pair.Type(l) != "pair" || pair.NamedChildCount() < 2 {
				continue
			}
			key, value := unquote(pair.NamedChild(0).Text(src)), pair.NamedChild(1)
			v, ok := literal(value, l, src)
			if !ok {
				switch value.Type(l) {
				case "true", "false", "number", "null":
					v, ok = value.Text(src), true
				}
			}
			if !ok {
				if value.Type(l) == "member_expression" || value.Type(l) == "identifier" {
					if out.Exprs == nil {
						out.Exprs = map[string]string{}
					}
					out.Exprs[key] = value.Text(src)
				}
				continue
			}
			if out.Options == nil {
				out.Options = map[string]string{}
			}
			out.Options[key] = v
			switch key {
			case "summary":
				out.Summary, out.SummaryProv = v, at(value)
			case "path":
				if i == 0 {
					out.Arg, out.HasArg = v, true
				}
			}
		}
	}
	return out
}

// literal is a string node's value, or a template string with nothing substituted.
func literal(n *ts.Node, l *ts.Language, src []byte) (string, bool) {
	switch n.Type(l) {
	case "string":
		return unquote(n.Text(src)), true
	case "template_string":
		for i := 0; i < n.ChildCount(); i++ {
			if n.Child(i).Type(l) == "template_substitution" {
				return "", false
			}
		}
		return unquote(n.Text(src)), true
	}
	return "", false
}

// urlPrefix is the literal start of a string: the whole of a plain string, or a template string
// up to its first substitution — `http://ml:3003/${path}` still names its host.
func urlPrefix(n *ts.Node, l *ts.Language, src []byte) (string, bool) {
	if v, ok := literal(n, l, src); ok {
		return v, true
	}
	if n.Type(l) != "template_string" {
		return "", false
	}
	var b strings.Builder
	for i := 0; i < n.ChildCount(); i++ {
		c := n.Child(i)
		if c.Type(l) == "template_substitution" {
			break
		}
		if c.Type(l) == "string_fragment" {
			b.WriteString(c.Text(src))
		}
	}
	return b.String(), b.Len() > 0
}

// rowsMin is how many records alike make a list of data rather than a setting: a client given
// two servers to try is configured; a page given forty companies to link to is content.
const rowsMin = 3

// row reports a pair that is a field of one object among at least rowsMin in a list literal:
// [{ company: 'Abriz', url: 'https://abriz.ai' }, …].
func row(pair *ts.Node, l *ts.Language) bool {
	obj := pair.Parent()
	if obj == nil || obj.Type(l) != "object" {
		return false
	}
	list := obj.Parent()
	if list == nil || list.Type(l) != "array" {
		return false
	}
	objects := 0
	for i := 0; i < list.NamedChildCount(); i++ {
		if list.NamedChild(i).Type(l) == "object" {
			objects++
		}
	}
	return objects >= rowsMin
}

func hostOf(v string) (core.HostRef, bool) {
	m := urlLiteral.FindStringSubmatch(v)
	if m == nil {
		return core.HostRef{}, false
	}
	return core.HostRef{Scheme: m[1], Host: m[2], Port: m[3], Value: v}, true
}

func unquote(s string) string {
	return strings.Trim(s, "'\"`")
}

func shorten(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 80 {
		cut := 77
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut-- // never inside a character
		}
		return s[:cut] + "…"
	}
	return s
}
