package extract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/code"
	"github.com/cruzambrociogl/archdoc/internal/core"
)

// Where an application runs while it is written (F-62). A Compose file deploys services; a program
// the repository runs from an editor — an API started by hand, a seed command — is in none of them,
// and its configuration is the environment of the Dev Container it is run in. A devcontainer.json
// that attaches to a Compose service names that service and the files that declare it; the service's
// environment is what every program run inside it is given. Which program reads which variable is
// the code's to say (core.SourceFile.Env); here only what the files state.

// devContainerFiles are where a Dev Container's configuration lives: the folder's own, one config
// per subfolder, or a single file at the root.
func devContainerFiles(root string) []string {
	var out []string
	for _, pattern := range []string{".devcontainer.json", ".devcontainer/devcontainer.json", ".devcontainer/*/devcontainer.json"} {
		matches, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		out = append(out, matches...)
	}
	sort.Strings(out) // AC-7
	return out
}

// DevContainers reads each Dev Container that attaches to a Compose service.
func DevContainers(root string) []core.DevContainer {
	var out []core.DevContainer
	for _, file := range devContainerFiles(root) {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var config struct {
			ComposeFiles any    `json:"dockerComposeFile"`
			Service      string `json:"service"`
		}
		if json.Unmarshal(jsonc(content), &config) != nil || config.Service == "" {
			continue // an image or a Dockerfile of its own: no Compose service to read
		}
		rel, _ := filepath.Rel(root, file)
		rel = filepath.ToSlash(rel)
		dc := core.DevContainer{File: rel, Service: config.Service,
			Prov: core.Provenance{File: rel, Line: keyLine(content, "service")}}

		// The files in order, each relative to the configuration; a later one's value for a
		// variable overrides an earlier one's, as Compose merges them.
		endpoints, listens := map[string]core.Endpoint{}, map[string]core.Endpoint{}
		for _, f := range composeFiles(config.ComposeFiles) {
			composeRel := path.Clean(path.Join(path.Dir(rel), f))
			if strings.HasPrefix(composeRel, "../") {
				continue // outside the repository: not this repository's to state
			}
			services, _, _, err := extractServices(root, composeRel)
			if err != nil {
				continue
			}
			for _, s := range services {
				if s.Name != config.Service {
					continue
				}
				for _, e := range s.Endpoints {
					endpoints[e.Var] = e
				}
				for _, e := range s.Listens {
					listens[e.Var] = e
				}
				if len(s.Networks) > 0 {
					dc.Networks = nil // a later file's list replaces an earlier one's, as Compose merges it
					for _, n := range s.Networks {
						dc.Networks = append(dc.Networks, n.Name)
					}
					sort.Strings(dc.Networks)
				}
			}
		}
		for _, k := range sortedNames(endpoints) {
			dc.Endpoints = append(dc.Endpoints, endpoints[k])
		}
		for _, k := range sortedNames(listens) {
			dc.Listens = append(dc.Listens, listens[k])
		}
		if len(dc.Endpoints)+len(dc.Listens) > 0 {
			out = append(out, dc)
		}
	}
	return out
}

func sortedNames(m map[string]core.Endpoint) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// composeFiles is dockerComposeFile, which is one path or a list of them.
func composeFiles(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, f := range x {
			if s, ok := f.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// keyLine is the line a JSON key is first written on, 0 when it is not found.
func keyLine(content []byte, key string) int {
	at := bytes.Index(content, []byte(strconv.Quote(key)))
	if at < 0 {
		return 0
	}
	return bytes.Count(content[:at], []byte("\n")) + 1
}

// jsonc makes JSON with comments — devcontainer.json is — into JSON: comments and trailing commas out,
// strings untouched, every line kept where it was.
func jsonc(b []byte) []byte {
	var out bytes.Buffer
	inString, escaped := false, false
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case inString:
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out.WriteByte(c)
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				i++
			}
			if i < len(b) {
				out.WriteByte('\n')
			}
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			i += 2
			for i+1 < len(b) && !(b[i] == '*' && b[i+1] == '/') {
				if b[i] == '\n' {
					out.WriteByte('\n')
				}
				i++
			}
			i++
		default:
			out.WriteByte(c)
		}
	}
	return trailingComma.ReplaceAll(out.Bytes(), []byte("$1"))
}

var trailingComma = regexp.MustCompile(`,(\s*[}\]])`)

// listenVar is how a variable that tells a program where to listen is named.
var listenVar = regexp.MustCompile(`(^|_)(ADDR|ADDRESS|LISTEN|BIND|PORT)$`)

// listens reads the addresses an environment tells a program to listen on: a variable named for it
// holding :8080, 0.0.0.0:8080 or [::]:8080 — or, for a port's own variable, 8080. A host that names
// another machine is an address to reach, which endpoints reads; this is a port and no host.
func listens(env map[string]envEntry) []core.Endpoint {
	names := make([]string, 0, len(env))
	for k := range env {
		names = append(names, k)
	}
	sort.Strings(names) // AC-7
	var out []core.Endpoint
	for _, name := range names {
		if !listenVar.MatchString(name) {
			continue
		}
		value := strings.TrimSpace(fmt.Sprint(env[name].Value))
		host, port := "", ""
		if i := strings.LastIndex(value, ":"); i >= 0 {
			host, port = value[:i], value[i+1:] // the last colon: [::]:8080 is [::] and 8080
		} else {
			if !strings.HasSuffix(name, "PORT") {
				continue
			}
			port = value
		}
		if host != "" && host != "0.0.0.0" && host != "[::]" && host != "::" && host != "127.0.0.1" && host != "localhost" {
			continue
		}
		p, err := strconv.Atoi(port)
		if err != nil || p <= 0 || p > 65535 {
			continue
		}
		out = append(out, core.Endpoint{Var: name, Port: p, Prov: env[name].Prov})
	}
	return out
}

// devServers gives each application its development server, where a Vite configuration in its
// directory states one (F-63).
func devServers(root string, apps []core.App) {
	for i := range apps {
		dir := filepath.Join(root, filepath.FromSlash(apps[i].Dir))
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		name, ok := code.ViteConfig(names)
		if !ok {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if s, ok := code.DevServer(content, path.Join(apps[i].Dir, name)); ok {
			apps[i].Serve = &s
		}
	}
}
