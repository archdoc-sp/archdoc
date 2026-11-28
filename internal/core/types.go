package core

import (
	"fmt"
	"strings"
)

// Provenance is where a fact came from: the file that proves it, and the line within that
// file. Every fact carries exactly one — the file that won the merge.
//
// O-8 established that compose-go discards source positions, so extraction runs two passes
// and reconciles them by key path. See docs/decisions.md, 2026-08-26.
type Provenance struct {
	// Origin says what kind of evidence this is. The zero value is Extraction, because a
	// fact read from a file is the ordinary case and the one every parser produces.
	Origin Origin `json:"origin,omitempty"`

	File   string `json:"file"`             // repository-relative
	Line   int    `json:"line"`             // 1-indexed; 0 means unknown
	Column int    `json:"column,omitempty"` // 1-indexed; 0 means unknown

	// Note carries the evidence for an origin that has no line: which catalog entry matched,
	// or which model run proposed it. A catalog fact is traceable — just not to a file.
	Note string `json:"note,omitempty"`
}

// String renders provenance the way an editor expects: path/to/file.yml:13. A fact with no
// line renders as its origin and note instead — "catalog: postgres".
func (p Provenance) String() string {
	if p.File == "" && p.Note != "" {
		return string(p.origin()) + ": " + p.Note
	}
	if p.Line == 0 {
		return p.File
	}
	return fmt.Sprintf("%s:%d", p.File, p.Line)
}

func (p Provenance) origin() Origin {
	if p.Origin == "" {
		return Extraction
	}
	return p.Origin
}

// Known reports whether this provenance actually points somewhere. A fact whose provenance is
// unknown must not be emitted — P1 requires every element to be traceable.
//
// What counts as traceable depends on the origin. A file said it, so it needs a line. A catalog
// or the model supplied it, so it needs to name what supplied it — AC-1 admits catalog
// provenance explicitly, and demanding a line for something no file stated would make the
// criterion unsatisfiable rather than strict.
func (p Provenance) Known() bool {
	switch p.origin() {
	case Catalog, Semantic:
		return p.Note != ""
	default:
		return p.File != "" && p.Line > 0
	}
}

// EvidenceKind records how strongly a node is attested. §3 of the product definition:
// declared and referenced are both real evidence, distinguished so the reader knows which
// boxes are proven infrastructure and which are declared intentions. Inferred must not exist
// in R1.
type EvidenceKind string

const (
	// Declared means the repository defines it — a service in a compose file.
	Declared EvidenceKind = "declared"
	// Referenced means the repository points at it without defining it — a host in an
	// environment variable. Proves the system talks to it, and nothing more.
	Referenced EvidenceKind = "referenced"
)

// Service is a container-level component found in configuration.
type Service struct {
	Name     string       `json:"name"`  // the compose service key, and the canonical identity
	Image    string       `json:"image"` // empty when the service is built rather than pulled
	Evidence EvidenceKind `json:"evidence"`
	Prov     Provenance   `json:"provenance"`

	// DependsOn is every service this one names as a dependency (EXT/MDL-02).
	DependsOn []Dependency `json:"depends_on,omitempty"`

	// Ports are the published ones only. An unpublished port is internal plumbing; a
	// published one is declared evidence that something outside reaches in, which is where
	// actors come from.
	Ports []Port `json:"ports,omitempty"`

	// Endpoints are network locations named in this service's environment (MDL-04).
	Endpoints []Endpoint `json:"endpoints,omitempty"`

	// Listens are the addresses its environment tells a program to listen on — API_ADDR=:8080,
	// PORT=3000 — a port and no host (F-62).
	Listens []Endpoint `json:"listens,omitempty"`

	// Bypass are the hosts its NO_PROXY sends past the proxy it is given, as written: a name, a
	// .suffix, or * for all (F-61).
	Bypass []string `json:"bypass,omitempty"`

	// Vars are the names of the variables its environment sets, in name order, each at the line that
	// sets it — never a value. A name alone can say what a service talks to: a service given
	// ANTHROPIC_API_KEY calls Anthropic's API (F-60).
	Vars []Var `json:"vars,omitempty"`

	// Networks this service is attached to (MDL-09). Membership is a declared boundary: two
	// services on no common network cannot reach each other, whatever else the file says.
	Networks []NetworkRef `json:"networks,omitempty"`

	// Aliases are the other names this service answers to — container_name, and any network
	// aliases. A gateway's routing table names upstreams by hostname, and the hostname is not
	// always the service key: Supabase routes to `realtime-dev.supabase-realtime`, which the
	// compose file declares as that service's container_name. Resolving through aliases is
	// what stops a real service being drawn twice, once as itself and once as a stranger.
	Aliases []string `json:"aliases,omitempty"`

	// Mounts are the files and directories the repository hands to this container. They
	// matter because a gateway's routing table arrives this way, and the mount line is the
	// repository saying where its own configuration lives.
	Mounts []Mount `json:"mounts,omitempty"`

	// Runs is the program a service built rather than pulled starts, where its Dockerfile's
	// command names one (F-59): CMD ["tinyproxy", "-d"] runs tinyproxy. What that program is, is
	// the catalog's to say, as an image's is.
	Runs *Program `json:"runs,omitempty"`
}

