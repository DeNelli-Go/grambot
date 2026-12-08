package store

import (
	"path/filepath"
	"testing"
)

func TestNoteRoundTrip(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetNote(-100, "rules", "be nice"); err != nil {
		t.Fatal(err)
	}
	n, ok := s.Note(-100, "rules")
	if !ok || n.Text != "be nice" {
		t.Fatalf("note not saved: %+v", n)
	}
	// a fresh open must see the same data
	s2, err := Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := s2.Note(-100, "rules"); !ok || n.Text != "be nice" {
		t.Fatalf("note did not persist: %+v", n)
	}
	if ok, _ := s2.DeleteNote(-100, "rules"); !ok {
		t.Fatal("delete failed")
	}
	if _, ok := s2.Note(-100, "rules"); ok {
		t.Fatal("note survived delete")
	}
}

func TestWarns(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	for want := 1; want <= 2; want++ {
		got, err := s.AddWarn(-7, 42)
		if err != nil || got != want {
			t.Fatalf("warn %d: got %d err %v", want, got, err)
		}
	}
	if got := s.Warns(-7, 42); got != 2 {
		t.Fatalf("warns = %d", got)
	}
	if err := s.ResetWarns(-7, 42); err != nil {
		t.Fatal(err)
	}
	if got := s.Warns(-7, 42); got != 0 {
		t.Fatalf("reset failed: %d", got)
	}
}

func TestWarnReasons(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.AddWarnReason(-7, 42, "spam"); err != nil || n != 1 {
		t.Fatalf("warn 1: %d %v", n, err)
	}
	if n, err := s.AddWarnReason(-7, 42, "flooding"); err != nil || n != 2 {
		t.Fatalf("warn 2: %d %v", n, err)
	}
	reasons := s.Reasons(-7, 42)
	if len(reasons) != 2 || reasons[0] != "spam" || reasons[1] != "flooding" {
		t.Fatalf("reasons: %v", reasons)
	}
	// removing one warn drops the newest reason
	ok, err := s.RemoveWarn(-7, 42)
	if err != nil || !ok {
		t.Fatalf("remove warn: %v %v", ok, err)
	}
	if got := s.Warns(-7, 42); got != 1 {
		t.Fatalf("warns after remove: %d", got)
	}
	if reasons = s.Reasons(-7, 42); len(reasons) != 1 || reasons[0] != "spam" {
		t.Fatalf("reasons after remove: %v", reasons)
	}
	// removing the last warn leaves none, and removing again reports not-ok
	if ok, _ := s.RemoveWarn(-7, 42); !ok {
		t.Fatal("second remove failed")
	}
	if ok, _ := s.RemoveWarn(-7, 42); ok {
		t.Fatal("remove with no warns should report false")
	}
	// reset clears reasons too
	s.AddWarnReason(-7, 42, "again")
	if err := s.ResetWarns(-7, 42); err != nil {
		t.Fatal(err)
	}
	if got := s.Reasons(-7, 42); len(got) != 0 {
		t.Fatalf("reasons after reset: %v", got)
	}
}

func TestSettings(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSettings(-5, Settings{Welcome: true, WelcomeText: "hi", Rules: "r"}); err != nil {
		t.Fatal(err)
	}
	got := s.Settings(-5)
	if !got.Welcome || got.WelcomeText != "hi" || got.Rules != "r" {
		t.Fatalf("settings: %+v", got)
	}
}

func TestConnections(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Connection(42); ok {
		t.Fatal("unexpected connection")
	}
	if err := s.SetConnection(42, -100); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(s.path)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := s2.Connection(42); !ok || c != -100 {
		t.Fatalf("connection did not persist: %d %v", c, ok)
	}
	if err := s2.ClearConnection(42); err != nil {
		t.Fatal(err)
	}
	if _, ok := s2.Connection(42); ok {
		t.Fatal("connection survived clear")
	}
}

