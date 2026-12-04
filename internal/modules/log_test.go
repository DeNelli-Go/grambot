package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/grambot/internal/store"
)

func TestLogEnabled(t *testing.T) {
	s := store.Settings{}
	if logEnabled(s, "admin") {
		t.Fatal("no channel set must not log")
	}
	s.LogChannel = -1001234
	if !logEnabled(s, "admin") {
		t.Fatal("channel set, category on")
	}
	s.LogOff = map[string]bool{"admin": true}
	if logEnabled(s, "admin") || !logEnabled(s, "user") {
		t.Fatal("per-category switch broken")
	}
	if got := disabledLogCategories(s); len(got) != 1 || got[0] != "admin" {
		t.Fatal(got)
	}
}

func TestValidLogCategory(t *testing.T) {
	if !validLogCategory("settings") || validLogCategory("nope") {
		t.Fatal("category check wrong")
	}
}
