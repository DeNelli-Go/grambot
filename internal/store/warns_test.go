package store

import (
	"path/filepath"
	"testing"
)

func TestApprovals(t *testing.T) {
	s, _ := Open(filepath.Join(t.TempDir(), "db.json"))
	if s.IsApproved(-1, 5) {
		t.Fatal("nobody is approved at first")
	}
	s.Approve(-1, 5)
	s.Approve(-1, 3)
	if !s.IsApproved(-1, 5) || s.IsApproved(-2, 5) {
		t.Fatal("approval is per chat")
	}
	if got := s.ApprovedUsers(-1); len(got) != 2 || got[0] != 3 {
		t.Fatalf("approved users = %v", got)
	}
	if ok, _ := s.Unapprove(-1, 9); ok {
		t.Fatal("unapproving a stranger must report false")
	}
	if n, _ := s.UnapproveAll(-1); n != 2 || s.IsApproved(-1, 5) {
		t.Fatalf("unapproveall removed %d", n)
	}
}

func TestWarnExpiryAndReset(t *testing.T) {
	s, _ := Open(filepath.Join(t.TempDir(), "db.json"))
	s.AddWarnReason(-1, 7, "a")
	s.AddWarnReason(-1, 7, "")
	s.AddWarnReason(-1, 8, "x")
	if n := s.ExpireWarns(-1, 7, 3600); n != 2 {
		t.Fatalf("fresh warns must stay, got %d", n)
	}
	// age every warn of user 7 by two hours
	s.mu.Lock()
	for i := range s.d.WarnTimes[-1][7] {
		s.d.WarnTimes[-1][7][i] -= 7200
	}
	s.mu.Unlock()
	if n := s.ExpireWarns(-1, 7, 3600); n != 0 || s.Warns(-1, 7) != 0 {
		t.Fatalf("old warns must expire, got %d", n)
	}
	if s.Warns(-1, 8) != 1 {
		t.Fatal("other users keep their warns")
	}
	if n, _ := s.ResetAllWarns(-1); n != 1 || s.Warns(-1, 8) != 0 {
		t.Fatalf("reset all removed %d", n)
	}
}