func TestConnHistory(t *testing.T) {
	s, err := Open(t.TempDir() + "/db.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []int64{-1, -2, -1} {
		if err := s.PushConnHistory(7, c); err != nil {
			t.Fatal(err)
		}
	}
	h := s.ConnHistory(7)
	if len(h) != 2 || h[0] != -1 || h[1] != -2 {
		t.Fatalf("history %v", h)
	}
	if c, ok := s.LastConnection(7); !ok || c != -1 {
		t.Fatalf("last %d %v", c, ok)
	}
}

func TestNotesFiltersCopies(t *testing.T) {
	s, err := Open(t.TempDir() + "/db.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetNote(-1, "a", "hello"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFilter(-1, "hi", "yo"); err != nil {
		t.Fatal(err)
	}
	n := s.Notes(-1)
	n["zzz"] = Note{}
	if len(s.Notes(-1)) != 1 || s.Filters(-1)["hi"] != "yo" {
		t.Fatal("copy leaked or data missing")
	}
}

func TestOwnerLogAndFirstSeen(t *testing.T) {
	s, err := Open(t.TempDir() + "/db.json")
	if err != nil {
		t.Fatal(err)
	}
	if s.OwnerLog() != 0 {
		t.Fatal("owner log should start unset")
	}
	if err := s.SetOwnerLog(-100123); err != nil || s.OwnerLog() != -100123 {
		t.Fatal("set owner log")
	}
	if !s.FirstSeen(1, 2) || s.FirstSeen(1, 2) || !s.FirstSeen(1, 3) {
		t.Fatal("FirstSeen must be true once per pair")
	}
}

func TestOwnerUsage(t *testing.T) {
	s, err := Open(t.TempDir() + "/db.json")
	if err != nil {
		t.Fatal(err)
	}
	s.TouchUser(-100, 1)
	s.TouchUser(-100, 2)
	s.TouchUser(-200, 2)
	s.CountCommand(-100)
	s.CountCommand(-100)
	s.CountCommand(-200)
	users, chats, today, top := s.OwnerUsage()
	if users != 2 || chats != 2 || today != 3 {
		t.Fatalf("usage: %d %d %d", users, chats, today)
	}
	if len(top) != 2 || top[0].Chat != -100 || top[0].Count != 2 || top[1].Chat != -200 {
		t.Fatalf("top: %+v", top)
	}
	s.d.CmdByDay["2000-01-01"] = 9
	s.CountCommand(-100)
	if _, ok := s.d.CmdByDay["2000-01-01"]; ok {
		t.Fatal("old day should be pruned")
	}
}

func TestUserDataExportAndDelete(t *testing.T) {
	s, err := Open(t.TempDir() + "/db.json")
	if err != nil {
		t.Fatal(err)
	}
	const u = int64(7)
	s.SetNote(u, "n", "text")
	s.SetFilter(u, "w", "r")
	s.TouchUser(-100, u)
	s.TouchUser(-100, 8)
	s.SetConnection(u, -100)
	s.AddWarn(-100, u)
	ud := s.UserData(u)
	if len(ud.Notes) != 1 || len(ud.Filters) != 1 || len(ud.ChatsSeenIn) != 1 || ud.Connection != -100 || ud.Warns[-100] != 1 {
		t.Fatalf("user data: %+v", ud)
	}
	if err := s.SetRetrieved(u, 123); err != nil || s.LastRetrieved(u) != 123 {
		t.Fatal("retrieval time")
	}
	if err := s.DeleteUserData(u); err != nil {
		t.Fatal(err)
	}
	ud = s.UserData(u)
	if len(ud.Notes)+len(ud.Filters)+len(ud.ChatsSeenIn)+len(ud.Warns) != 0 || ud.Connection != 0 {
		t.Fatalf("data left after delete: %+v", ud)
	}
	if s.UserCount(-100) != 1 {
		t.Fatal("other users must be untouched")
	}
}

func TestGreetingsDefaultOn(t *testing.T) {
	var s Settings
	if !s.WelcomeOn() || !s.GoodbyeOn() {
		t.Fatal("welcome and goodbye are on by default")
	}
	s.Goodbye, s.GoodbyeOff = false, true
	if s.GoodbyeOn() {
		t.Fatal("off must stick")
	}
	s.Goodbye, s.GoodbyeOff = true, false
	if !s.GoodbyeOn() {
		t.Fatal("on must stick")
	}
}
