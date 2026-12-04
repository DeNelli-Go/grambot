package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/grambot/internal/store"
)

func TestCleansService(t *testing.T) {
	s := store.Settings{CleanServices: []string{"leave"}}
	if !cleansService(s, "leave") || cleansService(s, "join") {
		t.Fatal("leave only")
	}
	s.CleanServices = []string{"all"}
	if !cleansService(s, "join") {
		t.Fatal("all covers join")
	}
}
