package serve

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cruzambrociogl/archdoc/internal/recent"
	"github.com/cruzambrociogl/archdoc/internal/store"
)

// This machine's one archdoc records where it is, is found there as itself, and stops when another
// asks — `archdoc restart` — ending with ErrHandedOver and taking its record with it.
func TestTheMachineIsFoundAndHandsOver(t *testing.T) {
	file, was := filepath.Join(t.TempDir(), "running.json"), MachineFile
	MachineFile = func() (string, error) { return file, nil }
	t.Cleanup(func() { MachineFile = was })

	if _, ok := Running(); ok {
		t.Fatal("found an archdoc before one started")
	}
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- ServeMachine(context.Background(), 0, nil, nil, nil, func(url string) { ready <- url })
	}()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("the machine did not start: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("the machine did not start")
	}

	m, ok := Running()
	if !ok {
		t.Fatal("the running machine was not found")
	}
	if m.PID != os.Getpid() || m.Port == 0 {
		t.Errorf("found %+v, want this process on a port", m)
	}
	if err := m.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrHandedOver) {
			t.Errorf("ServeMachine ended with %v, want ErrHandedOver", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the machine did not stop")
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Errorf("the record is still there after stopping: %v", err)
	}
	if _, ok := Running(); ok {
		t.Error("a stopped machine is still found")
	}
}

// A record left by an archdoc that is gone — a crash, a reboot — finds nothing.
func TestAStaleRecordFindsNothing(t *testing.T) {
	file, was := filepath.Join(t.TempDir(), "running.json"), MachineFile
	MachineFile = func() (string, error) { return file, nil }
	t.Cleanup(func() { MachineFile = was })
	if err := record(Machine{Port: 1, PID: 99999, Build: "dev"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := Running(); ok {
		t.Error("a record of nothing listening was taken for a running archdoc")
	}
}

// The running archdoc says whether it has a key — a terminal with one can say it doesn't — and what
// it is in the middle of, so archdoc restart asks before cutting an update off.
func TestTheMachineSaysItsKeyAndWhatItIsDoing(t *testing.T) {
	file, was := filepath.Join(t.TempDir(), "running.json"), MachineFile
	MachineFile = func() (string, error) { return file, nil }
	t.Cleanup(func() { MachineFile = was })
	list, wasList := filepath.Join(t.TempDir(), "recent.json"), recent.File
	recent.File = func() (string, error) { return list, nil }
	t.Cleanup(func() { recent.File = wasList })
	t.Setenv(keyVar, "not-a-real-key")
	t.Setenv("GEMINI_API_KEY", "not-a-real-key-either")

	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := recent.Touch(repo, time.Now()); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	ready, done := make(chan string, 1), make(chan error, 1)
	go func() { done <- ServeMachine(ctx, 0, nil, nil, nil, func(url string) { ready <- url }) }()
	// Stopped, and its record gone, before the cleanups put the files back.
	defer func() { cancel(); <-done }()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("the machine did not start")
	}
	m, ok := Running()
	if !ok || !m.Key {
		t.Fatalf("found %+v, %v — want it running, with its key", m, ok)
	}
	// Which keys, by their variables — never a value.
	if strings.Join(m.Keys, " ") != "ANTHROPIC_API_KEY GEMINI_API_KEY" {
		t.Errorf("its keys: %v", m.Keys)
	}
	if b, _ := os.ReadFile(file); strings.Contains(string(b), "not-a-real-key") {
		t.Errorf("a key's value is in the record: %s", b)
	}

	if busy, err := m.Busy(ctx); err != nil || len(busy) != 0 {
		t.Fatalf("idle: busy %v, %v", busy, err)
	}
	lock, err := store.Take(ctx, repo, "the app", nil)
	if err != nil {
		t.Fatal(err)
	}
	busy, err := m.Busy(ctx)
	lock.Release()
	if err != nil || len(busy) != 1 || busy[0].Name != filepath.Base(repo) || busy[0].By != "the app" {
		t.Errorf("updating: busy %+v, %v — want the repository, by the app", busy, err)
	}
}