// DevServer is a web application's development server, as its configuration states it (F-63): the
// port it listens on, and the paths it forwards to another server — Vite's server.proxy, '/api' to
// http://127.0.0.1:8080.
type DevServer struct {
	File     string     `json:"file"` // vite.config.ts, repository-relative
	Port     int        `json:"port,omitempty"`
	PortProv Provenance `json:"port_provenance,omitzero"`
	Forwards []Forward  `json:"forwards,omitempty"`
}

// Forward is one path a development server sends on to another server.
type Forward struct {
	Path   string     `json:"path"`   // /api
	Target string     `json:"target"` // http://127.0.0.1:8080
	Prov   Provenance `json:"provenance"`
}

// DevContainer is a Dev Container that attaches to a Compose service: the service the editor's
// programs run in, and what its environment gives them — the addresses it names, and those it tells
// a program to listen on. Only what the repository's own Compose files state.
type DevContainer struct {
	File      string     `json:"file"`    // devcontainer.json, repository-relative
	Service   string     `json:"service"` // the Compose service it attaches to
	Endpoints []Endpoint `json:"endpoints,omitempty"`
	Listens   []Endpoint `json:"listens,omitempty"`
	// Networks are the networks the service is on, in name order: where a program run inside it
	// runs, and what it can reach.
	Networks []string   `json:"networks,omitempty"`
	Prov     Provenance `json:"provenance"` // the line naming the service
}

// Var is a variable an environment sets, by name.
type Var struct {
	Name string     `json:"name"`
	Prov Provenance `json:"provenance"`
}

// Program is the program a Dockerfile's command starts, at the line that starts it.
type Program struct {
	Name string     `json:"name"` // the executable's base name: tinyproxy, nginx, weed
	Prov Provenance `json:"provenance"`
}

// Mount is one bind mount: a path in the repository, and where the container sees it.
type Mount struct {
	Source string     `json:"source"` // repository-relative
	Target string     `json:"target"` // the path inside the container
	Prov   Provenance `json:"provenance"`
}

// Route is a routing rule read from a gateway's own configuration (MDL-03/EXT-03).
//
// depends_on says a gateway starts after a service; a route says traffic actually reaches it.
// Only the second justifies an arrow, which is why routes are extracted separately rather than
// inferred from the compose file.
type Route struct {
	Gateway string `json:"gateway"` // the service whose configuration declared it
	Target  string `json:"target"`  // the host it routes to
	Path    string `json:"path,omitempty"`

	// Config is the file the rule was read from, repository-relative. It is not the same file
	// as the compose file, and a reader following the citation needs to land in the right one.
	Config string     `json:"config"`
	Prov   Provenance `json:"provenance"`
}

// NetworkRef is one service's membership of one network.
type NetworkRef struct {
	Name string     `json:"name"`
	Prov Provenance `json:"provenance"`
}

// Network is a network the file declares, and what it declares about it.
type Network struct {
	Name string `json:"name"`

	// Internal is Compose's own `internal: true` — the network has no outbound external
	// connectivity. It is the one trust boundary configuration states outright, so MDL-11
	// can record it without inferring anything.
	Internal bool `json:"internal,omitempty"`

	Prov Provenance `json:"provenance"`
}

// Dependency is one entry of a service's depends_on.
type Dependency struct {
	Service string     `json:"service"`
	Prov    Provenance `json:"provenance"`
}

// Port is a published port mapping: the host side is what makes it reachable from outside.
type Port struct {
	Published string     `json:"published"` // string, because Compose allows ranges and "8080"
	Target    int        `json:"target"`
	Protocol  string     `json:"protocol,omitempty"` // tcp when unstated
	Prov      Provenance `json:"provenance"`
}

// Endpoint is a network location named by an environment value — REDIS_URL, S3_ENDPOINT,
// DATABASE_HOST. It is how a repository points at something it does not itself declare.
//
// Only the location is kept. The raw environment map is deliberately not carried in the
// FactSet: Compose environments hold credentials, and the FactSet is written to disk. Carrying
// only parsed locations means there is nothing to redact later.
type Endpoint struct {
	Var    string     `json:"var"`              // the variable that named it
	Scheme string     `json:"scheme,omitempty"` // postgres, redis, https, s3 — "" when bare host
	Host   string     `json:"host"`
	Port   int        `json:"port,omitempty"`
	Prov   Provenance `json:"provenance"`
}

