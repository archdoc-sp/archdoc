package code

import (
	"strconv"
	"strings"
	"testing"
)

// F-63: a Vite configuration's server — the port it listens on, and each path it forwards whose
// target is a literal, in either form; a computed target is not stated, and is left out.
func TestAViteServerSaysWhereItForwards(t *testing.T) {
	src := []byte(`import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const upstream = process.env.UPSTREAM

export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8080', rewrite: (p) => p.replace(/^\/api/, '') },
      '/ws': 'ws://localhost:8081',
      '/other': { target: upstream },
    },
  },
})
`)
	s, ok := DevServer(src, "web/vite.config.ts")
	if !ok || s.Port != 5173 || s.PortProv.Line != 10 {
		t.Fatalf("port %d at %d (%v)", s.Port, s.PortProv.Line, ok)
	}
	var got []string
	for _, f := range s.Forwards {
		got = append(got, f.Path+"→"+f.Target+"@"+f.Prov.File+":"+strconv.Itoa(f.Prov.Line))
	}
	if want := "/api→http://127.0.0.1:8080@web/vite.config.ts:13 /ws→ws://localhost:8081@web/vite.config.ts:14"; strings.Join(got, " ") != want {
		t.Errorf("forwards %v, want %s", got, want)
	}
	if _, ok := DevServer([]byte("export default { plugins: [] }\n"), "vite.config.js"); ok {
		t.Error("a configuration with no server states none")
	}
	if name, ok := ViteConfig([]string{"package.json", "vite.config.ts", "vite.config.js"}); !ok || name != "vite.config.js" {
		t.Errorf("chose %q: Vite looks for vite.config.js first", name)
	}
}
