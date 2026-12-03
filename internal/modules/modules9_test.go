package modules

import (
	"strings"
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestParseOwnerLogTarget(t *testing.T) {
	if id, ok := parseOwnerLogTarget(" -1006057693997 "); !ok || id != -1006057693997 {
		t.Fatalf("got %d %v", id, ok)
	}
	for _, bad := range []string{"", "abc", "123", "-1 -2", "@chan"} {
		if _, ok := parseOwnerLogTarget(bad); ok {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestOwnerLogEntry(t *testing.T) {
	u := &gogram.User{FirstName: "Ann", LastName: "Lee", Username: "ann"}
	got := ownerLogEntry("New user in a group", u, 5, -100, "Club")
	for _, want := range []string{"User ID: 5", "Name: Ann Lee", "Username: @ann", "Chat ID: -100", "Chat: Club"} {
		if !strings.Contains(got, want) {
			t.Errorf("entry missing %q: %q", want, got)
		}
	}
	none := ownerLogEntry("x", nil, 1, 1, "")
	if !strings.Contains(none, "Username: none") || strings.Contains(none, "Chat: ") {
		t.Errorf("nil user entry: %q", none)
	}
}
