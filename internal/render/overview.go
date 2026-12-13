package render

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/goccy/go-graphviz"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The overview: one compact picture of the whole system — where each part runs, what it talks to,
// and over which protocol and port. Not a C4 diagram: C4 draws one level at a time and keeps to its
// notation; the overview draws every part at once, laid out by where it runs. Its zones are facts:
// the Compose file a service is declared in, a network with no way out (internal: true), the Dev
// Container a program is run in, the machine a command runs on. Outside services stand at the edge,
// one box per provider, and providers of one kind share a box. Each box carries its technology's
// logo, its name, what it runs and the host and port it is reached on; each arrow carries the
// protocol and port, nothing else — what it does is the C4 diagrams' to say.
//
// archdoc places every box itself, zone by zone, callers above what they call; Graphviz only routes
// the arrows between the boxes it is given, at right angles.

// OverviewName names the overview view.
const OverviewName = "overview"

// mark is one vendor's logo (marks.go).
type mark struct {
	title, hex, path string
}

// OverviewBox is one box of the overview.
type OverviewBox struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Tech  string    `json:"tech,omitempty"`
	Host  string    `json:"host,omitempty"`
	Style string    `json:"style"`           // person, container, store, proxy, external
	Marks []string  `json:"marks,omitempty"` // Simple Icons slugs, at most three
	Tag   string    `json:"tag,omitempty"`   // a person's word for it, from rules.yaml: "optional"
	Zone  string    `json:"zone,omitempty"`
	Rect  core.Rect `json:"rect"`
}

// OverviewZone is one zone: where the boxes inside it run.
type OverviewZone struct {
	ID     string    `json:"id"`
	Label  string    `json:"label"`
	Note   string    `json:"note,omitempty"`
	Kind   string    `json:"kind"` // compose, closed, machine
	Parent string    `json:"parent,omitempty"`
	Rect   core.Rect `json:"rect"`
}

// OverviewArrow is one arrow: its route, and the chip that says how it travels.
type OverviewArrow struct {
	From   string       `json:"from"`
	To     string       `json:"to"`
	Chip   string       `json:"chip,omitempty"`
	Points []core.Point `json:"points"`
	ChipAt core.Point   `json:"chip_at"`
}

// OverviewDrawing is the overview laid out: everything a renderer needs, in points.
type OverviewDrawing struct {
	Width  float64         `json:"width"`
	Height float64         `json:"height"`
	Zones  []OverviewZone  `json:"zones"`
	Boxes  []OverviewBox   `json:"boxes"`
	Arrows []OverviewArrow `json:"arrows"`
	// More is how many outside services are not drawn — past the MainExternals the most arrows reach —
	// and MoreAt where the drawing says so.
	More   int        `json:"more,omitempty"`
	MoreAt core.Point `json:"more_at,omitzero"`
}

// Geometry, in points.
const (
	ovBoxW     = 236.0
	ovBoxH     = 76.0
	ovOutW     = 300.0 // an outside box: hosts are long
	ovPersonW  = 200.0
	ovPersonH  = 52.0
	ovColGap   = 104.0 // room for a chip between two columns
	ovRowGap   = 72.0
	ovPad      = 20.0
	ovHead     = 40.0 // a zone's title band
	ovZoneGap  = 120.0
	ovOutGap   = 150.0
	ovMaxRows  = 3
	ovMarkSize = 18.0
)

// toolDirs are where a repository keeps what is not part of the system it runs: its documents and
// experiments, examples, tests and scripts. An application found there is a tool, and the overview
// leaves it out — the C4 diagrams still draw it.
var toolDirs = map[string]bool{"docs": true, "doc": true, "examples": true, "example": true, "test": true,
	"tests": true, "e2e": true, "scripts": true, "tools": true, "hack": true, "bench": true, "benchmarks": true}

func isTool(n core.Node) bool {
	if n.Dir == "" || n.Dir == "." || !strings.HasPrefix(n.ID, "app:") {
		return false
	}
	first, _, _ := strings.Cut(n.Dir, "/")
	return toolDirs[first]
}

// HasOverview reports whether the model has an overview: something that runs.
func HasOverview(m core.Model) bool {
	for _, n := range m.Nodes {
		if n.Kind.Container() && !isTool(n) {
			return true
		}
	}
	return false
}

// A provider is who runs an outside service, by the hosts it answers on or the name a catalog gives
// it; a family is the kind of service several providers offer, which shares one box.
type provider struct {
	key, title, slug, family string
	domains                  []string // a host is the provider's when it is one of these or under one
	names                    []string // the catalog's names for it
}

