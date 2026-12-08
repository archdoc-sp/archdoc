// Package store keeps every model archdoc has produced for a repository, so a later run can
// answer *what changed* rather than only *what is*.
//
// The engine is SQLite through modernc.org/sqlite — a pure-Go implementation with no cgo. That
// is not a preference: cgo would cost the single static binary and cross-compilation, which are
// the reasons the tool can be handed to someone as one file.
//
// **What is durable, and what is a cache.** The database is a local index, not the archive. The
// durable record is `model.json`, committed alongside the documentation, at each commit — so the
// model as of any revision is already stored by the thing designed for storing revisions. Losing
// `.archdoc/history.db` costs speed and nothing else; it can be rebuilt by regenerating. That is
// why it is not something to commit: a binary file in git conflicts on every parallel run and
// diffs as noise.
package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/cruzambrociogl/archdoc/internal/core"
)

// File is where history lives, relative to the repository being documented.
const File = ".archdoc/history.db"

// Version is one model, as it stood at one run.
type Version struct {
	ID          int64
	CreatedAt   time.Time
	Commit      string // the scanned repository's revision, when it had one (MEM-01)
	Source      string // the configuration file the model came from
	Tool        string
	Fingerprint string // content hash of the model, which is what makes a no-op run detectable
	Model       core.Model

	// Layouts are the positions computed for this version's views, keyed by view name. Stored
	// so an unchanged architecture is drawn from the same coordinates every time, rather than
	// laid out again (VIE-04). Empty for versions recorded before layouts existed.
	Layouts map[string]core.Layout
}

// Store is history for one repository.
type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS versions (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	created_at  TEXT    NOT NULL,
	commit_sha  TEXT    NOT NULL DEFAULT '',
	source      TEXT    NOT NULL DEFAULT '',
	tool        TEXT    NOT NULL DEFAULT '',
	fingerprint TEXT    NOT NULL,
	model       TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS versions_created_at ON versions (created_at);
`

// Open prepares history for a repository, creating the database if it is not there yet.
func Open(root string) (*Store, error) {
	path := filepath.Join(root, File)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return open(path)
}

// Memory opens a database that never touches disk. Tests use it; so could a caller that wants a
// model checked without leaving anything behind.
func Memory() (*Store, error) { return open(":memory:") }

func open(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	// Single writer, and the whole point of an embedded engine is that there is no second
	// process to coordinate with.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("creating schema: %w", err)
	}
	// The run log (AC-8). CREATE IF NOT EXISTS, so a history file from before egress reporting
	// gains the table on open and loses nothing.
	if _, err := db.Exec(runsSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("creating the run log: %w", err)
	}
	if _, err := db.Exec(answersSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("creating the remembered answers: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("upgrading history: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// migrate brings a history database written by an older archdoc up to date. Additive only: a
// column is added, never removed or rewritten, so older versions keep everything they had.
func migrate(db *sql.DB) error {
	for _, c := range []struct{ table, column, def string }{
		{"versions", "layouts", `TEXT NOT NULL DEFAULT ''`},
		{"runs", "provider", `TEXT NOT NULL DEFAULT ''`},
	} {
		has, err := columns(db, c.table)
		if err != nil {
			return err
		}
		if !has[c.column] {
			if _, err := db.Exec(`ALTER TABLE ` + c.table + ` ADD COLUMN ` + c.column + ` ` + c.def); err != nil {
				return err
			}
		}
	}
	return nil
}

// columns are the names of table's columns.
func columns(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	has := map[string]bool{}
	for rows.Next() {
		var (
			cid, notnull, pk int
			name, typ        string
			dflt             sql.NullString
		)
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		has[name] = true
	}
	return has, rows.Err()
}

// Fingerprint is the content hash that decides whether a model is a new version. Exported so a
// caller can ask "is this architecture unchanged?" before doing work — laying it out, say — that
// an unchanged architecture has already had done.
//
// It hashes the architecture, not the model's encoding: what each element and relationship is and
// states, without the provenance that cites it. Two consequences, both deliberate (F-50). A field
// added to the model's schema no longer mints a version for every repository on its next run; and
// a citation whose line moved, because someone edited around it, is not a change of architecture.
// A field that does carry architecture must be added here when it is added to the model.
func Fingerprint(m core.Model) (string, error) {
	type node struct {
		ID, Name, Kind, Description, Technology, Evidence, Parent, Dir string
		Networks                                                       []string
	}
	type edge struct {
		From, To, Label, Technology string
		Traffic                     bool
	}
	type column struct {
		Name, Type, References string
		Primary, Nullable      bool
	}
	type network struct {
		Name     string
		Internal bool
	}
	// What the code declares is architecture too: a route or a column that appears is a change a
	// reader looks for. Where it is declared is not — a route moved to another line is the same route.
	arch := struct {
		Name     string
		Nodes    []node
		Edges    []edge
		Networks []network
		Entries  []string            `json:",omitempty"`
		Columns  map[string][]column `json:",omitempty"`
		// What the system is said to be for, when something says it.
		Description string `json:",omitempty"`
	}{Name: m.Name, Description: m.Description}
	for _, e := range m.Entries {
		arch.Entries = append(arch.Entries, e.ID)
	}
	for _, n := range m.Nodes {
		for _, c := range n.Columns {
			if arch.Columns == nil {
				arch.Columns = map[string][]column{}
			}
			arch.Columns[n.ID] = append(arch.Columns[n.ID], column{c.Name, c.Type, c.References, c.Primary, c.Nullable})
		}
	}
	for _, n := range m.Nodes {
		// An empty list and no list are the same architecture. They are not the same JSON, and a
		// stored model comes back with the second where a fresh one has the first — which made
		// every run of a repository with a service on no network a new version.
		networks := n.Networks
		if len(networks) == 0 {
			networks = nil
		}
		arch.Nodes = append(arch.Nodes, node{n.ID, n.Name, string(n.Kind), n.Description, n.Technology, string(n.Evidence), n.Parent, n.Dir, networks})
	}
	for _, e := range m.Edges {
		arch.Edges = append(arch.Edges, edge{e.From, e.To, e.Label, e.Technology, e.Traffic})
	}
	for _, nw := range m.Networks {
		arch.Networks = append(arch.Networks, network{nw.Name, nw.Internal})
	}
	encoded, err := json.Marshal(arch)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

// Save records a model, unless the latest version already holds this architecture.
//
// A run that changes nothing does not create a version. That is what keeps history meaningful:
// with AC-7 guaranteeing byte-identical output across runs, recording every run would fill the
// log with entries that differ in nothing but their timestamp, and a diff between two of them
// would be empty. `changed` reports which happened.
//
// A run that finds the same architecture still refreshes what the latest version carries about
// it — its citations, its layouts, the commit they are true at — so the evidence a reader follows
// is the current one, and a layout computed by a newer engine is kept (F-51). The version keeps its
// number and the time it was first recorded.
func (s *Store) Save(m core.Model, layouts map[string]core.Layout, commit, tool string) (id int64, changed bool, err error) {
	encoded, err := json.Marshal(m)
	if err != nil {
		return 0, false, err
	}
	fingerprint, err := Fingerprint(m)
	if err != nil {
		return 0, false, err
	}
	laid, err := json.Marshal(layouts)
	if err != nil {
		return 0, false, err
	}

	latest, err := s.Latest()
	if err != nil {
		return 0, false, err
	}
	// The latest version's fingerprint is recomputed from its model rather than read from the
	// column, so a change to what counts as architecture never mints a version by itself.
	same := false
	if latest != nil {
		was, err := Fingerprint(latest.Model)
		if err != nil {
			return 0, false, err
		}
		same = was == fingerprint
	}
	if same {
		if layouts == nil {
			// A caller with no layouts (a scan, a test) keeps the stored ones.
			laid, err = json.Marshal(latest.Layouts)
			if err != nil {
				return 0, false, err
			}
		}
		_, err = s.db.Exec(`UPDATE versions SET commit_sha = ?, tool = ?, fingerprint = ?, model = ?, layouts = ? WHERE id = ?`,
			commit, tool, fingerprint, string(encoded), string(laid), latest.ID)
		return latest.ID, false, err
	}

	res, err := s.db.Exec(
		`INSERT INTO versions (created_at, commit_sha, source, tool, fingerprint, model, layouts)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		time.Now().UTC().Format(time.RFC3339), commit, m.Source, tool, fingerprint, string(encoded), string(laid),
	)
	if err != nil {
		return 0, false, err
	}

	id, err = res.LastInsertId()
	return id, true, err
}

