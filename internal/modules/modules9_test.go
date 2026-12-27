package modules

import (
	"strings"
	"testing"

	"denelli.in/gogram/gogram"
)

func TestOwnerLogFirstSeenEvent(t *testing.T) {
	if event, ok := ownerLogFirstSeenEvent(-1006057693997); ok || event != "" {
		t.Fatalf("group member should not be logged, got %q, %v", event, ok)
	}
	if event, ok := ownerLogFirstSeenEvent(-22); ok || event != "" {
		t.Fatalf("group member should not be logged, got %q, %v", event, ok)
	}
	if event, ok := ownerLogFirstSeenEvent(12345); !ok || event != "New user in private chat" {
		t.Fatalf("PM start event: got %q, %v", event, ok)
	}
}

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
	chat := &gogram.Chat{Title: "Club", Username: "club", MembersCount: 42}
	got := ownerLogEntry("New user in a group", u, 5, -100, chat, "")
	for _, want := range []string{"User ID: 5", "Name: Ann Lee", "Username: @ann", "Chat ID: -100", "Chat: Club", "Chat username: @club", "Members: 42"} {
		if !strings.Contains(got, want) {
			t.Errorf("entry missing %q: %q", want, got)
		}
	}
	none := ownerLogEntry("x", nil, 1, 1, nil, "")
	if !strings.Contains(none, "Username: none") || strings.Contains(none, "Chat: ") || strings.Contains(none, "Members: ") {
		t.Errorf("nil user entry: %q", none)
	}
	// the link line comes last, after everything else
	linked := ownerLogEntry("Bot added to a chat", u, 5, -100, chat, "Invite link: https://t.me/+AbCdEf")
	if !strings.HasSuffix(linked, "\nMembers: 42\nInvite link: https://t.me/+AbCdEf") {
		t.Errorf("link line: %q", linked)
	}
}
