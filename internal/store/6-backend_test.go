package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// memBackend stands in for Postgres in tests.
type memBackend struct {
	doc   []byte
	media map[string][]byte
	saves int
}

func newMem() *memBackend { return &memBackend{media: map[string][]byte{}} }

func (m *memBackend) load() ([]byte, error) { return m.doc, nil }
func (m *memBackend) save(b []byte) error   { m.doc = append([]byte(nil), b...); m.saves++; return nil }
func (m *memBackend) putMedia(n string, d []byte) error {
	m.media[n] = d
	return nil
}
func (m *memBackend) getMedia(n string) ([]byte, error) {
	d, ok := m.media[n]
	if !ok {
		return nil, os.ErrNotExist
	}
	return d, nil
}

func TestImportIntoEmptyBackend(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "grambot.json")
	old, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.SetNote(-100, "hi", "hello"); err != nil {
		t.Fatal(err)
	}
	if _, err := old.AddWarn(-100, 7); err != nil {
		t.Fatal(err)
	}
	name, err := old.SaveMedia([]byte("photo-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)

	mem := newMem()
	s, err := openWith(mem, path)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := s.Note(-100, "hi"); !ok || n.Text != "hello" {
		t.Fatalf("note not imported: %+v %v", n, ok)
	}
	if s.Warns(-100, 7) != 1 {
		t.Fatal("warn not imported")
	}
	got, err := s.ReadMedia(name)
	if err != nil || !bytes.Equal(got, []byte("photo-bytes")) {
		t.Fatalf("media not imported: %q %v", got, err)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("import must leave the file untouched")
	}
}

func TestImportRunsOnce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "grambot.json")
	old, _ := Open(path)
	_ = old.SetNote(1, "a", "from file")
	mem := newMem()
	s, err := openWith(mem, path)
	if err != nil {
		t.Fatal(err)
	}
	// Changes after the import live in the backend; a later start must not
	// re-import the old file over them.
	if err := s.SetNote(1, "a", "from db"); err != nil {
		t.Fatal(err)
	}
	s2, err := openWith(mem, path)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := s2.Note(1, "a"); n.Text != "from db" {
		t.Fatalf("db state overwritten: %q", n.Text)
	}
}

func TestImportRejectsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grambot.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	mem := newMem()
	if _, err := openWith(mem, path); err == nil {
		t.Fatal("expected an error")
	}
	if mem.doc != nil {
		t.Fatal("nothing may be written for a broken file")
	}
}

func TestEmptyBackendNoFile(t *testing.T) {
	s, err := openWith(newMem(), filepath.Join(t.TempDir(), "none.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetNote(1, "x", "y"); err != nil {
		t.Fatal(err)
	}
}

// TestPostgresRoundTrip runs against a real database when GRAMBOT_TEST_DATABASE_URL is set.
func TestPostgresRoundTrip(t *testing.T) {
	dsn := os.Getenv("GRAMBOT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("GRAMBOT_TEST_DATABASE_URL not set")
	}
	pg, err := openPG(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.c.query(`DROP TABLE grambot_state, grambot_media`); err != nil {
		t.Fatal(err)
	}
	pg.c.close()
	path := filepath.Join(t.TempDir(), "g.json")
	old, _ := Open(path)
	_ = old.SetNote(5, "n", "imported")
	mname, _ := old.SaveMedia([]byte("m"))
	s, err := OpenPostgres(dsn, path)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := s.Note(5, "n"); n.Text != "imported" {
		t.Fatal("import failed")
	}
	_ = s.SetNote(5, "n2", "live")
	s2, err := OpenPostgres(dsn, path)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := s2.Note(5, "n2"); n.Text != "live" {
		t.Fatal("not persisted")
	}
	if b, err := s2.ReadMedia(mname); err != nil || string(b) != "m" {
		t.Fatal("media")
	}
}

func TestScramRFC7677(t *testing.T) {
	// RFC 7677 test vector, with the nonce fixed.
	s := &scram{pass: "pencil", nonce: "rOprNGfwEbeRWgbNEkqO"}
	s.bare = "n=user,r=" + s.nonce
	got, err := s.next("r=rOprNGfwEbeRWgbNEkqO%hvYDpWUa2RaTCAfuxFIlj)hNlF$k0,s=W22ZaJ0SNY7soEsUEjb6gQ==,i=4096")
	if err != nil {
		t.Fatal(err)
	}
	want := "c=biws,r=rOprNGfwEbeRWgbNEkqO%hvYDpWUa2RaTCAfuxFIlj)hNlF$k0,p=dHzbZapWIk4jUhN+Ute9ytag9zjfMHgsqmmiz7AndVQ="
	if got != want {
		t.Fatalf("proof mismatch:\n%s\n%s", got, want)
	}
	if err := s.verify("v=6rriTRBi23WpRR/wtup+mMhUZUn/dB5nLTJRsjl95G4="); err != nil {
		t.Fatal(err)
	}
}

func TestQuote(t *testing.T) {
	q, err := quote("it's \\ ok")
	if err != nil || q != "'it''s \\ ok'" {
		t.Fatalf("%q %v", q, err)
	}
	if _, err := quote("a\x00b"); err == nil {
		t.Fatal("NUL must be rejected")
	}
	if quoteBytes([]byte{1, 255}) != "'\\x01ff'::bytea" {
		t.Fatal(quoteBytes([]byte{1, 255}))
	}
}