// LatestCommit is the latest version's number and the commit it documents — the last one read, since
// a run that finds the same architecture moves it forward (Save) — without reading its model: cheap
// enough to ask every few seconds. Zero and empty when there is no history yet.
func (s *Store) LatestCommit() (int64, string, error) {
	var id int64
	var commit string
	err := s.db.QueryRow(`SELECT id, commit_sha FROM versions ORDER BY id DESC LIMIT 1`).Scan(&id, &commit)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", nil
	}
	return id, commit, err
}

// Latest returns the most recent version, or nil when there is no history yet.
func (s *Store) Latest() (*Version, error) {
	return s.one(`SELECT id, created_at, commit_sha, source, tool, fingerprint, model, layouts
	              FROM versions ORDER BY id DESC LIMIT 1`)
}

// Get returns one version by id (MEM-03).
func (s *Store) Get(id int64) (*Version, error) {
	return s.one(`SELECT id, created_at, commit_sha, source, tool, fingerprint, model, layouts
	              FROM versions WHERE id = ?`, id)
}

// Versions lists history, newest first. The model is not decoded: a listing wants dates and
// commits, and decoding every model to print a table would be work nobody asked for.
func (s *Store) Versions(limit int) ([]Version, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := s.db.Query(
		`SELECT id, created_at, commit_sha, source, tool, fingerprint
		 FROM versions ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Version
	for rows.Next() {
		var (
			v         Version
			createdAt string
		)
		if err := rows.Scan(&v.ID, &createdAt, &v.Commit, &v.Source, &v.Tool, &v.Fingerprint); err != nil {
			return nil, err
		}
		v.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) one(query string, args ...any) (*Version, error) {
	var (
		v         Version
		createdAt string
		encoded   string
		laid      string
	)

	err := s.db.QueryRow(query, args...).Scan(
		&v.ID, &createdAt, &v.Commit, &v.Source, &v.Tool, &v.Fingerprint, &encoded, &laid)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	v.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if err := json.Unmarshal([]byte(encoded), &v.Model); err != nil {
		return nil, fmt.Errorf("version %d: %w", v.ID, err)
	}
	if laid != "" {
		if err := json.Unmarshal([]byte(laid), &v.Layouts); err != nil {
			return nil, fmt.Errorf("version %d layouts: %w", v.ID, err)
		}
	}
	return &v, nil
}