var providers = []provider{
	{"github", "GitHub", "github", "git", []string{"github.com", "githubusercontent.com", "ghcr.io"}, nil},
	{"gitlab", "GitLab", "gitlab", "git", []string{"gitlab.com"}, nil},
	{"bitbucket", "Bitbucket", "bitbucket", "git", []string{"bitbucket.org"}, nil},
	{"anthropic", "Anthropic", "claude", "ai", []string{"api.anthropic.com", "anthropic.com"}, []string{"Anthropic API"}},
	{"openai", "OpenAI", "openai", "ai", []string{"api.openai.com", "openai.com"}, []string{"OpenAI API", "Azure OpenAI"}},
	{"gemini", "Gemini", "googlegemini", "ai", []string{"generativelanguage.googleapis.com"}, []string{"Gemini API"}},
	{"deepseek", "DeepSeek", "", "ai", []string{"api.deepseek.com", "deepseek.com"}, []string{"DeepSeek API"}},
	{"xai", "xAI", "", "ai", []string{"api.x.ai", "x.ai"}, []string{"xAI API"}},
	{"mistral", "Mistral", "", "ai", []string{"api.mistral.ai", "mistral.ai"}, []string{"Mistral API"}},
	{"groq", "Groq", "", "ai", []string{"api.groq.com", "groq.com"}, []string{"Groq API"}},
	{"ollama", "Ollama", "ollama", "ai", nil, []string{"Ollama"}},
	{"huggingface", "Hugging Face", "", "ai", []string{"huggingface.co"}, []string{"Hugging Face Hub"}},
	{"smtp", "SMTP server", "", "email", nil, []string{"Email server (SMTP)"}},
	{"sendgrid", "SendGrid", "", "email", []string{"sendgrid.com", "sendgrid.net"}, []string{"SendGrid"}},
	{"resend", "Resend", "resend", "email", []string{"resend.com"}, []string{"Resend"}},
	{"postmark", "Postmark", "", "email", []string{"postmarkapp.com"}, []string{"Postmark"}},
	{"mailgun", "Mailgun", "mailgun", "email", []string{"mailgun.net"}, []string{"Mailgun"}},
	{"stripe", "Stripe", "stripe", "", []string{"stripe.com"}, []string{"Stripe"}},
	{"sentry", "Sentry", "sentry", "", []string{"sentry.io"}, []string{"Sentry"}},
	{"slack", "Slack", "slack", "", []string{"slack.com"}, []string{"Slack"}},
	{"twilio", "Twilio", "twilio", "", []string{"twilio.com"}, []string{"Twilio"}},
	{"firebase", "Firebase", "firebase", "", []string{"firebaseio.com", "firebase.google.com"}, []string{"Firebase"}},
	{"supabase", "Supabase", "supabase", "", []string{"supabase.co", "supabase.com"}, []string{"Supabase"}},
	{"auth0", "Auth0", "auth0", "", []string{"auth0.com"}, []string{"Auth0"}},
	{"algolia", "Algolia", "algolia", "", []string{"algolia.net", "algolia.com"}, []string{"Algolia"}},
	{"cloudinary", "Cloudinary", "cloudinary", "", []string{"cloudinary.com"}, []string{"Cloudinary"}},
}

var families = map[string]string{"git": "Git", "ai": "AI models", "email": "Email"}

// providerOf is the provider an outside node is, or a provider of its own: the host's domain.
func providerOf(n core.Node) provider {
	if !strings.HasPrefix(n.ID, "ext:") || n.NameProv.Origin == core.Rules {
		// A part the repository runs that a person says is outside — rules.yaml's kind: external —
		// or an outside service a person named, is its own provider, by its own name.
		return provider{key: n.ID, title: n.Name}
	}
	host := strings.TrimPrefix(n.ID, "ext:")
	for _, p := range providers {
		for _, name := range p.names {
			if n.Name == name {
				return p
			}
		}
		for _, d := range p.domains {
			if host == d || strings.HasSuffix(host, "."+d) {
				return p
			}
		}
	}
	if n.NameProv.Origin == core.Catalog {
		return provider{key: n.ID, title: n.Name}
	}
	// A host nobody catalogued is its own provider, by its domain: api.example.com and example.com
	// are one company's.
	labels := strings.Split(host, ".")
	domain := host
	if len(labels) > 2 {
		domain = strings.Join(labels[len(labels)-2:], ".")
	}
	return provider{key: "domain:" + domain, title: domain, domains: []string{domain}}
}

// techMarks are the logos a technology's words name, by Simple Icons' slug.
var techMarks = map[string]string{
	"go": "go", "react": "react", "typescript": "typescript", "javascript": "javascript", "node.js": "nodedotjs",
	"python": "python", "java": "openjdk", ".net": "dotnet", "c#": "dotnet", "svelte": "svelte", "sveltekit": "svelte",
	"vue": "vuedotjs", "angular": "angular", "next.js": "nextdotjs", "nestjs": "nestjs", "fastapi": "fastapi",
	"django": "django", "flask": "flask", "spring": "spring", "rails": "rubyonrails", "php": "php", "laravel": "laravel",
	"rust": "rust", "kotlin": "kotlin", "swift": "swift", "flutter": "flutter", "dart": "dart", "vite": "vite",
	"postgresql": "postgresql", "mysql": "mysql", "mariadb": "mariadb", "sqlite": "sqlite", "redis": "redis",
	"mongodb": "mongodb", "elasticsearch": "elasticsearch", "opensearch": "opensearch", "meilisearch": "meilisearch",
	"clickhouse": "clickhouse", "minio": "minio", "rabbitmq": "rabbitmq", "kafka": "apachekafka", "nats": "natsdotio",
	"nginx": "nginx", "traefik": "traefikproxy", "caddy": "caddy", "envoy": "envoyproxy", "kong": "kong",
	"etcd": "etcd", "cockroachdb": "cockroachlabs", "express": "express", "hono": "hono", "deno": "deno", "bun": "bun",
	"electron": "electron", "tauri": "tauri", "expo": "expo", "graphql": "graphql", "prisma": "prisma",
}

// marksOf are the logos for a technology, in the order its words name them, at most two: a framework
// and its language.
func marksOf(tech string) []string {
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(tech, "·") {
		word, _, _ := strings.Cut(strings.TrimSpace(part), " ")
		slug := techMarks[strings.ToLower(word)]
		if slug == "" || seen[slug] || marks[slug].path == "" {
			continue
		}
		seen[slug] = true
		out = append(out, slug)
		if len(out) == 2 {
			break
		}
	}
	return out
}

// chipOf is how an arrow travels, as its chip says it: the protocol a reader knows it by and the
// port. A database's own wire protocol is TCP to most readers.
func chipOf(e core.Edge, to core.Node) string {
	scheme := strings.ToLower(e.Technology)
	if (scheme == "http" || scheme == "https") && objectStore(to.Technology) {
		scheme = "s3" // what an object store is spoken to in: its S3 API, over HTTP
	}
	switch scheme {
	case "postgres", "postgresql", "mysql", "mariadb", "redis", "rediss", "mongodb", "amqp", "amqps", "nats", "kafka":
		scheme = "TCP"
	case "":
	default:
		scheme = strings.ToUpper(scheme)
	}
	if e.Port > 0 {
		return strings.TrimSpace(scheme + " :" + strconv.Itoa(e.Port))
	}
	return scheme
}

