package modules

import (
	"strings"
	"testing"
)

func TestGreetStartUsesSenderName(t *testing.T) {
	if got := greetStart("Syam", "pm"); !strings.HasPrefix(got, "Hi Syam! My name is Clara") {
		t.Fatalf("pm greeting: %q", got)
	}
	if got := greetStart("Denelli", "group"); !strings.HasPrefix(got, "Heya Denelli :)") {
		t.Fatalf("group greeting: %q", got)
	}
	if greetStart("", "pm") != startText {
		t.Fatal("no name must fall back to the plain text")
	}
}
