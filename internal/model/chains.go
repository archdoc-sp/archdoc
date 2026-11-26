package model

import (
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// chains joins the entry points into chains by how data moves between them, not by where they are
// declared: the smallest units a process is made of (the engine's decisions, "Features as processes").
// Facts, so the same model makes the same chains, and an explanation only names and merges them.
//
//   - A chain is keyed by a table its members write: an entry point's key is the first table its flow
//     writes — the one its path names, when it writes several — leaving out the tables nearly everything
//     touches, which would join everything: those a quarter of the entry points read or write, and those
//     the schema hangs from, which a fifth of the tables reference (assets, users).
//   - An entry point that writes nothing joins the chain of the first such table it reads.
//   - A job queued from one place only joins that place's chain, when it has no key of its own or its
//     chain is background work alone; a job queued from several is a chain of its own, which each of
//     them sets off. A place that queues many jobs dispatches them, and joins none of them.
//   - A page joins the chain most of the routes it calls are in.
//   - A command keeps to its own side: what a developer runs at a terminal — a seed, an import — and
//     what a person does in the app are different processes, so a command joins only commands, by the
//     tables they write and read, and the jobs it queues. A route never joins a command's chain.
//   - Where a route writes several tables its path names, the key is the one it names last:
//     /orders/:id/refund is the refund's, not the order's.
//
// Two keyed chains never join each other through a reader or a page, so a chain cannot grow by
// chaining joins into one that holds most of the system. What joins nothing is a chain of its own. A
// chain that is followed and calls nothing at all is alone: a fact, which an explanation may call
// supporting. One call archdoc followed no further is not enough — a ping and sending mail look alike.

const (
	sharedFrom   = 4 // a table is shared when a quarter of the entry points touch it, and at least this many
	dispatchFrom = 4 // a place that queues this many jobs dispatches them
	settle       = 4 // passes for joins that depend on each other to settle
)

type touches struct {
	writes, reads, jobs, routes []string // in the order the flow meets them, each once
	steps                       int
	unresolved                  bool
	followed                    bool
	last                        string // the flow's last call: "SearchRepository.searchSmart", "writes audit"
}

func chains(m *core.Model) {
	if len(m.Entries) == 0 {
		return
	}
	entry := map[string]core.Entry{}
	for _, e := range m.Entries {
		entry[e.ID] = e
	}
	tc := map[string]*touches{}
	for _, e := range m.Entries {
		tc[e.ID] = &touches{}
	}
	once := func(xs []string, x string) []string {
		for _, y := range xs {
			if y == x {
				return xs
			}
		}
		return append(xs, x)
	}
	for _, f := range m.Flows {
		t, ok := tc[f.Entry]
		if !ok {
			continue
		}
		t.followed, t.steps = true, len(f.Steps)
		parts := map[string]core.Participant{}
		for _, p := range f.Participants {
			parts[p.ID] = p
		}
		for _, st := range f.Steps {
			p := parts[st.To]
			switch p.Kind {
			case "table":
				if st.Call == "reads" {
					t.reads = once(t.reads, p.Name)
				} else {
					t.writes = once(t.writes, p.Name)
				}
			case "job":
				if _, ok := entry[p.Element]; ok && p.Element != f.Entry {
					t.jobs = once(t.jobs, p.Element)
				}
			case "route":
				if _, ok := entry[p.Element]; ok {
					t.routes = once(t.routes, p.Element)
				}
			case "unresolved":
				t.unresolved = true
			}
		}
		if n := len(f.Steps); n > 0 {
			last := f.Steps[n-1]
			p := parts[last.To]
			switch {
			case p.Kind == "table":
				t.last = last.Call + " " + p.Name
			case p.Kind == "job":
				t.last = "queues " + p.Name
			case p.Name != "":
				t.last = p.Name + "." + last.Call
			default:
				t.last = last.To + "." + last.Call
			}
		}
	}

	ids := make([]string, 0, len(m.Entries))
	for _, e := range m.Entries {
		ids = append(ids, e.ID)
	}
	sort.Strings(ids)

	// Shared tables: touched by a quarter of the entry points, and at least sharedFrom.
	touched := map[string]int{}
	for _, id := range ids {
		seen := map[string]bool{}
		for _, x := range append(append([]string(nil), tc[id].writes...), tc[id].reads...) {
			if !seen[x] {
				seen[x] = true
				touched[x]++
			}
		}
	}
	// What the schema hangs from: the tables a fifth of the others reference, and at least sharedFrom.
	tableName := map[string]string{}
	tables := 0
	for _, n := range m.Nodes {
		if n.Kind == core.Table {
			tableName[n.ID] = n.Name
			tables++
		}
	}
	referenced := map[string]map[string]bool{}
	for _, n := range m.Nodes {
		if n.Kind != core.Table {
			continue
		}
		for _, c := range n.Columns {
			if to, ok := tableName[c.References]; ok && c.References != n.ID {
				if referenced[to] == nil {
					referenced[to] = map[string]bool{}
				}
				referenced[to][n.Name] = true
			}
		}
	}
	need, hub := max(sharedFrom, len(ids)/4), max(sharedFrom, tables/5)
	shared := func(table string) bool { return touched[table] >= need || len(referenced[table]) >= hub }

	// Each entry point's chain, by its key; why each joined.
	chainOf := map[string]string{}
	why := map[string]map[string]bool{}
	reason := func(c, r string) {
		if why[c] == nil {
			why[c] = map[string]bool{}
		}
		why[c][r] = true
	}
	writers, keyed := map[string]bool{}, map[string]bool{} // writers: a side's key, as side(id)+table
	// side keeps commands apart from what a person reaches in the app: "c:" or "t:".
	side := func(id string) string {
		if entry[id].Kind == "command" {
			return "c:"
		}
		return "t:"
	}
	for _, id := range ids {
		if entry[id].Kind == "page" {
			continue
		}
		var own []string
		for _, w := range tc[id].writes {
			if !shared(w) {
				own = append(own, w)
			}
		}
		if len(own) == 0 {
			continue
		}
		key, at := own[0], -1
		named := pathNames(entry[id].Path)
		for _, w := range own {
			if i, ok := named[singular(w)]; ok && i > at {
				key, at = w, i
			}
		}
		chainOf[id] = side(id) + key
		writers[side(id)+key], keyed[id] = true, true
		reason(side(id)+key, "writes "+key)
	}

	setters := map[string][]string{}
	for _, id := range ids {
		for _, j := range tc[id].jobs {
			setters[j] = append(setters[j], id)
		}
	}
	dispatches := func(id string) bool { return len(tc[id].jobs) >= dispatchFrom }
	// joinPages joins each page not yet in a chain to the chain most of its routes are in: two calls or
	// more, or all of them.
	joinPages := func() {
		for _, id := range ids {
			if _, done := chainOf[id]; done || entry[id].Kind != "page" {
				continue
			}
			count := map[string]int{}
			var order []string
			for _, r := range tc[id].routes {
				if c, ok := chainOf[r]; ok {
					if count[c] == 0 {
						order = append(order, c)
					}
					count[c]++
				}
			}
			best := ""
			for _, c := range order {
				if best == "" || count[c] > count[best] {
					best = c
				}
			}
			if best != "" && (count[best] >= 2 || len(order) == 1) {
				chainOf[id] = best
				reason(best, "its pages call their routes")
			}
		}
	}
	for range settle {
		// What writes nothing joins the first table it reads that something writes.
		for _, id := range ids {
			if _, ok := chainOf[id]; ok || entry[id].Kind == "page" {
				continue
			}
			for _, r := range tc[id].reads {
				if !shared(r) && writers[side(id)+r] {
					chainOf[id] = side(id) + r
					reason(side(id)+r, "reads "+r+", which they write")
					break
				}
			}
		}
		// A job with no key, queued from one place: that place's chain, the place made one if need be.
		for _, j := range sortedKeys(setters) {
			by := setters[j]
			if keyed[j] || len(by) != 1 || dispatches(by[0]) {
				continue
			}
			if _, ok := chainOf[by[0]]; !ok {
				chainOf[by[0]] = "e:" + by[0]
			}
			chainOf[j] = chainOf[by[0]]
			reason(chainOf[j], "queues "+entry[j].Path)
		}
		joinPages()
	}
	// What joined nothing is a chain of its own; then a page whose routes joined nothing joins them.
	for _, id := range ids {
		if _, ok := chainOf[id]; !ok && entry[id].Kind != "page" {
			chainOf[id] = "e:" + id
		}
	}
	joinPages()
	for _, id := range ids {
		if _, ok := chainOf[id]; !ok {
			chainOf[id] = "e:" + id
		}
	}
	// A chain of background work alone, queued from one place that dispatches nothing, joins that place's.
	for range settle {
		members := map[string][]string{}
		for _, id := range ids {
			members[chainOf[id]] = append(members[chainOf[id]], id)
		}
		for _, j := range sortedKeys(setters) {
			by := setters[j]
			if len(by) != 1 || dispatches(by[0]) {
				continue
			}
			from, to := chainOf[j], chainOf[by[0]]
			if from == to {
				continue
			}
			jobsOnly := true
			for _, x := range members[from] {
				jobsOnly = jobsOnly && entry[x].Kind == "job"
			}
			if !jobsOnly {
				continue
			}
			for _, x := range members[from] {
				chainOf[x] = to
			}
			members[to] = append(members[to], members[from]...)
			delete(members, from)
			for r := range why[from] {
				reason(to, r)
			}
			reason(to, "queues "+entry[j].Path)
		}
	}

	members := map[string][]string{}
	for _, id := range ids {
		members[chainOf[id]] = append(members[chainOf[id]], id)
	}
	// What a person asks for: the routes a page calls, or the app's own code outside its pages.
	asked := map[string]bool{}
	for _, id := range ids {
		if entry[id].Kind == "page" {
			for _, r := range tc[id].routes {
				asked[r] = true
			}
		} else if len(entry[id].Callers) > 0 {
			asked[id] = true
		}
	}
	var out []core.Chain
	for _, key := range sortedKeys(members) {
		ms := members[key]
		main := mainOf(ms, entry, tc, asked)
		c := core.Chain{Main: main, Members: []string{main}}
		c.ID = "chain:" + main
		for _, x := range ms {
			if x != main {
				c.Members = append(c.Members, x)
			}
		}
		in := map[string]bool{}
		for _, x := range ms {
			in[x] = true
		}
		writes, reads, off := map[string]bool{}, map[string]bool{}, map[string]bool{}
		alone := true
		for _, x := range ms {
			t := tc[x]
			for _, w := range t.writes {
				writes[w] = true
			}
			for _, r := range t.reads {
				reads[r] = true
			}
			for _, j := range t.jobs {
				if !in[j] {
					off[j] = true
				}
			}
			alone = alone && t.followed && t.steps == 0
		}
		for r := range reads {
			if writes[r] {
				delete(reads, r)
			}
		}
		c.Writes, c.Reads, c.SetsOff = sortedKeys(writes), sortedKeys(reads), sortedKeys(off)
		c.Alone = alone
		// "writes album" says all that "reads album, which they write" does.
		for _, r := range sortedKeys(why[key]) {
			if t, ok := strings.CutPrefix(r, "reads "); ok && why[key]["writes "+strings.TrimSuffix(t, ", which they write")] {
				continue
			}
			c.Why = append(c.Why, r)
		}
		c.Last = lastOf(main, entry, tc)
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i].Members) != len(out[j].Members) {
			return len(out[i].Members) > len(out[j].Members)
		}
		return out[i].ID < out[j].ID
	})
	m.Chains = out
}

