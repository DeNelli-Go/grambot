package store

import (
	"encoding/json"
	"testing"
)

func TestResetAndExport(t *testing.T) {
	s := openTmp(t)
	s.SetNote(-1, "a", "hello")
	s.SetNote(-2, "b", "other")
	s.SetFilter(-1, "x", "y")
	s.AddWarn(-1, 5)
	s.Approve(-1, 9)
	raw, err := s.ExportChat(-1)
	if err != nil {
		t.Fatal(err)
	}
	var bk ChatBackup
	if err := json.Unmarshal(raw, &bk); err != nil || bk.Notes["a"].Text != "hello" || bk.Filters["x"] != "y" || len(bk.Approved) != 1 {
		t.Fatalf("backup: %v %+v", err, bk)
	}
	if n, _ := s.ClearNotes(-1); n != 1 {
		t.Fatal("ClearNotes count")
	}
	if n, _ := s.ClearNotes(-1); n != 0 {
		t.Fatal("second ClearNotes")
	}
	s.SetNote(-1, "a", "again")
	if err := s.ResetChat(-1); err != nil {
		t.Fatal(err)
	}
	if len(s.Notes(-1)) != 0 || len(s.Filters(-1)) != 0 || s.Warns(-1, 5) != 0 || s.IsApproved(-1, 9) {
		t.Fatal("reset left data behind")
	}
	if _, ok := s.Note(-2, "b"); !ok {
		t.Fatal("reset must not touch other chats")
	}
}
