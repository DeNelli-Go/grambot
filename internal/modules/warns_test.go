package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestParseMode(t *testing.T) {
	cases := []struct {
		in   string
		mode string
		secs int64
		err  string
	}{
		{"ban", "ban", 0, ""},
		{"MUTE", "mute", 0, ""},
		{"tban 3d", "tban", 259200, ""},
		{"bogus", "", 0, "Unknown type 'bogus'. Please use one of: ban/mute/kick/tban/tmute"},
	}
	for _, c := range cases {
		mode, secs, err := parseMode(c.in)
		if mode != c.mode || secs != c.secs || err != c.err {
			t.Errorf("parseMode(%q) = %q %d %q", c.in, mode, secs, err)
		}
	}
	if _, _, err := parseMode("tmute"); err == "" {
		t.Error("tmute without a time must be rejected")
	}
}

func TestModeWord(t *testing.T) {
	want := map[string]string{"": "banned", "ban": "banned", "mute": "muted", "kick": "kicked"}
	for mode, w := range want {
		if got := modeWord(mode, 0); got != w {
			t.Errorf("modeWord(%q) = %q, want %q", mode, got, w)
		}
	}
	if got := modeWord("tban", 3*86400); got != "temporarily banned for 3 days" {
		t.Errorf("tban = %q", got)
	}
}

func TestReasonAfterTarget(t *testing.T) {
	if got := reasonAfterTarget(&gogram.Message{}, "5835790624 spamming links"); got != "spamming links" {
		t.Errorf("by id: %q", got)
	}
	if got := reasonAfterTarget(&gogram.Message{ReplyToMessageID: 4}, "spamming links"); got != "spamming links" {
		t.Errorf("by reply: %q", got)
	}
	if got := reasonAfterTarget(&gogram.Message{}, "5835790624"); got != "" {
		t.Errorf("no reason: %q", got)
	}
}

func TestParseDurationUnits(t *testing.T) {
	for in, want := range map[string]int64{"30s": 30, "5m": 300, "2h": 7200, "1d": 86400, "5w": 3024000} {
		if got, ok := parseDuration(in); !ok || got != want {
			t.Errorf("parseDuration(%q) = %d %v", in, got, ok)
		}
	}
}
