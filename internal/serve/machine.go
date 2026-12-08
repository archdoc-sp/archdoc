package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/core"
	"github.com/cruzambrociogl/archdoc/internal/recent"
	"github.com/cruzambrociogl/archdoc/internal/semantic"
	"github.com/cruzambrociogl/archdoc/internal/store"
	"github.com/cruzambrociogl/archdoc/internal/system"
)

// One archdoc per machine (decisions, 18 Nov 2026). A bare `archdoc` serves the library — every
// place this machine remembers, Home's handler — and records where in the user's configuration
// folder; a second `archdoc`, in another project, finds it there and opens the project in it instead
// of failing on a taken port. `archdoc restart` stops it and starts it again from the shell it is run
// in, so a key set since is read.
//
// The requests below go to this machine's own archdoc and nowhere else: always 127.0.0.1, never a
// name, so no resolver is asked and nothing leaves the machine. This package is the one the network
// boundary lets serve; reaching outward stays internal/semantic's alone.

// MachinePort is where the library is served when the port is free.
const MachinePort = 7474

// ErrHandedOver ends a library that another archdoc asked to stop — `archdoc restart`.
var ErrHandedOver = errors.New("stopped by archdoc restart")

// Machine is the archdoc serving this machine's library, as it recorded itself.
type Machine struct {
	Port  int       `json:"port"`
	PID   int       `json:"pid"`
	Build string    `json:"build"`
	Since time.Time `json:"since"`
	// Key is whether it was started able to ask a model — a provider's key set, or a local model: a
	// terminal that can say the running archdoc can't, and that archdoc restart there would let it.
	Key bool `json:"key,omitempty"`
	// Keys are the variables of the providers' keys set where it started — their names, never their
	// values — so a terminal with a key the running archdoc lacks can say which. Absent from a record
	// an older archdoc wrote.
	Keys []string `json:"keys"`
}

// URL is the library's address in a browser.
func (m Machine) URL() string { return fmt.Sprintf("http://localhost:%d", m.Port) }

// loopback is the address requests go to: the number, so nothing is looked up.
func (m Machine) loopback() string { return fmt.Sprintf("http://127.0.0.1:%d", m.Port) }

// MachineFile is where the running library records itself. A variable, so a test keeps it out of
// the user's own folder.
var MachineFile = func() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "archdoc", "running.json"), nil
}

// local is a client for this machine's archdoc: short waits, no proxy.
var local = &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}

// Running is the archdoc serving this machine's library, if one answers where it recorded itself —
// as itself: its session says it is the library, with the process id it recorded.
func Running() (Machine, bool) {
	file, err := MachineFile()
	if err != nil {
		return Machine{}, false
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return Machine{}, false
	}
	var m Machine
	if json.Unmarshal(b, &m) != nil || m.Port <= 0 {
		return Machine{}, false
	}
	s, err := m.session()
	if err != nil || s.Mode != "home" || s.PID != m.PID {
		return Machine{}, false
	}
	return m, true
}

type machineSession struct {
	Token string `json:"token"`
	Mode  string `json:"mode"`
	PID   int    `json:"pid"`
}

func (m Machine) session() (machineSession, error) {
	resp, err := local.Get(m.loopback() + "/api/session")
	if err != nil {
		return machineSession{}, err
	}
	defer resp.Body.Close()
	var s machineSession
	if resp.StatusCode != http.StatusOK {
		return s, fmt.Errorf("%s answered %s", m.URL(), resp.Status)
	}
	err = json.NewDecoder(resp.Body).Decode(&s)
	return s, err
}

// Stop asks the running library to stop, as its own page would ask for an action, and waits until
// its port is free for the one that replaces it.
func (m Machine) Stop(ctx context.Context) error {
	s, err := m.session()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.loopback()+"/api/machine/stop", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Origin", m.loopback())
	req.Header.Set(TokenHeader, s.Token)
	resp, err := local.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the archdoc at %s would not stop: %s", m.URL(), resp.Status)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", m.Port), 200*time.Millisecond)
		if err != nil {
			return nil
		}
		c.Close()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return fmt.Errorf("the archdoc at %s said it would stop, and is still there", m.URL())
}

