package core

import (
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestMsgSeen(t *testing.T) {
	var s msgSeen
	m := &gogram.Message{ID: 5, ChatID: 9}
	if !s.first(m) || s.first(m) {
		t.Fatal("same message must pass once")
	}
	if !s.first(&gogram.Message{ID: 5, ChatID: 10}) {
		t.Fatal("different chat must pass")
	}
	for i := 100; i < 100+seenLimit+10; i++ {
		s.first(&gogram.Message{ID: i, ChatID: 1})
	}
	if len(s.keys) > seenLimit {
		t.Fatalf("seen set grew to %d", len(s.keys))
	}
}