// FactSet is everything extraction found, and the contract between the deterministic half of
// the pipeline and everything downstream. It is produced by reading files only — no guessing
// and no model involved. See §11 of the product definition.
type FactSet struct {
	Root string `json:"root"` // absolute path to the repository that was scanned

	// DevContainers are the development environments the repository declares, where its Dev
	// Container attaches to a Compose service: what that service's environment gives the programs
	// run inside it (F-62).
	DevContainers []DevContainer `json:"dev_containers,omitempty"`

	// Name is the system being documented — Compose's own project name where the file
	// declares one, and the repository's directory otherwise. It is what the context view
	// puts on the box that everything declared collapses into.
	Name string `json:"name"`

	// Source is the compose file discovery selected, repository-relative.
	Source string `json:"source"`

	// Considered lists every file discovery examined, whether or not it was chosen. Recorded
	// so a reader can see what was skipped rather than having to trust that nothing was.
	Considered []Candidate `json:"considered"`

	Services []Service `json:"services"`

	// Networks the file declares at the top level, in name order.
	Networks []Network `json:"networks,omitempty"`

	// Routes read from gateway configuration the compose file mounts (MDL-03).
	Routes []Route `json:"routes,omitempty"`

	// Apps are the applications the repository holds, found by their manifests (F-02, D-5) —
	// every manifest discovery read, including the ones that are not a running part of the
	// system (libraries, tests, docs, tooling), each with its role and why.
	Apps []App `json:"apps,omitempty"`

	// Interpolation is the dotenv file Compose's ${VARIABLES} were filled from, repository-
	// relative, or empty when none was found. Sample is set when it is a sample — example.env,
	// .env.example, .env.sample — whose values are defaults a real deployment may override.
	Interpolation *EnvSource `json:"interpolation,omitempty"`

	// APIs are the API descriptions the repository holds — OpenAPI documents — each with the code
	// that is a client of it.
	APIs []API `json:"apis,omitempty"`

	// Sources are the code of each application that runs as a container, read with a parser
	// (F-03): its files and what each one imports. Applications in a language archdoc does not
	// read yet have none, and coverage says so.
	Sources []Source `json:"sources,omitempty"`
	// Unread is the code in the repository no application's reading took in, by folder and why
	// (What archdoc couldn't read): the edge of the map, stated rather than left silent.
	Unread []Unread `json:"unread,omitempty"`

	// Written is what the repository's people wrote about it — its README's paragraphs, each document's
	// title and opening — and Tests its tests' names: read for evidence (Model.Evidence), never written.
	// Strings are the words a locale file gives each key its pages show: en.json's "upload": "Upload".
	Written []Excerpt          `json:"written,omitempty"`
	Tests   []Excerpt          `json:"tests,omitempty"`
	Strings map[string]Literal `json:"strings,omitempty"`
}

// API is an API described in a file of the repository: an OpenAPI document, its operations, and
// the code found to be a client of it.
type API struct {
	File       string      `json:"file"`
	Operations []Operation `json:"operations"`
	Clients    []APIClient `json:"clients,omitempty"`
	Prov       Provenance  `json:"provenance"`
}

// Operation is one method on one path of an API. ID is its operationId, the name a generated client
// gives the function that calls it, cited at its line.
type Operation struct {
	Method string     `json:"method"`
	Path   string     `json:"path"`
	ID     string     `json:"id,omitempty"`
	Prov   Provenance `json:"provenance,omitzero"`
}

// APIClient is code that calls an API: a package whose source is made of the API's paths, or a
// directory a generator command writes a client into.
type APIClient struct {
	App  string     `json:"app"` // the directory of the application or package that holds it
	Dir  string     `json:"dir"` // where the client's code is
	How  string     `json:"how"` // what shows it, in words
	Prov Provenance `json:"provenance"`
}

// Source is what archdoc read of one application's own code.
type Source struct {
	App  string `json:"app"`  // the application's directory, repository-relative
	Root string `json:"root"` // where its code starts — src/, its Python package, or the directory itself
	// Framework is what the application's manifest says it is built on: "Next.js", "SvelteKit".
	Framework string `json:"framework,omitempty"`
	// Module is a Go program's module path, as go.mod declares it: its packages are named by it.
	Module string `json:"module,omitempty"`
	// Loose is set for an application with no manifest: what starts it is read from its files.
	Loose bool `json:"loose,omitempty"`
	// Documents are the HTML pages found beside the code of an application with no manifest.
	Documents []Literal `json:"documents,omitempty"`
	// Files are in path order; tests, type declarations and other applications nested inside are
	// not read.
	Files []SourceFile `json:"files"`
	// Schemas are schema files read beside the code — a Prisma schema — whose models are tables.
	// They are not part of any component.
	Schemas []SourceFile `json:"schemas,omitempty"`
	// Settings are the configuration files beside the code that name where it connects — Spring's
	// application.properties, .NET's appsettings.json — read for their hosts only. They are not
	// part of any component either.
	Settings []SourceFile `json:"settings,omitempty"`
}

