package store

import (
	"path/filepath"
	"testing"
)

// seeded builds a store the size of a busy bot's: many chats, notes, filters.
func seeded(tb testing.TB) *Store {
	s, err := Open(filepath.Join(tb.TempDir(), "db.json"))
	if err != nil {
		tb.Fatal(err)
	}
	for c := int64(1); c <= 300; c++ {
		for n := 0; n < 10; n++ {
			s.SetNote(-c, "note"+string(rune('a'+n)), "some saved note text that is a little long to be realistic")
			s.SetFilter(-c, "word"+string(rune('a'+n)), "reply text for the filter")
		}
		for u := int64(1); u <= 20; u++ {
			s.TouchUser(-c, u)
		}
	}
	return s
}

// BenchmarkTouchKnownUser is what every group message costs the store: the
// sender is almost always already known.
func BenchmarkTouchKnownUser(b *testing.B) {
	s := seeded(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.TouchUser(-5, 3)
	}
}
