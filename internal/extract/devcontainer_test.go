package extract

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// F-62: a Dev Container attached to a Compose service gives the programs run inside it that service's
// environment — the files merged in order, each value cited where it is written, comments and
// trailing commas no obstacle — and the addresses it tells a program to listen on.
func TestADevContainerGivesItsServicesEnvironment(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".devcontainer"), 0o755)
	write := func(rel, content string) {
		os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644)
	}
	write("compose.yaml", "services:\n  postgres:\n    image: postgres:18\n  mailpit:\n    image: axllent/mailpit\n  workspace:\n    image: example/dev\n    environment:\n      DATABASE_URL: postgres://u:p@old:5432/x\n")
	write(".devcontainer/compose.devcontainer.yaml", "services:\n  workspace:\n    build: .devcontainer\n    environment:\n      DATABASE_URL: postgres://shop:shop@postgres:5432/shop\n      API_ADDR: :8080\n      MAIL_SMTP: mailpit:1025\n      APP_URL: http://localhost:5173\n")
	write(".devcontainer/devcontainer.json", "{\n  // the editor's own\n  \"name\": \"x\",\n  \"dockerComposeFile\": [\"../compose.yaml\", \"compose.devcontainer.yaml\"],\n  /* where it runs */\n  \"service\": \"workspace\",\n  \"forwardPorts\": [8080, \"mailpit:8025\"],\n}\n")

	got := DevContainers(root)
	if len(got) != 1 {
		t.Fatalf("got %d Dev Containers: %+v", len(got), got)
	}
	dc := got[0]
	if dc.Service != "workspace" || dc.Prov.String() != ".devcontainer/devcontainer.json:6" {
		t.Errorf("service %q at %s", dc.Service, dc.Prov)
	}
	var eps []string
	for _, e := range dc.Endpoints {
		eps = append(eps, e.Var+"="+e.Scheme+"://"+e.Host+":"+strconv.Itoa(e.Port)+"@"+e.Prov.String())
	}
	want := "DATABASE_URL=postgres://postgres:5432@.devcontainer/compose.devcontainer.yaml:5 MAIL_SMTP=smtp://mailpit:1025@.devcontainer/compose.devcontainer.yaml:7"
	if strings.Join(eps, " ") != want {
		t.Errorf("endpoints:\n  %s\nwant\n  %s", strings.Join(eps, " "), want)
	}
	if len(dc.Listens) != 1 || dc.Listens[0].Var != "API_ADDR" || dc.Listens[0].Port != 8080 {
		t.Errorf("listens %+v", dc.Listens)
	}
}

// F-62: what an environment tells a program to listen on, and what it does not.
func TestListenAddresses(t *testing.T) {
	env := map[string]envEntry{
		"API_ADDR":     {Value: ":8080"},
		"ADMIN_LISTEN": {Value: "0.0.0.0:9000"},
		"PORT":         {Value: 3000},
		"METRICS_BIND": {Value: "[::]:9090"},
		"REDIS_ADDR":   {Value: "redis:6379"}, // an address to reach, not one to listen on
		"DEBUG_PORT":   {Value: "not-a-port"},
		"PASSWORD":     {Value: ":1234"},
	}
	var got []string
	for _, e := range listens(env) {
		got = append(got, e.Var)
	}
	if strings.Join(got, ",") != "ADMIN_LISTEN,API_ADDR,METRICS_BIND,PORT" {
		t.Errorf("got %v", got)
	}
}

// F-62: host:port in a variable named for an address or a mail server is an endpoint; a listen
// address and the machine itself are not.
func TestAddressVariables(t *testing.T) {
	for _, c := range []struct {
		name, value, want string
	}{
		{"MAIL_SMTP", "mailpit:1025", "smtp mailpit 1025"},
		{"REDIS_ADDR", "redis:6379", " redis 6379"},
		{"SMTP", "smtp.example.com", "smtp smtp.example.com 0"},
		{"API_ADDR", ":8080", ""},
		{"LISTEN_ADDRESS", "0.0.0.0:80", ""},
		{"CACHE_ADDR", "localhost:6379", ""},
		{"SOME_ADDR", "true", ""},
	} {
		ep, ok := parseEndpoint(c.name, c.value, nil)
		got := ""
		if ok {
			got = ep.Scheme + " " + ep.Host + " " + strconv.Itoa(ep.Port)
		}
		if got != c.want {
			t.Errorf("%s=%s: %q, want %q", c.name, c.value, got, c.want)
		}
	}
}

// F-63: an application whose directory holds a Vite configuration has its development server.
func TestAWebAppHasItsDevServer(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "web", "src"), 0o755)
	write := func(rel, content string) {
		os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644)
	}
	write("web/package.json", `{"name": "@acme/web", "dependencies": {"react": "19.0.0"}, "devDependencies": {"vite": "7.0.0"}}`)
	write("web/src/main.tsx", "export const x = 1\n")
	write("web/vite.config.ts", "export default {\n  server: {\n    port: 5173,\n    proxy: { '/api': 'http://127.0.0.1:8080' },\n  },\n}\n")
	fs, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range fs.Apps {
		if a.Dir != "web" {
			continue
		}
		if a.Serve == nil || a.Serve.Port != 5173 || len(a.Serve.Forwards) != 1 || a.Serve.Forwards[0].Prov.String() != "web/vite.config.ts:4" {
			t.Errorf("serve %+v", a.Serve)
		}
		return
	}
	t.Fatalf("no web app found: %+v", fs.Apps)
}
