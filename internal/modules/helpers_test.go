package modules

import (
	"strings"
	"testing"

	"denelli.in/gogram/gogram"
)

func TestEsc(t *testing.T) {
	if got := esc(`<b>"Tom & Jerry"</b>`); got != "&lt;b&gt;&#34;Tom &amp; Jerry&#34;&lt;/b&gt;" {
		t.Fatalf("esc: %q", got)
	}
}

func TestMention(t *testing.T) {
	got := mention(42, "Ro<se")
	want := `<a href="tg://user?id=42">Ro&lt;se</a>`
	if got != want {
		t.Fatalf("mention: %q", got)
	}
	// empty name falls back to the numeric id
	if got := mention(7, ""); got != `<a href="tg://user?id=7">7</a>` {
		t.Fatalf("mention fallback: %q", got)
	}
}

func TestMentionUser(t *testing.T) {
	u := &gogram.User{ID: 9, FirstName: "Arya"}
	if got := mentionUser(u); got != `<a href="tg://user?id=9">Arya</a>` {
		t.Fatalf("mentionUser: %q", got)
	}
}

func TestFillPlaceholders(t *testing.T) {
	u := &gogram.User{ID: 749673781, FirstName: "Nelli", LastName: "MYG", Username: "denelli"}
	in := "Welcome {first} {last} aka {fullname} (@{username}) id {id} to {chatname}! ping {mention}"
	want := "Welcome Nelli MYG aka Nelli MYG (@denelli) id 749673781 to Denelli & Test Bot! ping tg://user?id=749673781"
	if got := fillPlaceholders(in, u, "Denelli & Test Bot"); got != want {
		t.Fatalf("placeholders:\n got %q\nwant %q", got, want)
	}
}

func TestParseDuration(t *testing.T) {
	cases := map[string]int64{"30m": 1800, "2h": 7200, "7d": 604800, "1m": 60}
	for in, want := range cases {
		if got, ok := parseDuration(in); !ok || got != want {
			t.Fatalf("parseDuration(%q) = %d, %v; want %d", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "1x", "m", "1h30m", "-5m"} {
		if _, ok := parseDuration(bad); ok {
			t.Fatalf("parseDuration(%q) should fail", bad)
		}
	}
}

func TestRaidActive(t *testing.T) {
	now := int64(1000)
	if raidActive(0, now) {
		t.Fatal("0 means off")
	}
	if !raidActive(-1, now) {
		t.Fatal("-1 means on indefinitely")
	}
	if !raidActive(now+10, now) {
		t.Fatal("future until means on")
	}
	if raidActive(now-10, now) {
		t.Fatal("past until means off")
	}
}

func TestNoTargetText(t *testing.T) {
	m := &gogram.Message{}
	if got := noTargetText(m, ""); got != "I don't know who you're talking about, you're going to need to specify a user...!" {
		t.Fatalf("empty target: %q", got)
	}
	if got := noTargetText(m, "12345"); got != "Looks like I don't have control over that user, or the ID isn't a valid one. If you reply to one of their messages, I'll be able to interact with them." {
		t.Fatalf("bad id: %q", got)
	}
	m2 := &gogram.Message{ReplyToMessageID: 7}
	if got := noTargetText(m2, ""); got != "Looks like I don't have control over that user, or the ID isn't a valid one. If you reply to one of their messages, I'll be able to interact with them." {
		t.Fatalf("unresolvable reply: %q", got)
	}
}

func TestHumanDuration(t *testing.T) {
	cases := map[int64]string{21600: "6 hours", 3600: "1 hour", 300: "5 minutes", 60: "1 minute", 45: "45 seconds", 86400: "1 day", 172800: "2 days"}
	for in, want := range cases {
		if got := humanDuration(in); got != want {
			t.Fatalf("humanDuration(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestHelpPagesComplete(t *testing.T) {
	for _, name := range helpMenuOrder {
		if name == "Docs Website" {
			continue // URL button, no page
		}
		if _, ok := helpPageText(name); !ok {
			t.Fatalf("no help page for menu entry %q", name)
		}
	}
	for name, links := range helpCrossLinks {
		if _, ok := helpPageText(name); !ok {
			t.Fatalf("cross-links from unknown page %q", name)
		}
		for _, l := range links {
			if _, ok := helpPageText(l); !ok {
				t.Fatalf("cross-link %q -> %q has no page", name, l)
			}
		}
	}
}

func TestParseConnPayload(t *testing.T) {
	if id, ok := parseConnPayload("connect_-100123"); !ok || id != -100123 {
		t.Fatalf("got %d %v", id, ok)
	}
	for _, bad := range []string{"connect_5", "connect_x", "help", ""} {
		if _, ok := parseConnPayload(bad); ok {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestParseChatRef(t *testing.T) {
	if id, err := parseChatRef(" -1001 "); err != nil || id != -1001 {
		t.Fatalf("got %d %v", id, err)
	}
	if _, err := parseChatRef("42"); err == nil {
		t.Fatal("positive id accepted")
	}
}

func TestServiceKind(t *testing.T) {
	cases := map[string]string{
		"messageActionChatAddUser":      "join",
		"messageActionChatDeleteUser":   "leave",
		"messageActionPinMessage":       "pin",
		"messageActionChatEditTitle":    "title",
		"messageActionChatEditPhoto":    "photo",
		"messageActionGroupCall":        "videochat",
		"messageActionSomethingNew":     "other",
		"messageActionChatJoinedByLink": "join",
	}
	for in, want := range cases {
		if got := serviceKind(in); got != want {
			t.Errorf("serviceKind(%q)=%q want %q", in, got, want)
		}
	}
}

func TestCleanTypeHelpers(t *testing.T) {
	if got, ok := validTypes("User Other", cleanCommandTypes); !ok || len(got) != 2 || got[0] != "user" {
		t.Fatalf("validTypes: %v %v", got, ok)
	}
	if _, ok := validTypes("bogus", cleanCommandTypes); ok {
		t.Fatal("accepted bogus type")
	}
	if _, ok := validTypes("", cleanCommandTypes); ok {
		t.Fatal("accepted empty")
	}
	cur := addStrings([]string{"user"}, "user", "admin")
	if len(cur) != 2 {
		t.Fatalf("addStrings: %v", cur)
	}
	cur = removeStrings(cur, "user")
	if len(cur) != 1 || cur[0] != "admin" {
		t.Fatalf("removeStrings: %v", cur)
	}
}

func TestClaraBranding(t *testing.T) {
	for name, page := range helpPages {
		if strings.Contains(strings.ReplaceAll(page, "@"+"Ro"+"seSupportChat", ""), "Ro"+"se") {
			t.Errorf("help page %q still has the classic name", name)
		}
	}
}

func TestPMTexts(t *testing.T) {
	for name, txt := range map[string]string{"help": helpMenuText, "start": startText} {
		if strings.Contains(txt, "Ro"+"se") {
			t.Errorf("%s text still has the classic name", name)
		}
		if strings.Count(txt, "<a ") != strings.Count(txt, "</a>") || strings.Count(txt, "<b>") != strings.Count(txt, "</b>") {
			t.Errorf("%s text has unbalanced HTML", name)
		}
	}
	for _, want := range []string{"Helpful commands:", "/donate", "@ClaraSupportChannel", "goclara.denelli.in", "All commands can be used with the following: / !"} {
		if !strings.Contains(helpMenuText, want) {
			t.Errorf("help text missing %q", want)
		}
	}
	for _, want := range []string{"news channel", "/privacy"} {
		if !strings.Contains(startText, want) {
			t.Errorf("start text missing %q", want)
		}
	}
}
