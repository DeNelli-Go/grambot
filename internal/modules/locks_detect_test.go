package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestLockKinds(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		ents  []gogram.MessageEntity
		media string
		via   int64
		want  []string
		not   []string
	}{
		{"plain", "hello", nil, "", 0, []string{"text", "all"}, []string{"url", "emoji", "cjk"}},
		{"url", "see https://example.com", nil, "", 0, []string{"url"}, []string{"invitelink"}},
		{"invite", "join t.me/+abcd", nil, "", 0, []string{"url", "invitelink"}, nil},
		{"botlink", "try t.me/ClaraBot now", nil, "", 0, []string{"botlink"}, nil},
		{"cjk", "你好", nil, "", 0, []string{"cjk"}, []string{"cyrillic"}},
		{"cyrillic", "привет", nil, "", 0, []string{"cyrillic"}, []string{"cjk"}},
		{"rtl", "مرحبا", nil, "", 0, []string{"rtl"}, nil},
		{"emojionly", "😀 😀", nil, "", 0, []string{"emoji", "emojionly"}, nil},
		{"emoji mixed", "hi 😀", nil, "", 0, []string{"emoji"}, []string{"emojionly"}},
		{"zalgo", "h\u0300\u0301\u0302i", nil, "", 0, []string{"zalgo"}, nil},
		{"command", "/start", []gogram.MessageEntity{{Type: "bot_command"}}, "", 0, []string{"command"}, nil},
		{"email", "a@b.co", []gogram.MessageEntity{{Type: "email"}}, "", 0, []string{"email"}, nil},
		{"cashtag", "$TSLA", []gogram.MessageEntity{{Type: "cashtag"}}, "", 0, []string{"cashtag"}, nil},
		{"gif", "", nil, "animation", 0, []string{"gif", "document"}, []string{"text"}},
		{"videonote", "", nil, "video_note", 0, []string{"videonote"}, []string{"video"}},
		{"poll", "", nil, "Poll", 0, []string{"poll"}, nil},
		{"dice", "", nil, "Dice", 0, []string{"emojigame"}, nil},
		{"inline", "x", nil, "", 42, []string{"inline"}, nil},
		{"customemoji", "x", []gogram.MessageEntity{{Type: "custom_emoji"}}, "", 0, []string{"emojicustom"}, nil},
	}
	for _, c := range cases {
		got := lockKinds(c.text, c.ents, c.media, nil, c.via)
		for _, w := range c.want {
			if !got[w] {
				t.Errorf("%s: want %q in %v", c.name, w, got)
			}
		}
		for _, n := range c.not {
			if got[n] {
				t.Errorf("%s: did not want %q", c.name, n)
			}
		}
	}
}

func TestUndetectableLocksAreKnownTypes(t *testing.T) {
	known := map[string]bool{}
	for _, l := range roseLockTypes {
		known[l] = true
	}
	for l := range lockKindsUndetectable {
		if !known[l] {
			t.Errorf("%q is not a Rose lock type", l)
		}
	}
}
