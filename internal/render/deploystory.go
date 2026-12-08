package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// deploymentStory is the deployment view told in sentences, from the same facts its tables list:
// what runs, what is built and what is pulled, what the outside can reach, which networks cut what
// off, what waits for what, and what the repository hands in. Nothing here is not also in a table
// below it, cited at its line; the sentences are there so a reader gets the shape before the rows.
func deploymentStory(m core.Model, facts core.FactSet) string {
	if len(facts.Services) == 0 {
		return ""
	}
	services := append([]core.Service(nil), facts.Services...)
	sort.Slice(services, func(i, j int) bool { return services[i].Name < services[j].Name })
	tech := map[string]string{}
	for _, n := range m.Nodes {
		if n.Kind.Container() || n.Kind == core.Proxy {
			tech[n.Name] = n.Technology
		}
	}

	var b strings.Builder
	b.WriteString("**In short.** ")
	source := m.Source
	if source == "" {
		source = "The configuration"
	} else {
		source = "`" + source + "`"
	}
	fmt.Fprintf(&b, "%s runs %d %s on one host.", source, len(services), plural(len(services), "service", "services"))

	var built, pulled []string
	for _, s := range services {
		if s.Image == "" {
			name := "`" + s.Name + "`"
			if t := tech[s.Name]; t != "" {
				name += " (" + t + ")"
			}
			built = append(built, name)
		} else {
			image, digest, pinned := strings.Cut(s.Image, "@sha256:")
			name := "`" + s.Name + "` (`" + image + "`"
			if pinned && digest != "" {
				name += ", pinned by its digest"
			}
			pulled = append(pulled, name+")")
		}
	}
	if len(built) > 0 {
		fmt.Fprintf(&b, " %s built from this repository: %s.", countWord(len(built), "is", "are"), list(built))
	}
	if len(pulled) > 0 {
		which := countWord(len(pulled), "runs", "run")
		if len(pulled) == len(services) && len(pulled) > 1 {
			which = fmt.Sprintf("All %d run", len(pulled))
		}
		fmt.Fprintf(&b, " %s an image as it is published: %s.", which, list(pulled))
	}
	b.WriteString("\n\n")

	var reach []string
	for _, s := range services {
		if len(s.Ports) == 0 {
			continue
		}
		var ports []string
		for _, p := range s.Ports {
			ports = append(ports, p.Published)
		}
		reach = append(reach, fmt.Sprintf("`%s` on host %s %s", s.Name, plural(len(ports), "port", "ports"), list(ports)))
	}
	if len(reach) == 0 {
		b.WriteString("Nothing is published to the host: whatever reaches these services arrives through something this\nconfiguration does not declare.")
	} else {
		fmt.Fprintf(&b, "From outside, %s can be reached: %s. Everything else is reached only from inside.", countOf(len(reach), len(services)), list(reach))
	}

	internal := map[string]bool{}
	for _, n := range facts.Networks {
		if n.Internal {
			internal[n.Name] = true
		}
	}
	if len(internal) > 0 {
		var cut []string
		for _, s := range services {
			if len(s.Networks) == 0 {
				continue
			}
			only := true
			for _, n := range s.Networks {
				if !internal[n.Name] {
					only = false
				}
			}
			if only {
				cut = append(cut, "`"+s.Name+"`")
			}
		}
		fmt.Fprintf(&b, " %s cut off from the outside world (`internal: true`): %s.", plural(len(internal), "One network is", fmt.Sprintf("%d networks are", len(internal))), list(codeNames(sortedKeys(internal))))
		if len(cut) > 0 {
			fmt.Fprintf(&b, " %s only on %s, so %s nothing beyond the host: %s.", countWord(len(cut), "sits", "sit"), plural(len(internal), "it", "them"), plural(len(cut), "it reaches", "they reach"), list(cut))
		}
	}
	b.WriteString("\n\n")

	var waits []string
	for _, s := range services {
		if len(s.DependsOn) == 0 {
			continue
		}
		var on []string
		for _, d := range s.DependsOn {
			on = append(on, "`"+d.Service+"`")
		}
		waits = append(waits, fmt.Sprintf("`%s` waits for %s", s.Name, list(on)))
	}
	if len(waits) > 0 {
		fmt.Fprintf(&b, "Before starting, %s.", list(waits))
	}
	var told []string
	for _, s := range services {
		var hosts []string
		for _, e := range s.Endpoints {
			hosts = append(hosts, "`"+e.Host+"`")
		}
		if hosts = unique(hosts); len(hosts) > 0 {
			told = append(told, fmt.Sprintf("`%s` where to find %s", s.Name, list(hosts)))
		}
	}
	if len(told) > 0 {
		if len(waits) > 0 {
			b.WriteString(" ")
		}
		fmt.Fprintf(&b, "Their environments tell %s.", list(told))
	}
	mounts, into := 0, 0
	for _, s := range services {
		if len(s.Mounts) > 0 {
			mounts += len(s.Mounts)
			into++
		}
	}
	if mounts > 0 {
		if len(waits) > 0 || len(told) > 0 {
			b.WriteString(" ")
		}
		if mounts == 1 {
			b.WriteString("The repository hands one of its own paths into a service.")
		} else {
			fmt.Fprintf(&b, "The repository hands %d of its own paths into %s.", mounts, plural(into, "one service", fmt.Sprintf("%d services", into)))
		}
	}
	if len(waits) > 0 || len(told) > 0 || mounts > 0 {
		b.WriteString("\n\n")
	}
	return b.String()
}

func codeNames(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = "`" + n + "`"
	}
	return out
}

// list joins items in prose: "a", "a and b", "a, b and c".
func list(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// countWord is "One is" or "3 are".
func countWord(n int, one, many string) string {
	if n == 1 {
		return "One " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// countOf is "only one of the 9" or "2 of the 9".
func countOf(n, of int) string {
	if n == of {
		if n == 1 {
			return "the one service"
		}
		return fmt.Sprintf("all %d", n)
	}
	if n == 1 {
		return fmt.Sprintf("only one of the %d", of)
	}
	return fmt.Sprintf("%d of the %d", n, of)
}