// mainOf is the member a chain is named by: what a person asks for in the app first — a route a page
// or the app's code calls — then a way in a person or a schedule starts — a route, a page, a command,
// before a job — that reaches most: jobs it queues and tables it writes, then its steps.
func mainOf(ms []string, entry map[string]core.Entry, tc map[string]*touches, asked map[string]bool) string {
	rank := func(id string) [3]int {
		start := 1
		switch {
		case asked[id]:
			start = 2 // a person starts it: the chain is told from there, not from a webhook it waits on
		case entry[id].Kind == "job" && entry[id].Schedule == "":
			start = 0
		}
		t := tc[id]
		return [3]int{start, len(t.jobs) + len(t.writes), t.steps}
	}
	best := ms[0]
	for _, x := range ms[1:] {
		a, b := rank(x), rank(best)
		if a[0] > b[0] || (a[0] == b[0] && (a[1] > b[1] || (a[1] == b[1] && a[2] > b[2]))) {
			best = x
		}
	}
	return best
}

// lastOf is where a chain's main flow ends: the jobs at the end of what it sets off, the last two,
// or, setting off nothing, its last call.
func lastOf(main string, entry map[string]core.Entry, tc map[string]*touches) string {
	var leaves []string
	seen := map[string]bool{main: true}
	var walk func(j string, depth int)
	walk = func(j string, depth int) {
		if seen[j] || depth > 6 {
			return
		}
		seen[j] = true
		next := 0
		for _, k := range tc[j].jobs {
			if !seen[k] {
				next++
				walk(k, depth+1)
			}
		}
		if next == 0 {
			leaves = append(leaves, entry[j].Path)
		}
	}
	for _, j := range tc[main].jobs {
		walk(j, 0)
	}
	if len(leaves) > 0 {
		return strings.Join(leaves[max(0, len(leaves)-2):], ", ")
	}
	return tc[main].last
}

// pathNames are the words of a route's path, each singular, its parameters left out.
// pathNames are the words a path names, each at the place of its last segment: /orders/:id/refund
// names order at 1 and refund at 3.
func pathNames(p string) map[string]int {
	out := map[string]int{}
	for i, s := range strings.Split(strings.ToLower(p), "/") {
		if s == "" || strings.ContainsAny(s[:1], ":{[(*<") {
			continue
		}
		out[singular(strings.ReplaceAll(s, "-", "_"))] = i
	}
	return out
}

func singular(s string) string {
	switch {
	case strings.HasSuffix(s, "ies"):
		return strings.TrimSuffix(s, "ies") + "y"
	case strings.HasSuffix(s, "s") && !strings.HasSuffix(s, "ss"):
		return strings.TrimSuffix(s, "s")
	}
	return s
}

// Chains are the chains of a model's entry points, as a derived model has them: for a model made
// another way — by hand, in a test.
func Chains(m core.Model) []core.Chain {
	chains(&m)
	return m.Chains
}
