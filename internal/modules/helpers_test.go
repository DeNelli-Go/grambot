package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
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
	u := &gogram.User{ID: 9, FirstName: "Rose"}
	if got := mentionUser(u); got != `<a href="tg://user?id=9">Rose</a>` {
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