// SourceFile is one file and what it imports.
type SourceFile struct {
	Path     string   `json:"path"` // repository-relative
	Language string   `json:"language"`
	Lines    int      `json:"lines"`
	Imports  []Import `json:"imports,omitempty"`
	// Classes are the classes the file declares, with their decorators and what their constructor
	// takes — how NestJS says what a class is and what is injected into it. Functions decorated
	// at the top level (FastAPI's @router.get) are recorded as methods of a class with no name.
	Classes []Class `json:"classes,omitempty"`
	// Hosts are network locations the code names in a literal: a URL, or a host property's value.
	Hosts []HostRef `json:"hosts,omitempty"`
	// Env are the environment variables the code names in a literal it hands to a call or keeps as a
	// constant — os.Getenv("DATABASE_URL"), config.Must("MAIL_SMTP"), const keyVar = "ANTHROPIC_API_KEY"
	// — each once, at its first line. A name is only a candidate: it is read as a variable where some
	// configuration sets one by that name (F-62).
	Env []Literal `json:"env,omitempty"`
	// Calls are outbound HTTP calls whose target is computed at run time — kept, unresolved (D-6).
	Calls []Call `json:"calls,omitempty"`
	// Shown are the words it shows a person, where it is a page or a component: a title, a heading, a
	// button's or a label's text, an attribute a person reads; and the keys it asks a translation for —
	// $t('upload') — as "t:upload".
	Shown []Literal `json:"shown,omitempty"`
	// Requests are the requests it sends to a path — fetch('/api/albums'), a helper given { url: base +
	// '/assets' } — for the route of its own server each reaches (internal/code/requests.go).
	Requests []Request `json:"requests,omitempty"`
	// Prefix is a global route prefix the file sets — NestJS's app.setGlobalPrefix('api').
	Prefix *Literal `json:"prefix,omitempty"`
	// Constants are string enum members the file declares, by qualified name — RouteKey.Asset is
	// "assets" — so a decorator that names one can be resolved by name.
	Constants []Constant `json:"constants,omitempty"`
	// Routers are the FastAPI routers and applications the file creates — router = APIRouter(
	// prefix="/items") — and Includes what it includes into them: api_router.include_router(
	// items.router). Together they give a route its full path.
	Routers  []Router  `json:"routers,omitempty"`
	Includes []Include `json:"includes,omitempty"`
	// Exports are the names a module exports — a SvelteKit +server.ts's GET and POST.
	Exports []Literal `json:"exports,omitempty"`
	// Commands are the command-line commands a file declares with a builder: commander's
	// program.command('upload').description('…').
	Commands []Command `json:"commands,omitempty"`
	// Pages are the paths a file declares a page at by a call: TanStack Router's
	// createFileRoute("/_layout/items").
	Pages []Literal `json:"pages,omitempty"`
	// Partial is set when the parser recovered from something it could not read in the file;
	// what it did read is still reported, and the gap is coverage, not a guess.
	Partial bool `json:"partial,omitempty"`
	// Main is set where a Python file says it is run directly: if __name__ == "__main__".
	Main *Provenance `json:"main,omitempty"`
	// Registry is set where a file only lists what it imports: imports, and exports made of imported
	// names alone — NestJS's export const services = [AlbumService, …]. Such a file wires the program
	// together, so its imports are not one part using another.
	Registry *Provenance `json:"registry,omitempty"`
	// Handles are the routes a file registers by a call — Go's mux.HandleFunc("GET /runs/{id}", h),
	// chi's r.Get("/runs", h), gin's g.GET("/runs", h) — with the handler each names.
	Handles []Handle `json:"handles,omitempty"`
	// Jobs are the work a file takes from a queue: a River worker's Work method, for the job whose
	// Kind() names it.
	Jobs []Job `json:"jobs,omitempty"`
	// Funcs are a Go file's functions and methods, each with what it does in the order the code does
	// it: the functions of the program it calls, the tables its SQL names, the jobs it queues.
	Funcs []Func `json:"funcs,omitempty"`
}

// Func is one Go function or method of a program, or a function written in place inside one.
type Func struct {
	// Key is its package's directory and its name: "internal/store#Store.Finish", "cmd/api#run",
	// "cmd/api#run.func@150" for the function literal at line 150.
	Key     string     `json:"key"`
	Calls   []FuncCall `json:"calls,omitempty"`
	Queries []Query    `json:"queries,omitempty"`
	// Queues are the jobs it puts on a queue, by their kind: a River job's arguments made in place.
	Queues []Literal `json:"queues,omitempty"`
	// Doc is the first sentence of its doc comment: the code describing itself.
	Doc      string     `json:"doc,omitempty"`
	EndLine  int        `json:"end_line,omitempty"`
	Branches []Branch   `json:"branches,omitempty"`
	Exits    []Stop     `json:"exits,omitempty"`
	Prov     Provenance `json:"provenance"`
}

// Branch is a stretch of a function's code that runs only under a condition: the body of an if
// (When its condition), of an else (its condition negated), of a switch case, of a catch. From and
// To are its first and last positions, line and column.
type Branch struct {
	When string     `json:"when"`
	From Provenance `json:"from"`
	To   Provenance `json:"to"`
}

// Stop is where a function stops early: a throw anywhere in it, or a return before its end.
type Stop struct {
	Fails bool       `json:"fails,omitempty"`
	What  string     `json:"what"`
	Prov  Provenance `json:"provenance"`
}

// Within reports whether a position lies inside the branch.
func (b Branch) Within(p Provenance) bool {
	before := func(a, c Provenance) bool { return a.Line < c.Line || a.Line == c.Line && a.Column <= c.Column }
	return before(b.From, p) && before(p, b.To)
}

