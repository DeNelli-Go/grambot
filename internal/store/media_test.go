package store

import (
	"path/filepath"
	"testing"
)

func TestFilterMedia(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	file, err := s.SaveMedia([]byte("pixels"))
	if err != nil {
		t.Fatal(err)
	}
	again, _ := s.SaveMedia([]byte("pixels"))
	if again != file {
		t.Fatal("same content should map to one file")
	}
	md := Media{Kind: "photo", File: file, Mime: "image/jpeg"}
	if err := s.SetFilterMedia(-1, "hi", "caption", md); err != nil {
		t.Fatal(err)
	}
	got, ok := s.FilterMedia(-1, "hi")
	if !ok || got != md {
		t.Fatalf("media lost: %+v", got)
	}
	if r, _ := s.Filter(-1, "hi"); r != "caption" {
		t.Fatalf("caption = %q", r)
	}
	data, err := s.ReadMedia(file)
	if err != nil || string(data) != "pixels" {
		t.Fatalf("read back: %q %v", data, err)
	}
	if _, err := s.ReadMedia("../db.json"); err == nil {
		t.Fatal("path traversal must be refused")
	}
	// survives a reopen
	s2, _ := Open(s.path)
	if _, ok := s2.FilterMedia(-1, "hi"); !ok {
		t.Fatal("media filter not persisted")
	}
	// a plain /filter on the same word drops the media
	if err := s.SetFilter(-1, "hi", "text only"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.FilterMedia(-1, "hi"); ok {
		t.Fatal("media should be cleared by a text filter")
	}
	s.SetFilterMedia(-1, "x", "", md)
	if ok, _ := s.DeleteFilter(-1, "x"); !ok {
		t.Fatal("delete failed")
	}
	if _, ok := s.FilterMedia(-1, "x"); ok {
		t.Fatal("media should be deleted with the filter")
	}
}