// objectStore reports a technology that is an object store, spoken to through the S3 API.
func objectStore(tech string) bool {
	word, _, _ := strings.Cut(strings.ToLower(tech), " ")
	return word == "minio" || word == "seaweedfs" || word == "ceph" || word == "garage" || word == "s3"
}

// overviewModel is what the overview draws, before it is placed: its boxes, their zones and the arrows.
type overviewModel struct {
	boxes  map[string]*OverviewBox
	order  []string // box IDs in model order
	arrows []OverviewArrow
	zoneOf map[string]string // box → compose, closed, straddle, machine, outside, person
	closed []string          // the internal networks, for the closed zone's note
	more   int               // outside services past MainExternals, not drawn
	repoOf map[string]string // in a system: box → the repository it is in; outside services and people are shared
}

// overviewPart is one repository's place in a drawing: its name, where its Compose file is, and its
// networks with no way out. A single repository's overview is one part with no name.
type overviewPart struct {
	name, source string
	closed       []string
}

func buildOverview(m core.Model) overviewModel {
	om := overviewModel{boxes: map[string]*OverviewBox{}, zoneOf: map[string]string{}}
	internal := map[string]bool{}
	for _, n := range m.Networks {
		if n.Internal {
			internal[n.Name] = true
			om.closed = append(om.closed, n.Name)
		}
	}
	runs := composeFile(m.Source)

	keep := map[string]string{} // a model node → the box it is drawn in
	group := map[string]provider{}
	outside := map[string][]string{} // a provider's key → its hosts
	for _, n := range m.Nodes {
		switch {
		case n.Kind == core.External:
			p := providerOf(n)
			group[n.ID] = p
			if strings.HasPrefix(n.ID, "ext:") && n.NameProv.Origin != core.Catalog {
				outside[p.key] = append(outside[p.key], strings.TrimPrefix(n.ID, "ext:"))
			}
		case n.Kind == core.Actor, n.Kind == core.Proxy, n.Kind.Container() && !isTool(n):
			keep[n.ID] = n.ID
		}
	}

	// Outside nodes reached by something drawn: one box per provider, one per family when a family has
	// two or more.
	reached := map[string]bool{} // what something drawn reaches, or what reaches something drawn: a CI that publishes in
	for _, e := range m.Edges {
		if _, ok := keep[e.From]; ok && e.Traffic {
			reached[e.To] = true
		}
		if _, ok := keep[e.To]; ok && e.Traffic {
			reached[e.From] = true
		}
	}
	byFamily := map[string]map[string]provider{}
	for id, p := range group {
		if !reached[id] {
			continue
		}
		if byFamily[p.family] == nil {
			byFamily[p.family] = map[string]provider{}
		}
		byFamily[p.family][p.key] = p
	}
	for id, p := range group {
		if !reached[id] {
			continue
		}
		box := "out:" + p.key
		if p.family != "" && len(byFamily[p.family]) > 1 {
			box = "out:" + p.family
		}
		keep[id] = box
	}

	nodeByID := map[string]core.Node{}
	for _, n := range m.Nodes {
		nodeByID[n.ID] = n
	}

	// A part with no arrow at all, beside parts that have them, says nothing of how the system works:
	// a test double, a seed command left unwired. The C4 diagrams still draw it.
	wired := map[string]bool{}
	for _, e := range m.Edges {
		if e.Traffic {
			wired[e.From], wired[e.To] = true, true
		}
	}
	if len(wired) >= 3 {
		for _, n := range m.Nodes {
			if n.Kind.Container() && !wired[n.ID] {
				delete(keep, n.ID)
			}
		}
	}

	// The boxes, in model order.
	for _, n := range m.Nodes {
		box, ok := keep[n.ID]
		if !ok || om.boxes[box] != nil {
			continue
		}
		name := n.Name
		if scope, rest, ok := strings.Cut(name, "/"); ok && strings.HasPrefix(scope, "@") {
			name = rest // @acme/web is the web package of acme's: web
		}
		b := &OverviewBox{ID: box, Name: name, Tech: n.Technology}
		switch {
		case n.Kind == core.Actor:
			b.Style = "person"
			om.zoneOf[box] = "person"
		case n.Kind == core.External:
			b.Style = "external"
			om.zoneOf[box] = "outside"
			p := group[n.ID]
			members := []provider{p}
			if fam := strings.TrimPrefix(box, "out:"); families[fam] != "" && fam == p.family {
				b.Name = families[fam]
				members = nil
				for _, k := range sortedProviderKeys(byFamily[fam]) {
					members = append(members, byFamily[fam][k])
				}
			} else {
				b.Name = p.title
			}
			var titles, hosts []string
			for _, mp := range members {
				titles = append(titles, mp.title)
				if mp.slug != "" && len(b.Marks) < 3 {
					b.Marks = append(b.Marks, mp.slug)
				}
				h := hostsOf(outside[mp.key], mp)
				if len(members) > 1 && len(h) > 1 {
					h = h[:1] // a family's box names each provider once
				}
				hosts = append(hosts, h...)
			}
			if len(members) > 1 {
				b.Tech = strings.Join(titles, " · ")
			} else {
				b.Tech = ""
			}
			b.Host = strings.Join(hosts, " · ")
		default:
			b.Style = "container"
			if n.Kind == core.Datastore || n.Kind == core.Queue {
				b.Style = "store"
			}
			if n.Kind == core.Proxy {
				b.Style = "proxy"
			}
			b.Marks = marksOf(n.Technology)
			om.zoneOf[box] = zoneFor(n, runs && n.Prov.File == m.Source, internal)
		}
		om.boxes[box] = b
		om.order = append(om.order, box)
	}

	// A person's tag, from any of the nodes a box draws.
	for _, n := range m.Nodes {
		if b := om.boxes[keep[n.ID]]; b != nil && b.Tag == "" && n.Tag != "" {
			b.Tag = n.Tag
		}
	}

	// The arrows: what travels, between the boxes drawn. A call through a proxy is drawn through it.
	type key struct{ from, to string }
	chips := map[key][]string{}
	var keys []key
	add := func(from, to string, e core.Edge) {
		if from == "" || to == "" || from == to {
			return
		}
		k := key{from, to}
		if _, seen := chips[k]; !seen {
			keys = append(keys, k)
			chips[k] = nil
		}
		if c := chipOf(e, nodeByID[e.To]); c != "" && !contains(chips[k], c) {
			chips[k] = append(chips[k], c)
		}
	}
	for _, e := range m.Edges {
		if !e.Traffic {
			continue
		}
		from, to := keep[e.From], keep[e.To]
		if via := keep[e.Via]; e.Via != "" && via != "" {
			add(via, to, e)
			continue
		}
		add(from, to, e)
	}
	for _, k := range keys {
		c := chips[k]
		sort.Strings(c)
		if len(c) > 2 {
			c = c[:2]
		}
		om.arrows = append(om.arrows, OverviewArrow{From: k.from, To: k.to, Chip: strings.Join(c, " · ")})
	}

	// Past MainExternals outside services, the overview draws the ones the most arrows reach, as the
	// C4 diagrams do, and says how many more there are: a column of fifty is no overview.
	var out []string
	reach := map[string]int{}
	for _, id := range om.order {
		if om.zoneOf[id] == "outside" {
			out = append(out, id)
		}
	}
	for _, a := range om.arrows {
		reach[a.To]++
	}
	if len(out) > MainExternals {
		sort.SliceStable(out, func(i, j int) bool { return reach[out[i]] > reach[out[j]] })
		dropped := map[string]bool{}
		for _, id := range out[MainExternals:] {
			dropped[id] = true
		}
		om.more = len(dropped)
		var order []string
		for _, id := range om.order {
			if dropped[id] {
				delete(om.boxes, id)
				continue
			}
			order = append(order, id)
		}
		om.order = order
		var arrows []OverviewArrow
		for _, a := range om.arrows {
			if !dropped[a.To] && !dropped[a.From] {
				arrows = append(arrows, a)
			}
		}
		om.arrows = arrows
	}

	// Each box's host line: the name others reach it by and the port, the one most arrows into it use.
	for _, id := range om.order {
		b := om.boxes[id]
		declaredOut := b.Style == "external" && (strings.HasPrefix(id, "out:svc:") || strings.HasPrefix(id, "out:app:"))
		if (b.Style == "external" && !declaredOut) || b.Style == "person" {
			continue
		}
		node := id // the model node the box draws
		if declaredOut {
			node = strings.TrimPrefix(id, "out:")
		}
		ports := map[int]int{}
		for _, e := range m.Edges {
			if keep[e.To] == id && e.Port > 0 && e.Traffic {
				ports[e.Port]++
			}
		}
		best, most := 0, 0
		for p, c := range ports {
			if c > most || c == most && p < best {
				best, most = p, c
			}
		}
		// The host is the name others reach it by: the Compose service's own key, whatever a rule
		// renamed it for a reader.
		host, isService := strings.CutPrefix(node, "svc:")
		switch {
		case isService && best > 0:
			b.Host = host + ":" + strconv.Itoa(best)
		case isService:
			b.Host = host
		case best > 0:
			b.Host = ":" + strconv.Itoa(best)
		}
	}
	return om
}