// WhenAt is the conditions a position is under, outermost first, joined with &&.
func WhenAt(bs []Branch, p Provenance) string {
	var conds []string
	for _, b := range bs {
		if b.Within(p) {
			conds = append(conds, b.When)
		}
	}
	if len(conds) > 1 {
		for i, c := range conds {
			if strings.Contains(c, " || ") {
				conds[i] = "(" + c + ")" // && binds tighter: an or joined to another stays whole
			}
		}
	}
	return strings.Join(conds, " && ")
}

// FuncCall is a call to a function or method of the program, tied by the types the code states:
// s.store.Finish(…) is Store.Finish, because s is a *Service whose store is a *store.Store.
type FuncCall struct {
	To   string     `json:"to"` // the callee's Key
	Prov Provenance `json:"provenance"`
}

// Handle is one route a file registers by a call, under the prefix of the group it is registered
// in, when the same function names one: chi's r.Route("/runs", …), gin's r.Group("/api").
type Handle struct {
	Method string `json:"method"` // "GET"; "ANY" when the pattern names no method
	Path   string `json:"path"`
	// Handler is where the work is, qualified by its package: "accounts.Service.emailAsk", or
	// "main.run.func" for a function written in place.
	Handler string `json:"handler"`
	// Summary is the first line of the handler's own doc comment, when it is found: the code
	// describing itself.
	Summary     string     `json:"summary,omitempty"`
	SummaryProv Provenance `json:"summary_provenance,omitzero"`
	Func        string     `json:"func,omitempty"` // the handler's Func key, when it is the program's
	Prov        Provenance `json:"provenance"`     // the line that registers it
}

// Job is one kind of work an application takes from a queue.
type Job struct {
	Name     string     `json:"name"`    // the job's kind: "build"
	Handler  string     `json:"handler"` // "build.Worker.Work"
	Func     string     `json:"func,omitempty"`
	NameProv Provenance `json:"name_provenance,omitzero"`
	// Schedule is when it runs by itself, where the program declares it periodic: "every hour".
	Schedule     string     `json:"schedule,omitempty"`
	ScheduleProv Provenance `json:"schedule_provenance,omitzero"`
	Prov         Provenance `json:"provenance"` // the handler
}

// Resolution is how an import was tied to what it names (vision D-4: the provenance of a link
// records how it was resolved, because a path and a convention are not equally strong evidence).
type Resolution string

const (
	// ByPath: a relative import, joined to the importing file's directory.
	ByPath Resolution = "path"
	// ByAlias: a path alias the application's configuration declares (tsconfig paths, baseUrl)
	// or its framework defines ($lib in SvelteKit).
	ByAlias Resolution = "alias"
	// ByModule: a Python absolute import, found as a module of the application's own package.
	ByModule Resolution = "module"
	// ByName: a type the file names, found by the name the application's code declares it under.
	// C# imports a namespace, not a file, so which file a class uses is read from the types it
	// mentions.
	ByName Resolution = "name"
	// ByPackage: not the application's own code — a dependency, the standard library, or a
	// framework's virtual module. Package names it.
	ByPackage Resolution = "package"
	// NoMatch: it looks like the application's own code and no file matches. Kept, so the gap
	// is visible rather than silently dropped (vision D-6).
	NoMatch Resolution = "unresolved"
)

// Class is a class a file declares.
type Class struct {
	Name string `json:"name"`
	// Interface is set on a Java or C# interface: what a class is given may be one, and the class
	// that implements it is where the work is.
	Interface  bool        `json:"interface,omitempty"`
	Extends    []string    `json:"extends,omitempty"` // the classes it extends, by name
	Decorators []Decorator `json:"decorators,omitempty"`
	// Options are a Python class's keyword arguments — SQLModel's table=True — as written.
	Options map[string]string `json:"options,omitempty"`
	// Fields are its declared fields: a TypeScript property with its decorators, a Python
	// annotated assignment with the call that defines it (SQLModel's Field, SQLAlchemy's Column).
	Fields []Field `json:"fields,omitempty"`
	// Injects are the types its constructor takes — in NestJS, what the container injects — and
	// Params the same parameters by name: this.albumRepository is an AlbumRepository.
	Injects []Literal  `json:"injects,omitempty"`
	Params  []Param    `json:"params,omitempty"`
	Methods []Method   `json:"methods,omitempty"`
	Prov    Provenance `json:"provenance"`
}

// Field is one declared field of a class. A Python field's defining call is recorded as its one
// decorator — Field(foreign_key="user.id") reads like @Column({ foreignKey: … }) — and Value is a
// plain literal it is assigned, as in __tablename__ = "users".
type Field struct {
	Name       string      `json:"name"`
	Type       string      `json:"type,omitempty"` // the annotation, as written
	Decorators []Decorator `json:"decorators,omitempty"`
	Value      string      `json:"value,omitempty"`
	Prov       Provenance  `json:"provenance"`
}

