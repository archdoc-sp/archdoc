package code

import (
	"strconv"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// A web application's development server (F-63). A page that calls /api in development is often
// served by Vite, which forwards it to the API — server: { port: 5173, proxy: { '/api': { target:
// 'http://127.0.0.1:8080' } } }. That forwarding can be the only evidence that the web app calls the
// API. A configuration file is not the application's code, so it is read here on its own, for the
// server's settings and nothing else.

// viteConfigs are the names Vite looks for, in its own order.
var viteConfigs = []string{"vite.config.js", "vite.config.mjs", "vite.config.ts", "vite.config.cjs", "vite.config.mts", "vite.config.cts"}

// ViteConfig is the Vite configuration in an application's directory, when it has one.
func ViteConfig(names []string) (string, bool) {
	have := map[string]bool{}
	for _, n := range names {
		have[n] = true
	}
	for _, n := range viteConfigs {
		if have[n] {
			return n, true
		}
	}
	return "", false
}

// DevServer reads a Vite configuration's server: the port it listens on and the paths it forwards,
// each target a literal — '/api': 'http://localhost:8080' or '/api': { target: … }. A target the
// configuration computes is not a target it states, and is left out.
func DevServer(src []byte, file string) (core.DevServer, bool) {
	lang := "JavaScript"
	if strings.HasSuffix(file, "ts") {
		lang = "TypeScript"
	}
	at := func(n *ts.Node) core.Provenance {
		p := n.StartPoint()
		return core.Provenance{File: file, Line: int(p.Row) + 1, Column: int(p.Column) + 1}
	}
	out := core.DevServer{File: file}
	parse(lang, src, func(root *ts.Node, l *ts.Language) {
		key := func(pair *ts.Node) string {
			if k := pair.ChildByFieldName("key", l); k != nil {
				return unquote(k.Text(src))
			}
			return ""
		}
		value := func(pair *ts.Node) *ts.Node { return pair.ChildByFieldName("value", l) }
		pairs := func(obj *ts.Node) []*ts.Node {
			var ps []*ts.Node
			if obj == nil || obj.Type(l) != "object" {
				return nil
			}
			for i := 0; i < obj.NamedChildCount(); i++ {
				if c := obj.NamedChild(i); c.Type(l) == "pair" {
					ps = append(ps, c)
				}
			}
			return ps
		}
		walk(root, func(n *ts.Node) {
			if n.Type(l) != "pair" || key(n) != "server" {
				return
			}
			for _, setting := range pairs(value(n)) {
				switch key(setting) {
				case "port":
					if v := value(setting); v != nil && v.Type(l) == "number" {
						if p, err := strconv.Atoi(v.Text(src)); err == nil {
							out.Port, out.PortProv = p, at(setting)
						}
					}
				case "proxy":
					for _, fw := range pairs(value(setting)) {
						target, ok := "", false
						if v := value(fw); v != nil {
							if target, ok = literal(v, l, src); !ok {
								for _, opt := range pairs(v) {
									if t := value(opt); key(opt) == "target" && t != nil {
										target, ok = literal(t, l, src)
									}
								}
							}
						}
						if ok && target != "" {
							out.Forwards = append(out.Forwards, core.Forward{Path: key(fw), Target: target, Prov: at(fw)})
						}
					}
				}
			}
		})
	})
	return out, out.Port > 0 || len(out.Forwards) > 0
}
