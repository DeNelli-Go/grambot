package modules

import (
	"strings"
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

func TestBuildLogText(t *testing.T) {
	got := buildLogText("WARN", "Denelli & Test Bot", 749673781, "Denelli", 5835790624, "Syam Parayil",
		"https://t.me/c/6052462355/3124", "<b>Reason</b>: log test")
	want := "<a href=\"tg://search_hashtag?hashtag=WARN\">#WARN</a>:\n" +
		"<b>Chat</b>: Denelli &amp; Test Bot\n" +
		"<b>Admin</b>: <a href=\"tg://user?id=749673781\">Denelli</a> (ID: <code>749673781</code>)\n" +
		"<b>User</b>: Syam Parayil (ID: <code>5835790624</code>)\n" +
		"<b>Message link</b>: <a href=\"https://t.me/c/6052462355/3124\">link</a>\n" +
		"<b>Reason</b>: log test"
	if got != want {
		t.Fatalf("got:\n%s", got)
	}
	if strings.Contains(buildLogText("RULES", "X", 1, "A", 0, "", "", "Rules have been reset."), "User") {
		t.Fatal("no user line without a user")
	}
}

func TestEnabledCategoriesText(t *testing.T) {
	s := store.Settings{LogOff: map[string]bool{"user": true}}
	got := enabledCategoriesText(s)
	if strings.Contains(got, "user") || !strings.Contains(got, "<code>settings</code>") || !strings.HasPrefix(got, "Currently enabled categories:") {
		t.Fatal(got)
	}
}