// Router is a router or an application a file creates, by the variable that holds it.
type Router struct {
	Var    string     `json:"var"`
	Kind   string     `json:"kind"` // "APIRouter", "FastAPI"
	Prefix string     `json:"prefix,omitempty"`
	Prov   Provenance `json:"provenance"`
}

// Include is one router included into another: parent.include_router(child, prefix=…). Prefix is
// the literal, or PrefixExpr the expression when it is not one; Condition is the test of an if the
// include sits in, when it does — a router included only in development.
type Include struct {
	Parent     string     `json:"parent"`
	Child      string     `json:"child"` // "items.router", "api_router"
	Prefix     string     `json:"prefix,omitempty"`
	PrefixExpr string     `json:"prefix_expr,omitempty"`
	Condition  string     `json:"condition,omitempty"`
	Prov       Provenance `json:"provenance"`
}

// Command is a command-line command declared by a call: its name, and the description the same
// chain of calls gives it.
type Command struct {
	Name        string     `json:"name"`
	Summary     string     `json:"summary,omitempty"`
	SummaryProv Provenance `json:"summary_provenance,omitzero"`
	Func        string     `json:"func,omitempty"` // Go: the function that runs it, as a Func key
	Prov        Provenance `json:"provenance"`
}

// Param is a constructor parameter: its name and its type.
type Param struct {
	Name string     `json:"name"`
	Type string     `json:"type"`
	Prov Provenance `json:"provenance"`
}

// Method is a method: its decorators — a route handler's, a job handler's — what it invokes on
// its own object, and the tables it queries. EndLine closes the span its calls are found in.
type Method struct {
	Name       string       `json:"name"`
	Decorators []Decorator  `json:"decorators,omitempty"`
	Invokes    []Invocation `json:"invokes,omitempty"`
	Queries    []Query      `json:"queries,omitempty"`
	// Named are the names its object literals carry — { name: JobName.AssetDelete, data } — the
	// way a job is put on a queue.
	Named   []Mention `json:"named,omitempty"`
	EndLine int       `json:"end_line,omitempty"`
	// Branches and Exits are its forks: where its code runs only under a condition, and where it
	// stops early (internal/model/flows.go reads them into a flow).
	Branches []Branch `json:"branches,omitempty"`
	Exits    []Stop   `json:"exits,omitempty"`
	// Sends is the HTTP method a request helper sends when it is not told: options.method || 'POST'.
	Sends string `json:"sends,omitempty"`
	// Doc is the code describing itself: the first line of a Python function's docstring, the first
	// sentence of a TypeScript method's doc comment.
	Doc     string     `json:"doc,omitempty"`
	DocProv Provenance `json:"doc_provenance,omitzero"`
	Prov    Provenance `json:"provenance"`
}

// Invocation is a call a method makes on its own object: this.albumRepository.getAll(…) is Object
// albumRepository and Method getAll; this.requireAccess(…) has no Object.
type Invocation struct {
	Object string `json:"object,omitempty"`
	Method string `json:"method"`
	// Args are the string literals its first argument can be: emit('AlbumInvite', …) names one
	// event, emit(force ? 'AssetDeleteAll' : 'AssetTrashAll', …) either of two.
	Args []string `json:"args,omitempty"`
	// Self is set in Python on a call through the object itself — self.save(), self.repo.get() —
	// where a call on any other name is a module's function or a local's method. Type is the class
	// the code says that local is: a parameter's annotation, or the class it was built from.
	Self bool   `json:"self,omitempty"`
	Type string `json:"type,omitempty"`
	// Free is set on a plain function call in TypeScript — searchAssetBuilder(…), not this.x.y(…):
	// the function is the file's own, or one it imports.
	Free bool       `json:"free,omitempty"`
	Prov Provenance `json:"provenance"`
}

// Mention is a name an object literal carries: a literal, or an expression as written. Case is the
// labels of the switch case it is written in, as written — case JobName.SidecarCheck: — with those of
// the empty cases that fall into it.
type Mention struct {
	Value string     `json:"value,omitempty"`
	Expr  string     `json:"expr,omitempty"`
	Case  []string   `json:"case,omitempty"`
	Prov  Provenance `json:"provenance"`
}

// Query is a table a method's query builder names: .selectFrom('album') reads album.
type Query struct {
	Table string     `json:"table"`
	Op    string     `json:"op"` // "reads", "writes", "updates", "deletes"
	Prov  Provenance `json:"provenance"`
}