// Busy is what the running archdoc is in the middle of: each update or AI run the app started in it,
// which stopping it would cut off. An archdoc too old to say answers nothing busy.
type Busy struct {
	Name  string    `json:"name"`
	By    string    `json:"by"`
	Doing string    `json:"doing,omitempty"`
	Since time.Time `json:"since"`
}

// Busy asks the running archdoc what it is in the middle of, as its own page would ask.
func (m Machine) Busy(ctx context.Context) ([]Busy, error) {
	s, err := m.session()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.loopback()+"/api/machine/busy", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Origin", m.loopback())
	req.Header.Set(TokenHeader, s.Token)
	resp, err := local.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the archdoc at %s would not say: %s", m.URL(), resp.Status)
	}
	var out struct {
		Busy []Busy `json:"busy"`
	}
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out.Busy, err
}

// busyHere is every remembered repository this process is updating now, by the lock each run holds.
func busyHere() []Busy {
	list, _ := recent.List()
	out := []Busy{}
	for _, p := range list {
		out = append(out, busyIn(p)...)
	}
	return out
}

// busyIn is each repository of a place this process is updating now: the place itself — a
// repository, even one being documented for the first time — and, for a folder of them, each one.
func busyIn(p recent.Place) []Busy {
	roots := []string{p.Path}
	if !system.IsRepo(p.Path) {
		if sys, err := system.Read(p.Path); err == nil {
			for _, r := range sys.Repos {
				roots = append(roots, r.Root)
			}
		}
	}
	var out []Busy
	for _, root := range roots {
		if b, ok := store.Running(root); ok && b.PID == os.Getpid() {
			out = append(out, Busy{Name: filepath.Base(root), By: b.By, Doing: b.Doing, Since: b.Since})
		}
	}
	return out
}

// ServeMachine serves the library as this machine's one archdoc until ctx ends, or until another
// archdoc asks it to stop — then ErrHandedOver. It takes port, or any free one when another program
// has port, and records itself in MachineFile for the next archdoc to find; the record goes when it
// stops, unless a newer one has written its own.
func ServeMachine(ctx context.Context, port int, up Updater, add Adder, rm *Remover, ready func(url string)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var once sync.Once
	var handedOver atomic.Bool
	stop := func() {
		once.Do(func() {
			handedOver.Store(true)
			// After the answer is sent: the page, or the archdoc asking, hears that it is stopping.
			time.AfterFunc(50*time.Millisecond, cancel)
		})
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return err
	}
	m := Machine{Port: ln.Addr().(*net.TCPAddr).Port, PID: os.Getpid(), Build: core.Build().String(), Since: time.Now().UTC(),
		Key: semantic.Ready(), Keys: []string{}}
	for _, p := range semantic.Keyed() {
		m.Keys = append(m.Keys, p.KeyVar)
	}
	if err := record(m); err != nil {
		ln.Close()
		return err
	}
	defer forget(m)
	err = serveOn(ctx, ln, newHome(up, add, rm, stop), func(string) {
		if ready != nil {
			ready(m.URL())
		}
	})
	if err == nil && handedOver.Load() {
		return ErrHandedOver
	}
	return err
}

func record(m Machine) error {
	file, err := MachineFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	tmp := file + "." + strconv.Itoa(m.PID)
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

// forget removes the record if it is still this one's.
func forget(m Machine) {
	file, err := MachineFile()
	if err != nil {
		return
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return
	}
	var now Machine
	if json.Unmarshal(b, &now) == nil && now.PID == m.PID && now.Port == m.Port {
		os.Remove(file)
	}
}

// Address is a place's page in the library: the repository or folder at path, by the id Home gives
// it. path is absolute, as Home remembers it.
func Address(path string) string {
	return "/at/" + recent.ID(path) + "/"
}
