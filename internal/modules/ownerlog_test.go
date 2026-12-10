package modules

import (
	"strings"
	"testing"

	"denelli.in/gogram/gogram"
)

func TestOwnerChannelEntry(t *testing.T) {
	got := ownerChannelEntry("Bot added to a channel", -1006057693997, &gogram.Chat{
		ID: -1006057693997, Title: "Clara Owner Log", Username: "claralog", MembersCount: 3,
	})
	want := "Bot added to a channel\nChat ID: -1006057693997\nChat: Clara Owner Log\nChat username: @claralog\nMembers: 3"
	if got != want {
		t.Fatalf("entry:\n got %q\nwant %q", got, want)
	}
	// a removal has no chat to describe
	got = ownerChannelEntry("Bot removed from a channel", -1001234567890, nil)
	if got != "Bot removed from a channel\nChat ID: -1001234567890" {
		t.Fatalf("removal entry: %q", got)
	}
	if strings.Contains(got, "Chat:") {
		t.Fatalf("removal entry should not describe a chat: %q", got)
	}
}

func TestOwnerChannelChanges(t *testing.T) {
	chats := []*gogram.Chat{{ID: -1001111111111, Title: "A"}, {ID: -1002222222222, Title: "B"}}
	known := map[int64]bool{-1002222222222: true, -1003333333333: true}

	added, removed := ownerChannelChanges(chats, known)
	if len(added) != 1 || added[0].ID != -1001111111111 {
		t.Fatalf("added: %+v", added)
	}
	if len(removed) != 1 || removed[0] != -1003333333333 {
		t.Fatalf("removed: %v", removed)
	}

	// nothing changed: no entries
	added, removed = ownerChannelChanges(chats, map[int64]bool{-1001111111111: true, -1002222222222: true})
	if len(added) != 0 || len(removed) != 0 {
		t.Fatalf("no-change: added %v removed %v", added, removed)
	}
}
