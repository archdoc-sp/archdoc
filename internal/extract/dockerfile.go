package extract

import (
	"bufio"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// What a service built rather than pulled runs (F-59). An image names what it is — postgres:16 is
// PostgreSQL — but a service the repository builds names only a directory: a proxy built FROM alpine
// with tinyproxy installed on top says nothing of what it is. Its Dockerfile's command says what
// starts: CMD ["tinyproxy", "-d", …]. That line is the evidence; what tinyproxy is, the catalog says.

// runs records, for each service the deployed Compose file builds, the program its Dockerfile
// starts. A build stated in the deployed file itself wins over one another Compose file states.
func runs(root, chosen string, services []core.Service, bs []build) {
	files := map[string]string{}
	for _, b := range bs {
		if _, seen := files[b.service]; !seen || b.prov.File == chosen {
			files[b.service] = b.dockerfile
		}
	}
	for i := range services {
		s := &services[i]
		file, ok := files[s.Name]
		if s.Image != "" || !ok {
			continue
		}
		if name, line, ok := program(filepath.Join(root, filepath.FromSlash(file))); ok {
			s.Runs = &core.Program{Name: name, Prov: core.Provenance{File: file, Line: line}}
		}
	}
}

// shells start another command rather than being the program: sh -c "…" says nothing archdoc can
// read without guessing at the string, so nothing is said.
var shells = map[string]bool{"sh": true, "bash": true, "ash": true, "dash": true, "zsh": true, "exec": true, "env": true}

// program reads the last stage of a Dockerfile — the image that runs — for the executable its
// ENTRYPOINT names, or failing one its CMD, and the line that names it. The exec form,
// ["tinyproxy", "-d"], and the shell form, tinyproxy -d, both name it first.
func program(file string) (name string, line int, ok bool) {
	f, err := os.Open(file)
	if err != nil {
		return "", 0, false
	}
	defer f.Close()

	var entry, cmd string
	var entryLine, cmdLine int
	sc := bufio.NewScanner(f)
	n, start, joined := 0, 0, ""
	for sc.Scan() {
		n++
		text := strings.TrimSpace(sc.Text())
		if joined == "" {
			if text == "" || strings.HasPrefix(text, "#") {
				continue
			}
			start = n
		}
		// A backslash at the end continues the instruction on the next line.
		if strings.HasSuffix(text, "\\") {
			joined += strings.TrimSuffix(text, "\\") + " "
			continue
		}
		joined += text
		instruction, rest, _ := strings.Cut(joined, " ")
		joined = ""
		switch strings.ToUpper(instruction) {
		case "FROM": // a new stage: what an earlier one starts is not what runs
			entry, cmd, entryLine, cmdLine = "", "", 0, 0
		case "ENTRYPOINT":
			entry, entryLine = strings.TrimSpace(rest), start
		case "CMD":
			cmd, cmdLine = strings.TrimSpace(rest), start
		}
	}
	for _, c := range []struct {
		text string
		line int
	}{{entry, entryLine}, {cmd, cmdLine}} {
		if c.text == "" {
			continue
		}
		first := firstWord(c.text)
		if first == "" || shells[path.Base(first)] {
			return "", 0, false
		}
		return path.Base(first), c.line, true
	}
	return "", 0, false
}

// firstWord is the executable of a command in either form.
func firstWord(command string) string {
	if strings.HasPrefix(command, "[") {
		var argv []string
		if json.Unmarshal([]byte(command), &argv) != nil || len(argv) == 0 {
			return ""
		}
		return argv[0]
	}
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