// Decorator is one decorator as written: @Get(':id') is Get with argument ":id". Summary is a
// `summary:` the decorator's options state — Swagger's @ApiOperation, or a project's own — which
// is the code describing itself, cited, not interpretation.
type Decorator struct {
	Name    string `json:"name"`          // "Get", "Controller", "router.get"
	Arg     string `json:"arg,omitempty"` // the first argument, when it is a string literal
	HasArg  bool   `json:"has_arg,omitempty"`
	ArgExpr string `json:"arg_expr,omitempty"` // the first argument as written, when it is not
	// Target is the class a first argument like () => AssetTable names — a relation's other end.
	Target string `json:"target,omitempty"`
	// Options are the literal values of its options object or keyword arguments, as written:
	// { nullable: true, type: 'text' }, foreign_key="user.id".
	Options map[string]string `json:"options,omitempty"`
	// Exprs are the options whose value is not a literal, as written: { name: JobName.AssetDelete }.
	Exprs       map[string]string `json:"exprs,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	SummaryProv Provenance        `json:"summary_provenance,omitzero"`
	Prov        Provenance        `json:"provenance"`
}

// Constant is a named string value: an enum member.
type Constant struct {
	Name  string     `json:"name"` // "RouteKey.Asset"
	Value string     `json:"value"`
	Prov  Provenance `json:"provenance"`
}

// Literal is a value as written, at its line.
type Literal struct {
	Value string     `json:"value"`
	Prov  Provenance `json:"provenance"`
}

// HostRef is a network location the code names: "http://immich-machine-learning:3003", or the
// 'redis' in `host: env.REDIS_HOSTNAME || 'redis'`.
type HostRef struct {
	Host   string `json:"host"`
	Port   string `json:"port,omitempty"`
	Scheme string `json:"scheme,omitempty"`
	Value  string `json:"value"`            // the literal
	Called bool   `json:"called,omitempty"` // the literal is the target of an HTTP call itself
	// Key is the property the literal is the value of, when it is one: the url in
	// versionCheck: { url: 'https://…' }. A URL a configuration key holds is an endpoint the code
	// is set up to reach; a URL in a sentence or a link is not.
	Key string `json:"key,omitempty"`
	// Built is set when the literal is only the start of a string the code completes —
	// `https://github.com/…/${version}` — which is a link being made, not an endpoint configured.
	Built bool `json:"built,omitempty"`
	// Row is set when the literal is a field of one record among many alike — the url of each
	// company in a list of survey participants. That is data the code holds, not a setting.
	Row  bool       `json:"row,omitempty"`
	Prov Provenance `json:"provenance"`
}

// Call is an outbound HTTP call — fetch, axios, requests — whose target is an expression, not a
// literal: "calls something at new URL('predict', url)".
type Call struct {
	Callee string     `json:"callee"` // "fetch", "axios.post", "requests.get"
	Target string     `json:"target"` // the expression, as written, shortened
	Prov   Provenance `json:"provenance"`
}

// Request is a request a call sends to a path: the path as the code writes it, a value computed in it
// a parameter ({}); the method when the call says it.
type Request struct {
	Callee string     `json:"callee"` // "fetch", "uploadRequest"
	Path   string     `json:"path"`   // "/assets", "/albums/{}"
	Method string     `json:"method,omitempty"`
	Prov   Provenance `json:"provenance"`
}

// Import is one thing a file imports, at the line that imports it.
type Import struct {
	Spec    string `json:"spec"`              // as written: "./album.service", "src/utils/misc", ".core"
	Target  string `json:"target,omitempty"`  // the repository file it resolves to
	Package string `json:"package,omitempty"` // for ByPackage: "@nestjs/common", "fastapi"
	// Names are what a TypeScript import brings in, as the module exports them: import { getAllAlbums }
	// from '@immich/sdk'. A type-only name runs nothing and is left out.
	Names []string   `json:"names,omitempty"`
	How   Resolution `json:"how"`
	Prov  Provenance `json:"provenance"`
}

// AppRole is what a manifest's package is, judged from what it depends on and declares.
type AppRole string

const (
	// RoleService is a server: a web framework, a worker. A C4 container.
	RoleService AppRole = "service"
	// RoleWeb is a front end served to a browser. A C4 container.
	RoleWeb AppRole = "web"
	// RoleMobile is an app installed on a phone. A C4 container.
	RoleMobile AppRole = "mobile"
	// RoleCLI is a command-line tool the repository ships. A C4 container.
	RoleCLI AppRole = "cli"
	// RoleLibrary is code other parts import; it runs inside them, not on its own.
	RoleLibrary AppRole = "library"
	// RoleTest is a test suite — end-to-end tests and their helpers.
	RoleTest AppRole = "test"
	// RoleDocs is a documentation site: about the system, not part of it.
	RoleDocs AppRole = "docs"
	// RoleExample is a sample of how to use the system — an app under examples/ — not part of it.
	RoleExample AppRole = "example"
	// RoleWorkspace is a monorepo root that only gathers other packages.
	RoleWorkspace AppRole = "workspace"
	// RoleTooling is anything else: scripts, configuration, build helpers.
	RoleTooling AppRole = "tooling"
)

// Container reports whether an application of this role runs as a part of the system — a C4
// container — rather than something about it or inside it.
func (r AppRole) Container() bool {
	return r == RoleService || r == RoleWeb || r == RoleMobile || r == RoleCLI
}