// zoneFor is where a part runs: a network with no way out when every network it is on is one, across
// that network's border when it is a proxy on one and on another, in the Compose project when the
// Compose file declares it or it runs on a network of it, and on this machine otherwise.
func zoneFor(n core.Node, declared bool, internal map[string]bool) string {
	closedOnly, onClosed := len(n.Networks) > 0, false
	for _, net := range n.Networks {
		if internal[net] {
			onClosed = true
		} else {
			closedOnly = false
		}
	}
	switch {
	case onClosed && closedOnly:
		return "closed"
	case onClosed && n.Kind == core.Proxy:
		return "straddle"
	case declared || len(n.Networks) > 0:
		return "compose"
	case n.Role == string(core.RoleWeb):
		return "browser" // a front end runs where it is opened
	case n.Role == string(core.RoleMobile):
		return "phone"
	}
	return "machine"
}

// clientZones are the places a part runs that no Compose file or Dev Container states, as its role
// says: in the browser, on a phone, on the machine it is run on. Stacked in one column, in this order.
var clientZones = []struct{ id, label, glyph string }{
	{"browser", "In the browser", "browser"},
	{"phone", "On a phone", "phone"},
	{"machine", "On this machine", "machine"},
}

// hostsOf are the hosts an outside box names: what the repository names, or failing that its domain.
func hostsOf(hosts []string, p provider) []string {
	if len(hosts) == 0 {
		return append([]string(nil), p.domains[:min(1, len(p.domains))]...)
	}
	sort.Strings(hosts)
	// The shortest first: github.com before api.github.com.
	sort.SliceStable(hosts, func(i, j int) bool { return len(hosts[i]) < len(hosts[j]) })
	if len(hosts) > 2 {
		hosts = hosts[:2]
	}
	return hosts
}

