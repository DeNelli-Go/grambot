package store

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
)

// backend is where the store keeps its state: the JSON file (default) or a
// Postgres database. The in-memory model is the same either way.
type backend interface {
	// load returns the saved state, or nil when nothing was saved yet.
	load() ([]byte, error)
	save(b []byte) error
	putMedia(name string, data []byte) error
	getMedia(name string) ([]byte, error)
}

type fileBackend struct{ path string }

func (f fileBackend) load() ([]byte, error) {
	b, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

func (f fileBackend) save(b []byte) error { return os.WriteFile(f.path, b, 0o600) }

func (f fileBackend) mediaDir() string { return filepath.Join(filepath.Dir(f.path), "media") }

func (f fileBackend) putMedia(name string, data []byte) error {
	if err := os.MkdirAll(f.mediaDir(), 0o700); err != nil {
		return err
	}
	full := filepath.Join(f.mediaDir(), name)
	if _, err := os.Stat(full); err == nil {
		return nil
	}
	return os.WriteFile(full, data, 0o600)
}

func (f fileBackend) getMedia(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(f.mediaDir(), name))
}

// pgBackend keeps the whole state as one jsonb row plus a media table.
type pgBackend struct{ c *pgConn }

const pgSchema = `
CREATE TABLE IF NOT EXISTS grambot_state (
	id         integer PRIMARY KEY CHECK (id = 1),
	doc        jsonb NOT NULL,
	updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS grambot_media (
	name       text PRIMARY KEY,
	data       bytea NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
)`

func openPG(dsn string) (*pgBackend, error) {
	c, err := newPGConn(dsn)
	if err != nil {
		return nil, err
	}
	if _, err := c.query(pgSchema); err != nil {
		c.close()
		return nil, err
	}
	return &pgBackend{c: c}, nil
}

func (p *pgBackend) load() ([]byte, error) {
	rows, err := p.c.query(`SELECT doc::text FROM grambot_state WHERE id = 1`)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0][0], nil
}

func (p *pgBackend) save(b []byte) error {
	q, err := quote(string(b))
	if err != nil {
		return err
	}
	_, err = p.c.query(`INSERT INTO grambot_state (id, doc) VALUES (1, ` + q + `::jsonb)
		ON CONFLICT (id) DO UPDATE SET doc = EXCLUDED.doc, updated_at = now()`)
	return err
}

func (p *pgBackend) putMedia(name string, data []byte) error {
	q, err := quote(name)
	if err != nil {
		return err
	}
	_, err = p.c.query(`INSERT INTO grambot_media (name, data) VALUES (` + q + `, ` + quoteBytes(data) + `)
		ON CONFLICT (name) DO NOTHING`)
	return err
}

func (p *pgBackend) getMedia(name string) ([]byte, error) {
	q, err := quote(name)
	if err != nil {
		return nil, err
	}
	rows, err := p.c.query(`SELECT encode(data, 'hex') FROM grambot_media WHERE name = ` + q)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, os.ErrNotExist
	}
	return hex.DecodeString(string(rows[0][0]))
}

// OpenPostgres opens the store on a Postgres database. When the database is
// empty it imports the JSON file at importPath (and the media beside it), once.
// The file is left untouched as a backup. A database that already has state is
// never overwritten by the file.
func OpenPostgres(dsn, importPath string) (*Store, error) {
	pg, err := openPG(dsn)
	if err != nil {
		return nil, err
	}
	return openWith(pg, importPath)
}

func openWith(be backend, importPath string) (*Store, error) {
	b, err := be.load()
	if err != nil {
		return nil, err
	}
	if b == nil && importPath != "" {
		if err := importFile(be, importPath); err != nil {
			return nil, err
		}
		if b, err = be.load(); err != nil {
			return nil, err
		}
	}
	return newStore(be, importPath, b)
}

// importFile copies the JSON file and its media into an empty backend.
func importFile(be backend, path string) error {
	fb := fileBackend{path: path}
	b, err := fb.load()
	if err != nil || len(b) == 0 {
		return err
	}
	// Refuse to import a file that does not parse.
	var probe data
	if err := jsonUnmarshal(b, &probe); err != nil {
		return err
	}
	if ents, err := os.ReadDir(fb.mediaDir()); err == nil {
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			m, err := fb.getMedia(e.Name())
			if err != nil {
				return err
			}
			if err := be.putMedia(e.Name(), m); err != nil {
				return err
			}
		}
	}
	// State goes last, so a half-finished import is retried next start.
	return be.save(b)
}
