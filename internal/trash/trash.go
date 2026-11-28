// Package trash moves files into this computer's Trash, where a person can still get them back —
// never deletes them. It is how Remove archdoc's files takes them away (Projects).
package trash

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ErrUnsupported is the answer where archdoc knows no Trash to move files into: not macOS, not Linux.
var ErrUnsupported = errors.New("archdoc can’t move files to the Trash on this system yet")

// Supported reports whether this system has a Trash archdoc knows how to use.
func Supported() bool { return runtime.GOOS == "darwin" || runtime.GOOS == "linux" }

// Move moves each of paths — relative to root, files or folders — into one new folder named name in
// the Trash, each in its place under it, with note beside them saying what they are and how to put
// them back. dir is the Trash; "" is this computer's. If any move fails, those already moved go back
// and nothing has changed. It returns the folder in the Trash.
func Move(dir, root string, paths []string, name, note string, now time.Time) (string, error) {
	system := dir == ""
	if system {
		d, err := home()
		if err != nil {
			return "", err
		}
		dir = d
	}
	files := dir
	if system && runtime.GOOS == "linux" {
		files = filepath.Join(dir, "files")
	}
	if err := os.MkdirAll(files, 0o700); err != nil {
		return "", err
	}
	folder, err := fresh(files, name)
	if err != nil {
		return "", err
	}
	var moved []string
	undo := func() {
		for i := len(moved) - 1; i >= 0; i-- {
			os.Rename(filepath.Join(folder, moved[i]), filepath.Join(root, moved[i]))
		}
		os.RemoveAll(folder) // only what this call made: the folder, its note, empty parents
	}
	for _, p := range paths {
		to := filepath.Join(folder, p)
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			undo()
			return "", err
		}
		if err := os.Rename(filepath.Join(root, p), to); err != nil {
			undo()
			var link *os.LinkError
			if errors.As(err, &link) && strings.Contains(link.Err.Error(), "cross-device") {
				return "", fmt.Errorf("%s is on another disk than the Trash, so its files can’t be moved there; nothing was moved", root)
			}
			return "", fmt.Errorf("moving %s to the Trash: %w; nothing was moved", p, err)
		}
		moved = append(moved, p)
	}
	if note != "" {
		os.WriteFile(filepath.Join(folder, "About these files.txt"), []byte(note), 0o600)
	}
	// Linux's Trash (freedesktop.org) restores what has a record of where it came from.
	if system && runtime.GOOS == "linux" {
		info := filepath.Join(dir, "info", filepath.Base(folder)+".trashinfo")
		if err := os.MkdirAll(filepath.Dir(info), 0o700); err == nil {
			from := (&url.URL{Path: filepath.Join(root, filepath.Base(folder))}).EscapedPath()
			os.WriteFile(info, []byte("[Trash Info]\nPath="+from+"\nDeletionDate="+now.Local().Format("2006-01-02T15:04:05")+"\n"), 0o600)
		}
	}
	return folder, nil
}

// home is this computer's Trash.
func home() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		h, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(h, ".Trash"), nil
	case "linux":
		if d := os.Getenv("XDG_DATA_HOME"); d != "" {
			return filepath.Join(d, "Trash"), nil
		}
		h, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(h, ".local", "share", "Trash"), nil
	}
	return "", ErrUnsupported
}

// fresh makes a new folder named name in dir — "name 2", "name 3"… when the Trash has one already.
func fresh(dir, name string) (string, error) {
	for i := 1; i < 1000; i++ {
		n := name
		if i > 1 {
			n = fmt.Sprintf("%s %d", name, i)
		}
		p := filepath.Join(dir, n)
		if err := os.Mkdir(p, 0o700); err == nil {
			return p, nil
		} else if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("the Trash has too many folders named %s", name)
}