func sortedProviderKeys(m map[string]provider) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	// In the catalog's order: GitHub before GitLab before Bitbucket.
	rank := map[string]int{}
	for i, p := range providers {
		rank[p.key] = i + 1
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := rank[out[i]], rank[out[j]]
		if ri == 0 {
			ri = len(providers) + 1
		}
		if rj == 0 {
			rj = len(providers) + 1
		}
		if ri != rj {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// grid places a zone's boxes in columns, callers left of what they call: each box a column right of the
// furthest of those that call it, a column wrapped when it holds more than rows. Each box then takes
// the row of what calls it where that row is free, so an arrow runs straight where it can.
func grid(ids []string, arrows []OverviewArrow, rows int) map[string][2]int {
	in := map[string]bool{}
	for _, id := range ids {
		in[id] = true
	}
	callers, callees := map[string][]string{}, map[string][]string{}
	for _, a := range arrows {
		if in[a.From] && in[a.To] {
			callers[a.To] = append(callers[a.To], a.From)
			callees[a.From] = append(callees[a.From], a.To)
		}
	}
	rank := map[string]int{}
	var depth func(id string, seen map[string]bool) int
	depth = func(id string, seen map[string]bool) int {
		if r, ok := rank[id]; ok {
			return r
		}
		if seen[id] {
			return 0 // a cycle: the arrow back is drawn leftward
		}
		seen[id] = true
		r := 0
		for _, c := range callers[id] {
			r = max(r, depth(c, seen)+1)
		}
		delete(seen, id)
		rank[id] = r
		return r
	}
	maxRank := 0
	for _, id := range ids {
		maxRank = max(maxRank, depth(id, map[string]bool{}))
	}
	byRank := make([][]string, maxRank+1)
	for _, id := range ids {
		byRank[rank[id]] = append(byRank[rank[id]], id)
	}
	// The first column: what calls the most first, so what it calls lines up beside it.
	if len(byRank) > 0 {
		sort.SliceStable(byRank[0], func(i, j int) bool { return len(callees[byRank[0][i]]) > len(callees[byRank[0][j]]) })
	}
	cell := map[string][2]int{}
	col := 0
	for _, column := range byRank {
		if len(column) == 0 {
			continue
		}
		taken := map[int]bool{}
		// Where each would like to be: the lowest row among what calls it.
		want := map[string]int{}
		for _, id := range column {
			want[id] = math.MaxInt
			for _, c := range callers[id] {
				if at, ok := cell[c]; ok {
					want[id] = min(want[id], at[1])
				}
			}
		}
		sort.SliceStable(column, func(i, j int) bool { return want[column[i]] < want[column[j]] })
		for _, id := range column {
			r := want[id]
			if r == math.MaxInt {
				r = 0
			}
			for taken[r] {
				r++
			}
			if r >= rows { // wrap: a column of its own beyond
				col++
				taken = map[int]bool{}
				r = 0
			}
			taken[r] = true
			cell[id] = [2]int{col, r}
		}
		col++
	}
	return cell
}

func gridSize(cells map[string][2]int, w float64) (float64, float64) {
	cols, rows := 0, 0
	for _, c := range cells {
		cols, rows = max(cols, c[0]+1), max(rows, c[1]+1)
	}
	if cols == 0 {
		return 0, 0
	}
	return float64(cols)*w + float64(cols-1)*ovColGap, float64(rows)*ovBoxH + float64(rows-1)*ovRowGap
}

func place(cells map[string][2]int, boxes map[string]*OverviewBox, x, y float64) {
	for id, c := range cells {
		boxes[id].Rect = core.Rect{X: x + float64(c[0])*(ovBoxW+ovColGap), Y: y + float64(c[1])*(ovBoxH+ovRowGap), W: ovBoxW, H: ovBoxH}
	}
}

// OverviewLayout lays the overview out: the zones and their boxes placed, the arrows routed.
//
// Two blocks — the places nothing else states (the browser, a phone, this machine), stacked in one
// column, and the Compose project — are each laid out on their own and then set side by side, the one
// with more arrows to outside services nearer them, so those arrows cross less. Outside services stand
// in a column at the edge, people above what they reach.
func OverviewLayout(ctx context.Context, m core.Model) (OverviewDrawing, error) {
	om := buildOverview(m)
	return layOut(ctx, om, []overviewPart{{source: m.Source, closed: om.closed}})
}

// OverviewRepo is one repository of a system, as its latest version documents it.
type OverviewRepo struct {
	Name  string
	Model core.Model
}

// SystemOverviewLayout lays several repositories out as one system: each its own zones, named after
// it, side by side in the order given; the outside services they reach shared, in one column — one
// Anthropic box for the two that call it — and the people too. What ties the repositories at run time
// is what their own models say, an arrow from one to a service the other runs where both name it.
func SystemOverviewLayout(ctx context.Context, repos []OverviewRepo) (OverviewDrawing, error) {
	merged := overviewModel{boxes: map[string]*OverviewBox{}, zoneOf: map[string]string{}, repoOf: map[string]string{}}
	var parts []overviewPart
	seen := map[string]bool{}
	for _, r := range repos {
		if !HasOverview(r.Model) {
			continue
		}
		om := buildOverview(r.Model)
		parts = append(parts, overviewPart{name: r.Name, source: r.Model.Source, closed: om.closed})
		local := func(id string) string {
			if z := om.zoneOf[id]; z == "outside" || z == "person" {
				return id
			}
			return r.Name + "/" + id
		}
		for _, id := range om.order {
			nid := local(id)
			b := *om.boxes[id]
			b.ID = nid
			if have := merged.boxes[nid]; have != nil { // an outside service or a person both name
				have.Host = joinUnique(have.Host, b.Host, 3)
				for _, mk := range b.Marks {
					if !contains(have.Marks, mk) && len(have.Marks) < 3 {
						have.Marks = append(have.Marks, mk)
					}
				}
				if have.Tag == "" {
					have.Tag = b.Tag
				}
				continue
			}
			merged.boxes[nid] = &b
			merged.order = append(merged.order, nid)
			merged.zoneOf[nid] = om.zoneOf[id]
			if nid != id {
				merged.repoOf[nid] = r.Name
			}
		}
		for _, a := range om.arrows {
			a.From, a.To = local(a.From), local(a.To)
			if k := a.From + ">" + a.To; !seen[k] {
				seen[k] = true
				merged.arrows = append(merged.arrows, a)
			}
		}
		merged.more += om.more
	}
	if len(parts) == 0 {
		return OverviewDrawing{}, fmt.Errorf("no repository of the system runs anything")
	}
	foldIntoFamilies(&merged)
	return layOut(ctx, merged, parts)
}

// foldIntoFamilies puts a provider one repository reached alone into its family's box where another
// repository's is drawn: Anthropic, for the platform, into AI models, for the engine that also calls
// OpenAI and Gemini — one box for one kind of service, across the system.
func foldIntoFamilies(om *overviewModel) {
	familyOf := map[string]string{}
	for _, p := range providers {
		if p.family != "" {
			familyOf["out:"+p.key] = "out:" + p.family
		}
	}
	into := map[string]string{}
	for _, id := range om.order {
		if fam, ok := familyOf[id]; ok && om.boxes[fam] != nil {
			into[id] = fam
		}
	}
	if len(into) == 0 {
		return
	}
	var order []string
	for _, id := range om.order {
		fam, folds := into[id]
		if !folds {
			order = append(order, id)
			continue
		}
		have, b := om.boxes[fam], om.boxes[id]
		have.Host = joinUnique(have.Host, b.Host, 3)
		if have.Tag == "" {
			have.Tag = b.Tag
		}
		delete(om.boxes, id)
	}
	om.order = order
	seen := map[string]bool{}
	var arrows []OverviewArrow
	for _, a := range om.arrows {
		if fam, ok := into[a.To]; ok {
			a.To = fam
		}
		if fam, ok := into[a.From]; ok {
			a.From = fam
		}
		if k := a.From + ">" + a.To; !seen[k] {
			seen[k] = true
			arrows = append(arrows, a)
		}
	}
	om.arrows = arrows
}

// joinUnique joins the " · "-separated items of two host lines, each once, at most n.
func joinUnique(a, b string, n int) string {
	var out []string
	for _, line := range []string{a, b} {
		for _, h := range strings.Split(line, " · ") {
			if h != "" && !contains(out, h) && len(out) < n {
				out = append(out, h)
			}
		}
	}
	return strings.Join(out, " · ")
}

// layOut places an overview's parts — each repository's client column and Compose project — side by
// side, then the outside column and the people, and routes the arrows.
func layOut(ctx context.Context, om overviewModel, parts []overviewPart) (OverviewDrawing, error) {
	var d OverviewDrawing
	repoOf := func(id string) string {
		if om.repoOf == nil {
			return ""
		}
		return om.repoOf[id]
	}
	inPart := func(zone, repo string) []string {
		var out []string
		for _, id := range om.order {
			if om.zoneOf[id] == zone && repoOf(id) == repo {
				out = append(out, id)
			}
		}
		return out
	}
	in := func(zone string) []string { return inPart(zone, "") }
	// A zone of n boxes about as tall as wide: rows grow with the square root, three at least.
	rowsFor := func(n int) int { return max(3, int(math.Ceil(math.Sqrt(float64(n))))) }

	type block struct {
		zones []OverviewZone
		boxes []string
		w, h  float64
		out   int // arrows from its boxes to outside services
	}
	shift := func(b *block, dx, dy float64) {
		for i := range b.zones {
			b.zones[i].Rect.X += dx
			b.zones[i].Rect.Y += dy
		}
		for _, id := range b.boxes {
			om.boxes[id].Rect.X += dx
			om.boxes[id].Rect.Y += dy
		}
	}
	outward := func(ids []string) int {
		mine := map[string]bool{}
		for _, id := range ids {
			mine[id] = true
		}
		n := 0
		for _, a := range om.arrows {
			if mine[a.From] && om.zoneOf[a.To] == "outside" {
				n++
			}
		}
		return n
	}

	top := 32.0 + ovPersonH + 56 // below the people
	x := 32.0
	for _, part := range parts {
		in := func(zone string) []string { return inPart(zone, part.name) }
		zid := func(id string) string { // a zone's id and label, named after its repository in a system
			if part.name == "" {
				return id
			}
			return part.name + "/" + id
		}
		label := func(l string) string {
			if part.name == "" {
				return l
			}
			return part.name + " · " + l
		}

		// The client column: each place that has a part, stacked.
		var client block
		y := 0.0
		for _, cz := range clientZones {
			ids := in(cz.id)
			if len(ids) == 0 {
				continue
			}
			cells := grid(ids, om.arrows, max(4, rowsFor(len(ids))))
			w, h := gridSize(cells, ovBoxW)
			place(cells, om.boxes, ovPad, y+ovHead)
			for _, id := range ids {
				om.boxes[id].Zone = zid(cz.id)
			}
			client.zones = append(client.zones, OverviewZone{ID: zid(cz.id), Kind: cz.id, Label: label(cz.label),
				Rect: core.Rect{X: 0, Y: y, W: w + 2*ovPad, H: h + ovHead + ovPad}})
			client.boxes = append(client.boxes, ids...)
			client.w = math.Max(client.w, w+2*ovPad)
			y += h + ovHead + ovPad + 32
		}
		for i := range client.zones { // one width for the column
			client.zones[i].Rect.W = client.w
		}
		client.h = math.Max(0, y-32)
		client.out = outward(client.boxes)

		// The Compose project: what it runs, a network with no way out inside it, and a proxy on that
		// network's border.
		var compose block
		open, closed, straddle := in("compose"), in("closed"), in("straddle")
		if len(open)+len(closed)+len(straddle) > 0 {
			if len(closed) == 0 {
				open, straddle = append(open, straddle...), nil
			}
			openCells := grid(open, om.arrows, rowsFor(len(open)))
			closedCells := grid(closed, om.arrows, rowsFor(len(closed)))
			ow, oh := gridSize(openCells, ovBoxW)
			cw, ch := gridSize(closedCells, ovBoxW)
			inner := math.Max(ow, cw+2*ovPad)
			y := ovHead
			place(openCells, om.boxes, ovPad, y)
			for _, id := range open {
				om.boxes[id].Zone = zid("compose")
			}
			if oh > 0 {
				y += oh + ovRowGap - 12
			}
			zoneH := 0.0
			if len(closed) > 0 {
				cz := core.Rect{X: ovPad, Y: y, W: inner, H: ovHead + ch + ovPad}
				if len(straddle) > 0 {
					cz.H += ovBoxH/2 + 4
				}
				place(closedCells, om.boxes, cz.X+ovPad, cz.Y+ovHead)
				for _, id := range closed {
					om.boxes[id].Zone = zid("closed")
				}
				// A proxy across the bottom border, under what sends through it.
				used := map[float64]bool{}
				for _, id := range straddle {
					cx := cz.X + ovPad
					for _, a := range om.arrows {
						if a.To == id && om.zoneOf[a.From] == "closed" {
							cx = om.boxes[a.From].Rect.X
							break
						}
					}
					for used[cx] {
						cx += ovBoxW + ovColGap
					}
					used[cx] = true
					om.boxes[id].Rect = core.Rect{X: cx, Y: cz.Y + cz.H - ovBoxH/2, W: ovBoxW, H: ovBoxH}
					om.boxes[id].Zone = zid("compose")
				}
				compose.zones = append(compose.zones, OverviewZone{ID: zid("closed"), Kind: "closed", Parent: zid("compose"),
					Label: "No internet access", Note: strings.Join(part.closed, ", ") + " · internal: true", Rect: cz})
				zoneH = cz.Y + cz.H
				if len(straddle) > 0 {
					zoneH += ovBoxH / 2
				}
			} else {
				zoneH = y
			}
			zoneH = math.Max(zoneH+ovPad, ovHead+oh+ovPad)
			compose.zones = append([]OverviewZone{{ID: zid("compose"), Kind: "compose", Label: label("Docker Compose"), Note: part.source,
				Rect: core.Rect{X: 0, Y: 0, W: inner + 2*ovPad, H: zoneH}}}, compose.zones...)
			compose.boxes = append(append(append(compose.boxes, open...), closed...), straddle...)
			compose.w, compose.h = inner+2*ovPad, zoneH
			compose.out = outward(compose.boxes)
		}

		// Side by side, the one with more arrows to outside services nearer them.
		blocks := []*block{&client, &compose}
		if client.out > compose.out {
			blocks = []*block{&compose, &client}
		}
		for _, b := range blocks {
			if b.w == 0 {
				continue
			}
			shift(b, x, top)
			d.Zones = append(d.Zones, b.zones...)
			x += b.w + ovZoneGap
		}
	}
	x -= ovZoneGap

	// Outside: one column at the edge, each box level with what reaches it where there is room.
	outside := in("outside")
	if len(outside) > 0 {
		x += ovOutGap
		want := map[string]float64{}
		for _, id := range outside {
			sum, n := 0.0, 0
			for _, a := range om.arrows {
				if a.To == id && om.boxes[a.From].Rect.W > 0 {
					sum += om.boxes[a.From].Rect.Y
					n++
				}
			}
			want[id] = top + ovHead
			if n > 0 {
				want[id] = sum / float64(n)
			}
		}
		sort.SliceStable(outside, func(i, j int) bool { return want[outside[i]] < want[outside[j]] })
		y := top + ovHead
		for _, id := range outside {
			y = math.Max(y, want[id])
			om.boxes[id].Rect = core.Rect{X: x, Y: y, W: ovOutW, H: ovBoxH}
			y += ovBoxH + 28
		}
		if om.more > 0 {
			d.More, d.MoreAt = om.more, core.Point{X: x, Y: y + 4}
		}
		x += ovOutW
	}

	// People, above what they reach.
	people := in("person")
	px := map[string]float64{}
	for _, id := range people {
		sum, n := 0.0, 0
		for _, a := range om.arrows {
			if a.From == id && om.boxes[a.To].Rect.W > 0 {
				r := om.boxes[a.To].Rect
				sum += r.X + r.W/2
				n++
			}
		}
		px[id] = 32 + ovPersonW/2
		if n > 0 {
			px[id] = sum / float64(n)
		}
	}
	sort.SliceStable(people, func(i, j int) bool { return px[people[i]] < px[people[j]] })
	last := -math.MaxFloat64
	for _, id := range people {
		left := math.Max(px[id]-ovPersonW/2, last+24)
		om.boxes[id].Rect = core.Rect{X: left, Y: 32, W: ovPersonW, H: ovPersonH}
		last = left + ovPersonW
		x = math.Max(x, last)
	}

	for _, id := range om.order {
		d.Boxes = append(d.Boxes, *om.boxes[id])
	}
	d.Width, d.Height = x+32, 0
	for _, b := range d.Boxes {
		d.Height = math.Max(d.Height, b.Rect.Y+b.Rect.H)
		d.Width = math.Max(d.Width, b.Rect.X+b.Rect.W+32)
	}
	for _, z := range d.Zones {
		d.Height = math.Max(d.Height, z.Rect.Y+z.Rect.H)
	}
	if d.More > 0 {
		d.Height = math.Max(d.Height, d.MoreAt.Y+20)
	}
	d.Height += 32

	arrows, err := route(ctx, d.Boxes, d.Zones, om.arrows)
	if err != nil {
		return OverviewDrawing{}, err
	}
	d.Arrows = arrows
	// A list with nothing in it is still a list: a part that talks to nothing has no arrows, and a
	// renderer reads [] where Go would write null.
	if d.Zones == nil {
		d.Zones = []OverviewZone{}
	}
	if d.Boxes == nil {
		d.Boxes = []OverviewBox{}
	}
	if d.Arrows == nil {
		d.Arrows = []OverviewArrow{}
	}
	return d, nil
}

// zoneTitle is where a zone's title is drawn: kept clear of arrows and chips.
func zoneTitle(z OverviewZone) core.Rect {
	w := 40 + float64(len(z.Label))*7.6
	if z.Kind == "closed" && z.Note != "" {
		w += 14 + float64(len(z.Note))*6.7
	}
	return core.Rect{X: z.Rect.X + 8, Y: z.Rect.Y + 4, W: w, H: 30}
}

// route asks Graphviz for right-angled routes between boxes it may not move, and puts each chip on the
// longest stretch of its route.
func route(ctx context.Context, boxes []OverviewBox, zones []OverviewZone, arrows []OverviewArrow) ([]OverviewArrow, error) {
	if len(arrows) == 0 {
		return nil, nil
	}
	graphvizMu.Lock() // one layout at a time: see graphvizMu
	defer graphvizMu.Unlock()
	g, err := graphviz.New(ctx)
	if err != nil {
		return nil, err
	}
	defer g.Close()
	g.SetLayout(graphviz.NEATO)

	id := map[string]string{}
	var b strings.Builder
	b.WriteString("digraph overview {\n  graph [splines=ortho, overlap=true, inputscale=72, outputorder=edgesfirst];\n")
	b.WriteString("  node [shape=box, fixedsize=true, label=\"\"];\n")
	for i, box := range boxes {
		id[box.ID] = "n" + strconv.Itoa(i)
		r := box.Rect
		// Graphviz's y grows upward: each box is given with y turned over, and read back the same way.
		fmt.Fprintf(&b, "  n%d [pos=\"%.1f,%.1f!\", width=%.3f, height=%.3f];\n", i, r.X+r.W/2, -(r.Y + r.H/2), r.W/72, r.H/72)
	}
	// Each zone's title, as a box no route may cross.
	for i, z := range zones {
		r := zoneTitle(z)
		fmt.Fprintf(&b, "  t%d [pos=\"%.1f,%.1f!\", width=%.3f, height=%.3f, style=invis];\n", i, r.X+r.W/2, -(r.Y + r.H/2), r.W/72, r.H/72)
	}
	for _, a := range arrows {
		fmt.Fprintf(&b, "  %s -> %s;\n", id[a.From], id[a.To])
	}
	b.WriteString("}\n")

	graph, err := graphviz.ParseBytes([]byte(b.String()))
	if err != nil {
		return nil, err
	}
	defer graph.Close()
	var out bytes.Buffer
	if err := g.Render(ctx, graph, graphviz.Format("json0"), &out); err != nil {
		return nil, err
	}
	var v struct {
		Objects []struct {
			Name string `json:"name"`
			Pos  string `json:"pos"`
		} `json:"objects"`
		Edges []struct {
			Tail int    `json:"tail"`
			Head int    `json:"head"`
			Pos  string `json:"pos"`
		} `json:"edges"`
	}
	if err := json.Unmarshal(out.Bytes(), &v); err != nil {
		return nil, err
	}
	// Graphviz translates the drawing: the first box, given and returned, says by how much.
	var dx, dy float64
	if len(v.Objects) > 0 {
		p, err := numbers(v.Objects[0].Pos, 2)
		if err == nil {
			r := boxes[0].Rect
			dx = p[0] - (r.X + r.W/2)
			dy = p[1] + (r.Y + r.H/2) // y' = dy - y
		}
	}
	back := func(x, y float64) core.Point { return core.Point{X: x - dx, Y: dy - y} }

	routed := make([]OverviewArrow, len(arrows))
	copy(routed, arrows)
	var placed []core.Rect // chips already placed, the boxes and the zones' titles: a chip goes where none is
	for _, box := range boxes {
		placed = append(placed, box.Rect)
	}
	for _, z := range zones {
		placed = append(placed, zoneTitle(z))
	}
	for i, e := range v.Edges {
		if i >= len(routed) {
			break
		}
		pts := edgePoints(e.Pos, back)
		routed[i].Points = pts
		w := float64(len(routed[i].Chip))*6.7 + 16
		routed[i].ChipAt = chipPoint(pts, w, placed)
		if routed[i].Chip != "" {
			placed = append(placed, chipRect(routed[i].ChipAt, w))
		}
	}
	return routed, nil
}

func chipRect(at core.Point, w float64) core.Rect {
	return core.Rect{X: at.X - w/2 - 4, Y: at.Y - 14, W: w + 8, H: 28}
}

func overlaps(a, b core.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// edgePoints reads Graphviz's route — "e,x,y x,y x,y …", its arrowhead's tip first — into the corners
// of a right-angled line, from the tail to the tip.
func edgePoints(pos string, back func(x, y float64) core.Point) []core.Point {
	var tip *core.Point
	var pts []core.Point
	for _, f := range strings.Fields(pos) {
		end := strings.HasPrefix(f, "e,")
		f = strings.TrimPrefix(strings.TrimPrefix(f, "e,"), "s,")
		xy, err := numbers(f, 2)
		if err != nil {
			continue
		}
		p := back(xy[0], xy[1])
		if end {
			tip = &p
			continue
		}
		pts = append(pts, p)
	}
	if tip != nil {
		pts = append(pts, *tip)
	}
	// Drop repeats and the corners that are not corners.
	var out []core.Point
	for _, p := range pts {
		if n := len(out); n > 0 && math.Abs(out[n-1].X-p.X) < 0.5 && math.Abs(out[n-1].Y-p.Y) < 0.5 {
			continue
		}
		if n := len(out); n > 1 && (aligned(out[n-2].X, out[n-1].X, p.X) || aligned(out[n-2].Y, out[n-1].Y, p.Y)) {
			out[n-1] = p
			continue
		}
		out = append(out, p)
	}
	return out
}

func aligned(a, b, c float64) bool { return math.Abs(a-b) < 0.5 && math.Abs(b-c) < 0.5 }

// chipPoint is where a chip of a width goes on a route: the middle of its longest stretch, or failing
// that the first place along any stretch, longest first, where it covers no box and no other chip.
func chipPoint(pts []core.Point, w float64, placed []core.Rect) core.Point {
	type stretch struct {
		a, b core.Point
		l    float64
	}
	var ss []stretch
	for i := 1; i < len(pts); i++ {
		ss = append(ss, stretch{pts[i-1], pts[i], math.Abs(pts[i].X-pts[i-1].X) + math.Abs(pts[i].Y-pts[i-1].Y)})
	}
	if len(ss) == 0 {
		return core.Point{}
	}
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].l > ss[j].l })
	at := func(s stretch, t float64) core.Point {
		return core.Point{X: s.a.X + (s.b.X-s.a.X)*t, Y: s.a.Y + (s.b.Y-s.a.Y)*t}
	}
	for _, s := range ss {
		for _, t := range []float64{0.5, 0.35, 0.65, 0.2, 0.8} {
			p := at(s, t)
			free := true
			for _, r := range placed {
				if overlaps(chipRect(p, w), r) {
					free = false
					break
				}
			}
			if free {
				return p
			}
		}
	}
	return at(ss[0], 0.5)
}
