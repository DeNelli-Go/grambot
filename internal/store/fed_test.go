package store

import (
	"path/filepath"
	"testing"
	"time"
)

func openTmp(t *testing.T) *Store {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFedLifecycle(t *testing.T) {
	s := openTmp(t)
	f, err := s.NewFed(1, "Test")
	if err != nil || len(f.ID) != 36 {
		t.Fatalf("new fed: %v %q", err, f.ID)
	}
	if _, err := s.NewFed(1, "Second"); err != ErrFedOwned {
		t.Fatal("one fed per owner")
	}
	if !f.IsAdmin(1) || f.IsAdmin(2) {
		t.Fatal("owner is admin, others are not")
	}
	s.JoinFed(-100, f.ID)
	if got, ok := s.FedOfChat(-100); !ok || got.ID != f.ID {
		t.Fatal("chat should be in the fed")
	}
	s.FedMutate(f.ID, func(x *Fed) { x.Bans = map[int64]FedBan{7: {Reason: "spam"}} })
	if _, b, ok := s.FedBanned(f.ID, 7); !ok || b.Reason != "spam" {
		t.Fatal("ban lookup")
	}
	if len(s.FedsBanning(7)) != 1 {
		t.Fatal("FedsBanning")
	}
	if err := s.DeleteFed(f.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.FedOfChat(-100); ok {
		t.Fatal("deleting a fed detaches its chats")
	}
}

func TestFedSubscriptionBans(t *testing.T) {
	s := openTmp(t)
	a, _ := s.NewFed(1, "A")
	b, _ := s.NewFed(2, "B")
	s.FedMutate(b.ID, func(x *Fed) { x.Bans = map[int64]FedBan{9: {Reason: "x"}} })
	if _, _, ok := s.FedBanned(a.ID, 9); ok {
		t.Fatal("not subscribed yet")
	}
	s.FedMutate(a.ID, func(x *Fed) { x.Subs = []string{b.ID} })
	hf, _, ok := s.FedBanned(a.ID, 9)
	if !ok || hf.ID != b.ID {
		t.Fatal("subscribed fed bans should apply")
	}
	n := 0
	s.EachFedSubscribedTo(b.ID, func(Fed) { n++ })
	if n != 1 {
		t.Fatal("EachFedSubscribedTo")
	}
}

func TestFedListRateLimit(t *testing.T) {
	s := openTmp(t)
	now := time.Now()
	if !s.FedListAllowed(1, now) || s.FedListAllowed(1, now.Add(10*time.Minute)) || !s.FedListAllowed(1, now.Add(31*time.Minute)) {
		t.Fatal("30 minute gap broken")
	}
}

func TestNewFedID(t *testing.T) {
	id := NewFedID()
	if id[14] != '4' || id[8] != '-' || id == NewFedID() {
		t.Fatal(id)
	}
}
