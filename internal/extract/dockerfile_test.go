package extract

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F-59: the program a Dockerfile starts is the last stage's ENTRYPOINT, or failing one its CMD — in
// either form, across continued lines — and a shell is no answer.
func TestTheProgramADockerfileStarts(t *testing.T) {
	cases := []struct {
		name, dockerfile, want string
		line                   int
	}{
		{"exec form", "FROM alpine\nRUN apk add tinyproxy\nUSER nobody\nCMD [\"tinyproxy\", \"-d\"]\n", "tinyproxy", 4},
		{"shell form, a path", "FROM debian\nCMD /usr/sbin/squid -N\n", "squid", 2},
		{"the entrypoint wins", "FROM nginx\nENTRYPOINT [\"/docker-entrypoint.sh\"]\nCMD [\"nginx\", \"-g\", \"daemon off;\"]\n", "docker-entrypoint.sh", 2},
		{"the last stage runs", "FROM golang AS build\nCMD [\"go\", \"build\"]\n\nFROM alpine\n# the image that runs\nCMD [\"weed\", \"server\"]\n", "weed", 6},
		{"continued", "FROM alpine\nCMD [\"haproxy\", \\\n     \"-f\", \"/etc/haproxy.cfg\"]\n", "haproxy", 2},
		{"a shell says nothing", "FROM alpine\nCMD sh -c \"tinyproxy -d\"\n", "", 0},
		{"no command", "FROM postgres:16\n", "", 0},
	}
	for _, c := range cases {
		file := filepath.Join(t.TempDir(), "Dockerfile")
		os.WriteFile(file, []byte(c.dockerfile), 0o644)
		name, line, _ := program(file)
		if name != c.want || line != c.line {
			t.Errorf("%s: got %q at %d, want %q at %d", c.name, name, line, c.want, c.line)
		}
	}
}

// F-59: a service the deployed Compose file builds records what its Dockerfile starts, cited there;
// a service that pulls an image does not.
func TestABuiltServiceRecordsTheProgramItRuns(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "egress"), 0o755)
	os.WriteFile(filepath.Join(root, "compose.yaml"), []byte(
		"services:\n  proxy:\n    build: egress\n  db:\n    image: postgres:16\n"), 0o644)
	os.WriteFile(filepath.Join(root, "egress", "Dockerfile"), []byte(
		"FROM alpine\nRUN apk add tinyproxy\nCMD [\"tinyproxy\", \"-d\"]\n"), 0o644)
	fs, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range fs.Services {
		switch s.Name {
		case "proxy":
			if s.Runs == nil || s.Runs.Name != "tinyproxy" || s.Runs.Prov.String() != "egress/Dockerfile:3" {
				t.Errorf("proxy runs %+v, want tinyproxy at egress/Dockerfile:3", s.Runs)
			}
		case "db":
			if s.Runs != nil {
				t.Errorf("a pulled image says what it is itself: %+v", s.Runs)
			}
		}
	}
}

// F-60: a service's environment gives the names it sets, in order, each at its line — and no value.
func TestAServiceKeepsTheNamesItsEnvironmentSets(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "compose.yaml"), []byte(
		"services:\n  worker:\n    image: example/worker\n    environment:\n      DATABASE_URL: postgres://u:secret@db:5432/x\n      ANTHROPIC_API_KEY: sk-not-a-real-key\n"), 0o644)
	fs, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range fs.Services[0].Vars {
		got = append(got, v.Name+"@"+v.Prov.String())
	}
	want := "ANTHROPIC_API_KEY@compose.yaml:6 DATABASE_URL@compose.yaml:5"
	if strings.Join(got, " ") != want {
		t.Errorf("got %v, want %s", got, want)
	}
	b, _ := json.Marshal(fs.Services[0])
	if strings.Contains(string(b), "sk-not-a-real-key") || strings.Contains(string(b), "secret") {
		t.Errorf("a value reached the facts: %s", b)
	}
}

// F-61: NO_PROXY's hosts, as written, lower-cased — either spelling.
func TestNoProxyHostsAreKept(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "compose.yaml"), []byte(
		"services:\n  worker:\n    image: example/worker\n    environment:\n      HTTPS_PROXY: http://proxy:8888\n      no_proxy: \" Postgres, seaweedfs ,.internal\"\n"), 0o644)
	fs, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(fs.Services[0].Bypass, ","); got != "postgres,seaweedfs,.internal" {
		t.Errorf("bypass %q", got)
	}
}