// App is one manifest and what it says about the package it describes.
type App struct {
	Name string `json:"name"` // the manifest's package name, or its directory's
	Dir  string `json:"dir"`  // repository-relative; "." for the root
	// Package is what the manifest names the package for others to require — package.json's name,
	// go.mod's module path, pyproject's or pubspec's name — exactly, at Prov's line. Empty when the
	// manifest names none. It is how another repository's requirement finds this one (§4.6).
	Package string `json:"package,omitempty"`
	// Description is what the manifest says the package is for — package.json's description,
	// pyproject's, pubspec's — at its line. The repository's own words, so proven.
	Description string     `json:"description,omitempty"`
	DescProv    Provenance `json:"description_provenance,omitzero"`
	Manifest    string     `json:"manifest"` // repository-relative
	Language    string     `json:"language,omitempty"`
	// Framework is what the role was judged from — NestJS, SvelteKit, FastAPI, Flutter — and
	// FrameworkProv is the line in the manifest that names it.
	Framework     string     `json:"framework,omitempty"`
	FrameworkProv Provenance `json:"framework_provenance,omitzero"`
	Role          AppRole    `json:"role"`
	Why           string     `json:"why"` // the role, in words: what decided it
	// Native is code that runs — a phone app's Android side — in a language archdoc does not read:
	// not a library, and not left out by design, but not read.
	Native bool       `json:"native,omitempty"`
	Prov   Provenance `json:"provenance"`
	// Deployed names the Compose service that runs this application, when some Compose file in
	// the repository builds that service from this application's directory; the build line is the
	// evidence. Without it, the application is a container of its own.
	Deployed *Deployment `json:"deployed,omitempty"`

	// Serve is its development server, where its own configuration states one (F-63).
	Serve *DevServer `json:"serve,omitempty"`
	// Loose is set when no manifest describes the application: a folder of scripts, a page and its
	// script. The files themselves are the evidence, and Manifest names the one that says most.
	Loose bool `json:"loose,omitempty"`
	// Exports is set when the manifest offers code to other packages: main, module, exports, types.
	Exports bool `json:"exports,omitempty"`
	// Requires are the packages the manifest depends on, each at its line.
	Requires []Requirement `json:"requires,omitempty"`
}

// Requirement is one dependency a manifest declares.
type Requirement struct {
	Name    string     `json:"name"`
	Version string     `json:"version,omitempty"`
	Dev     bool       `json:"dev,omitempty"` // a development dependency: build, test, lint
	Prov    Provenance `json:"provenance"`
}

// Deployment ties an application to the Compose service that runs it.
type Deployment struct {
	Service string     `json:"service"`
	Prov    Provenance `json:"provenance"`
	// ByName is set when no build line ties them and the match is an exact, unique name. The
	// provenance then cites the service and says so.
	ByName bool `json:"by_name,omitempty"`
}

// EnvSource is the dotenv file interpolation read, and whether it is a sample.
type EnvSource struct {
	File   string `json:"file"`
	Sample bool   `json:"sample"`
}

// Candidate is a file discovery looked at, and what it decided about it.
type Candidate struct {
	File   string `json:"file"`
	Reason string `json:"reason"` // why it was chosen, or why it was not
	Chosen bool   `json:"chosen"`
}

// Progress is what a run is doing, in words, and what it has found so far — what the Generating
// screen says while a repository is read (platform-surface §5.2, 6.17): "reading NestJS in server",
// after "9 applications found" and "212 files read".
type Progress struct {
	Doing string   `json:"doing"`
	Found []string `json:"found,omitempty"`
}

// Unread is one folder of code archdoc did not read, and why (What archdoc couldn't read).
type Unread struct {
	Folder   string     `json:"folder"` // repository-relative; "." for the repository's top
	Kind     UnreadKind `json:"kind"`
	Language string     `json:"language"` // as people name it: Kotlin, shell scripts, Terraform
	Files    int        `json:"files"`
	Examples []string   `json:"examples,omitempty"` // up to three of its files, in path order
	Why      string     `json:"why"`                // in words
}

// UnreadKind is why a folder of code was not read: two kinds are the edge of the map — a language
// archdoc does not read, code outside every application it reads — and the rest were left out by
// design.
type UnreadKind string

const (
	// UnreadLanguage is code in a language archdoc does not read: Kotlin, Swift, Terraform, shell.
	UnreadLanguage UnreadKind = "language"
	// UnreadOutside is code in a language archdoc reads, outside every application it reads.
	UnreadOutside UnreadKind = "outside"
	// UnreadTests are tests: they import what they test, and would describe the test suite.
	UnreadTests UnreadKind = "tests"
	// UnreadConfig is tools' configuration: eslint.config.mjs, vite.config.ts.
	UnreadConfig UnreadKind = "configuration"
	// UnreadServed is what a framework copies to the browser as it is: public/, static/.
	UnreadServed UnreadKind = "served"
	// UnreadGenerated is a copy a tool made: minified files, type declarations.
	UnreadGenerated UnreadKind = "generated"
	// UnreadPassed is code of a package archdoc judged no running part of the system — a library,
	// a documentation site, an example — its Why says which.
	UnreadPassed UnreadKind = "passed"
)

// Missed reports whether a kind is the edge of the map rather than left out by design.
func (k UnreadKind) Missed() bool { return k == UnreadLanguage || k == UnreadOutside }
