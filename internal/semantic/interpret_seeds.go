package semantic

import (
	"regexp"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// The first grouping, made by rule, that the model then names and merges (Interpret). A seed is the
// smallest group the model may move, so whatever it answers, the groups are unions of seeds. Three
// kinds, each a rule that holds on any repository:
//
//   - tables: a table with its audit table (x and x_audit);
//   - components of the container with the most, when it has enough to need areas: each a seed,
//     except the plumbing — the parts that handle no entry point and that a quarter of the others use,
//     or that use a quarter of the others, or that nothing uses — which is one seed; parts whose entry
//     points sit mostly in one entry-point seed, which join; and a part with no entry point that only
//     one seed uses, which joins it;
//   - entry points: the chains the model was derived with (internal/model/chains.go) — joined by how
//     data moves, not by where they are declared — and an entry point in none a seed of its own.
//
// It also derives, from the flows, what each entry point reaches and which jobs queue which: facts the
// model has, put where a reader of the summary can see them.

const (
	areasFrom = 20 // a container with fewer components is shown as it is, without areas
	sharedMin = 4  // the engine's sharedMin: used by, or using, a quarter of the others and at least this many
	callsAPI  = "calls the API of"
)

// roles are path prefixes that name an audience rather than a resource: the segment after one does.
var roles = map[string]bool{"admin": true}

var auditSuffix = regexp.MustCompile(`_audit$`)

type tableSeed struct {
	Key     string
	Members []string // table names
}

type entrySeed struct {
	Key     string   // what it is named by before a model names it: its main entry point, and how many more
	Members []string // entry IDs, its main first
	Joined  []string // how they joined: "writes album", "queues AssetDelete"
	Chain   string   // the chain it is: "chain:route:server POST /api/albums"
	Alone   bool     // followed, and calls nothing
	Last    string   // where its main flow ends
}

type areaSeed struct {
	Key     string   // the component the seed is rooted at
	Members []string // component IDs
	Why     []string
}

// reached is what one entry point's flow reaches.
type reached struct {
	tables     map[string]map[string]bool // table name → the calls on it
	jobs       map[string]bool            // job names
	components []string                   // in the order the flow meets them
	routes     map[string]bool            // the route entries a page calls
}

// seeding is the first grouping of one model, and what it was derived from.
type seeding struct {
	m       core.Model
	nodes   map[string]core.Node
	entries map[string]core.Entry

	tables    map[string]tableSeed
	tableIDs  []string
	areas     map[string]areaSeed
	areaIDs   []string
	areaOf    string // the container the areas divide; empty when there are none
	seeds     map[string]entrySeed
	seedIDs   []string // c1, c2, … in order: the chains, largest first
	seedOf    map[string]string
	chainSeed map[string]string // a chain's ID → its seed

	reach map[string]*reached
	chain map[string][]string // a job → the jobs its own flow queues
}

func seed(m core.Model) *seeding {
	s := &seeding{m: m, nodes: map[string]core.Node{}, entries: map[string]core.Entry{}, reach: reaches(m)}
	for _, n := range m.Nodes {
		s.nodes[n.ID] = n
	}
	for _, e := range m.Entries {
		s.entries[e.ID] = e
	}

	// tables: x with x_audit
	byBase := map[string][]string{}
	names := map[string]bool{}
	for _, n := range m.Nodes {
		if n.Kind == core.Table {
			base := auditSuffix.ReplaceAllString(n.Name, "")
			byBase[base] = append(byBase[base], n.Name)
			names[n.Name] = true
		}
	}
	s.tables = map[string]tableSeed{}
	for _, base := range sortedKeys(byBase) {
		members := append([]string(nil), byBase[base]...)
		sort.Strings(members)
		if !names[base] { // an audit table whose table archdoc did not see: a seed of its own
			base = members[0]
		}
		s.tables[base] = tableSeed{Key: base, Members: members}
		s.tableIDs = append(s.tableIDs, base)
	}

	// entry points: the chains, largest first; an entry point in none, a seed of its own
	s.seeds, s.seedOf, s.chainSeed = map[string]entrySeed{}, map[string]string{}, map[string]string{}
	var all []entrySeed
	inChain := map[string]bool{}
	for _, c := range m.Chains {
		var members []string
		for _, x := range c.Members {
			if _, ok := s.entries[x]; ok && !inChain[x] {
				inChain[x] = true
				members = append(members, x)
			}
		}
		if len(members) > 0 {
			all = append(all, entrySeed{Key: s.chainName(members), Members: members, Joined: c.Why, Chain: c.ID, Alone: c.Alone, Last: c.Last})
		}
	}
	for _, e := range m.Entries {
		if !inChain[e.ID] {
			all = append(all, entrySeed{Key: s.chainName([]string{e.ID}), Members: []string{e.ID}, Chain: "chain:" + e.ID})
		}
	}
	for i, g := range all {
		id := "c" + itoa(i+1)
		s.seeds[id] = g
		s.seedIDs = append(s.seedIDs, id)
		s.chainSeed[g.Chain] = id
		for _, x := range g.Members {
			s.seedOf[x] = id
		}
	}

	// components: the container with the most
	count := map[string]int{}
	for _, n := range m.Nodes {
		if n.Kind == core.Component {
			count[n.Parent]++
		}
	}
	main := ""
	for p, n := range count {
		if main == "" || n > count[main] || (n == count[main] && p > main) {
			main = p
		}
	}
	if main != "" && count[main] >= areasFrom {
		s.areaSeeds(main)
	}

	// which jobs queue which, from the job entry points' own flows
	jobs := map[string]string{}
	for _, e := range m.Entries {
		if e.Kind == "job" {
			jobs[e.Path] = e.ID
		}
	}
	s.chain = map[string][]string{}
	for j, id := range jobs {
		r, ok := s.reach[id]
		if !ok {
			continue
		}
		var next []string
		for k := range r.jobs {
			if k != j {
				next = append(next, k)
			}
		}
		if len(next) > 0 {
			sort.Strings(next)
			s.chain[j] = next
		}
	}
	return s
}

// unions is a union-find over string keys that remembers why each set joined.
type unions struct {
	parent map[string]string
	why    map[string]map[string]bool
}

func newUnions(keys []string) *unions {
	u := &unions{parent: map[string]string{}, why: map[string]map[string]bool{}}
	for _, k := range keys {
		u.parent[k] = k
	}
	return u
}

func (u *unions) find(k string) string {
	for u.parent[k] != k {
		u.parent[k] = u.parent[u.parent[k]]
		k = u.parent[k]
	}
	return k
}

// join puts b's set into a's: a's root stays the root.
func (u *unions) join(a, b, reason string) {
	ra, rb := u.find(a), u.find(b)
	if ra != rb {
		u.parent[rb] = ra
		if u.why[ra] == nil {
			u.why[ra] = map[string]bool{}
		}
		for w := range u.why[rb] {
			u.why[ra][w] = true
		}
		delete(u.why, rb)
	}
	if u.why[ra] == nil {
		u.why[ra] = map[string]bool{}
	}
	u.why[ra][reason] = true
}

func (u *unions) reasons(root string) []string { return sortedKeys(u.why[root]) }

// chainName is what a chain is called before a model names it: its main entry point, and how many more
// of each kind — "POST /api/albums, and 11 routes and 2 jobs".
func (s *seeding) chainName(members []string) string {
	e := s.entries[members[0]]
	name := e.Path
	if e.Kind == "http" {
		name = strings.TrimSpace(e.Method + " " + e.Path)
	} else if name == "" {
		name = e.ID
	}
	count := map[string]int{}
	for _, x := range members[1:] {
		count[s.entries[x].Kind]++
	}
	var more []string
	for _, k := range []struct{ kind, one, many string }{{"http", "route", "routes"}, {"page", "page", "pages"},
		{"command", "command", "commands"}, {"job", "job", "jobs"}} {
		switch n := count[k.kind]; {
		case n == 1:
			more = append(more, "1 "+k.one)
		case n > 1:
			more = append(more, itoa(n)+" "+k.many)
		}
	}
	if len(more) == 0 {
		return name
	}
	if len(more) > 1 {
		more = []string{strings.Join(more[:len(more)-1], ", ") + " and " + more[len(more)-1]}
	}
	return name + ", and " + more[0]
}

// areaSeeds seeds the components of the container main.
func (s *seeding) areaSeeds(main string) {
	var comps []string
	isComp := map[string]bool{}
	for _, n := range s.m.Nodes {
		if n.Kind == core.Component && n.Parent == main {
			comps = append(comps, n.ID)
			isComp[n.ID] = true
		}
	}
	sort.Strings(comps)
	users, uses := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, e := range s.m.Edges {
		if e.Label == "uses" && isComp[e.From] && isComp[e.To] && e.From != e.To {
			add(users, e.To, e.From)
			add(uses, e.From, e.To)
		}
	}
	handles := map[string]*tally{}
	for _, e := range s.m.Entries {
		if isComp[e.Component] {
			if handles[e.Component] == nil {
				handles[e.Component] = newTally()
			}
			handles[e.Component].add(s.seedOf[e.ID], 1)
		}
	}
	need := max(sharedMin, (len(comps)-1+3)/4)
	u := newUnions(comps)

	var plumbing []string
	isPlumbing := map[string]bool{}
	for _, c := range comps {
		if handles[c] == nil && (len(users[c]) >= need || len(uses[c]) >= need || len(users[c]) == 0) {
			plumbing = append(plumbing, c)
			isPlumbing[c] = true
		}
	}
	for _, c := range plumbing[min(1, len(plumbing)):] {
		u.join(plumbing[0], c, "plumbing: shared or wiring, or where a process starts, and handles no entry point")
	}
	var bySeedOrder []string
	bySeed := map[string][]string{}
	for _, c := range comps {
		if handles[c] != nil {
			sd := handles[c].top(1)[0]
			if _, ok := bySeed[sd]; !ok {
				bySeedOrder = append(bySeedOrder, sd)
			}
			bySeed[sd] = append(bySeed[sd], c)
		}
	}
	for _, sd := range bySeedOrder {
		cs := bySeed[sd]
		for _, c := range cs[1:] {
			u.join(cs[0], c, "their entry points are in one seed")
		}
	}
	for range 3 { // a part only one seed uses belongs to it; three passes let a chain settle
		for _, c := range comps {
			if handles[c] != nil || len(users[c]) == 0 || isPlumbing[c] {
				continue
			}
			rootSet := map[string]bool{}
			for user := range users[c] {
				rootSet[u.find(user)] = true
			}
			if len(rootSet) == 1 && !rootSet[u.find(c)] {
				u.join(sortedKeys(rootSet)[0], c, "only that seed uses "+part(c))
			}
		}
	}
	groups := map[string][]string{}
	for _, c := range comps {
		r := u.find(c)
		groups[r] = append(groups[r], c)
	}
	s.areas, s.areaOf = map[string]areaSeed{}, main
	for _, root := range sortedKeys(groups) {
		id := part(root)
		if len(plumbing) > 0 && root == u.find(plumbing[0]) {
			id = "plumbing"
		}
		s.areas[id] = areaSeed{Key: root, Members: groups[root], Why: u.reasons(root)}
		s.areaIDs = append(s.areaIDs, id)
	}
}

// reaches is what each entry point's flow reaches.
func reaches(m core.Model) map[string]*reached {
	out := map[string]*reached{}
	for _, f := range m.Flows {
		parts := map[string]core.Participant{}
		for _, p := range f.Participants {
			parts[p.ID] = p
		}
		r := &reached{tables: map[string]map[string]bool{}, jobs: map[string]bool{}, routes: map[string]bool{}}
		seen := map[string]bool{}
		for _, p := range f.Participants {
			if p.Component != "" && !seen[p.Component] {
				seen[p.Component] = true
				r.components = append(r.components, p.Component)
			}
		}
		for _, st := range f.Steps {
			p := parts[st.To]
			switch p.Kind {
			case "table":
				add(r.tables, p.Name, st.Call)
			case "job":
				r.jobs[p.Name] = true
			case "route":
				r.routes[p.Element] = true
			}
		}
		out[f.Entry] = r
	}
	return out
}

// entryKey is the seed an entry point starts in.
func entryKey(e core.Entry) string {
	c := short(e.Container)
	switch e.Kind {
	case "http", "page":
		return c + " " + e.Kind + " " + pathSegment(e.Path)
	case "job":
		h := e.Handler
		if h == "" {
			h = e.ID
		}
		return c + " job " + strings.SplitN(h, ".", 2)[0]
	case "command":
		f := e.Prov.File
		return c + " command " + f[strings.LastIndex(f, "/")+1:]
	}
	return c + " " + e.Kind + " " + e.ID
}

// pathSegment is what a route or page is about: its first path segment after api, or a role's next.
func pathSegment(p string) string {
	var segs []string
	for _, s := range strings.Split(p, "/") {
		if s != "" && !strings.ContainsAny(s[:1], "{[(*") {
			segs = append(segs, s)
		}
	}
	if len(segs) > 0 && segs[0] == "api" {
		segs = segs[1:]
	}
	if len(segs) == 0 {
		return "/"
	}
	if roles[segs[0]] && len(segs) > 1 {
		return segs[0] + "/" + segs[1]
	}
	return segs[0]
}

// short is an ID without its kind: "cmp:immich-server/asset" → "immich-server/asset".
func short(id string) string {
	if _, after, ok := strings.Cut(id, ":"); ok {
		return after
	}
	return id
}

// part is a component's name inside its container: "cmp:immich-server/asset" → "asset".
func part(id string) string {
	s := short(id)
	if _, after, ok := strings.Cut(s, "/"); ok {
		return after
	}
	return s
}

func add[V comparable](m map[string]map[V]bool, k string, v V) {
	if m[k] == nil {
		m[k] = map[V]bool{}
	}
	m[k][v] = true
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// tally counts keys and remembers the order it first met them, so ties are broken the same way every
// run.
type tally struct {
	order []string
	n     map[string]int
}

func newTally() *tally { return &tally{n: map[string]int{}} }

func (t *tally) add(k string, by int) {
	if _, ok := t.n[k]; !ok {
		t.order = append(t.order, k)
	}
	t.n[k] += by
}

func (t *tally) count(k string) int { return t.n[k] }
func (t *tally) size() int          { return len(t.order) }

func (t *tally) total() int {
	sum := 0
	for _, v := range t.n {
		sum += v
	}
	return sum
}

// top is the n most counted keys, ties in the order first met; n ≤ 0 is all of them.
func (t *tally) top(n int) []string {
	keys := append([]string(nil), t.order...)
	sort.SliceStable(keys, func(i, j int) bool { return t.n[keys[i]] > t.n[keys[j]] })
	if n > 0 && len(keys) > n {
		keys = keys[:n]
	}
	return keys
}
