package modules

import (
	"context"
	"testing"

	"denelli.in/gogram/gogram"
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
		{"bare mention", "hello @example", []gogram.MessageEntity{{Type: "mention"}}, "", 0, nil, []string{"url"}},
		{"linked mention text", "hello @example", []gogram.MessageEntity{{Type: "text_url", URL: "https://t.me/example"}}, "", 0, []string{"url"}, nil},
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
	for _, l := range lockTypeList {
		known[l] = true
	}
	for l := range lockKindsUndetectable {
		if !known[l] {
			t.Errorf("%q is not a known lock type", l)
		}
	}
}

func TestLockProtectedSender(t *testing.T) {
	const base = -1_000_000_000_000
	const group = base - 501
	const linked = base - 601
	channel := func(id int64) *gogram.Object { return gogram.TL("peerChannel", "channel_id", id) }
	user := func(id int64) *gogram.Object { return gogram.TL("peerUser", "user_id", id) }
	forward := func(from *gogram.Object) *gogram.Object {
		return gogram.TL("messageFwdHeader", "channel_post", 9, "from_id", from)
	}
	for _, tc := range []struct {
		name    string
		from    *gogram.Object
		fwd     *gogram.Object
		fromID  int64
		post    bool
		lookups int
		want    bool
	}{
		{name: "broadcast post", post: true, want: true},
		{name: "anonymous group admin", from: channel(501), fromID: group, want: true},
		{name: "linked-channel forward", from: channel(601), fwd: forward(channel(601)), fromID: linked, lookups: 1, want: true},
		{name: "linked-channel repost of another source", from: channel(601), fwd: forward(channel(602)), fromID: linked, lookups: 1, want: true},
		{name: "service sender for linked forward", from: user(777000), fwd: forward(channel(601)), fromID: 777000, lookups: 1, want: true},
		{name: "manual forward of linked post", from: user(42), fwd: forward(channel(601)), fromID: 42},
		{name: "unrelated channel sender", from: channel(602), fromID: base - 602, lookups: 1},
		{name: "unrelated sender forwarding linked post", from: channel(602), fwd: forward(channel(601)), fromID: base - 602, lookups: 1},
		{name: "ordinary member", from: user(42), fromID: 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := gogram.TL("message")
			if tc.from != nil {
				raw.Fields["from_id"] = tc.from
			}
			if tc.fwd != nil {
				raw.Fields["fwd_from"] = tc.fwd
			}
			m := &gogram.Message{ChatID: group, FromID: tc.fromID, Post: tc.post, Raw: raw, Text: "hello @example", Entities: []gogram.MessageEntity{{Type: "text_url", URL: "https://t.me/example"}}}
			calls := 0
			lookup := func(_ context.Context, peer any) (*gogram.Chat, error) {
				calls++
				if peer != int64(group) {
					t.Fatalf("got chat %v, want %d", peer, group)
				}
				return &gogram.Chat{ID: group, LinkedChatID: linked}, nil
			}
			if got := lockProtectedSender(context.Background(), m, lookup); got != tc.want || calls != tc.lookups {
				t.Fatalf("protected = %v, lookups = %d; want %v, %d", got, calls, tc.want, tc.lookups)
			}
			if !lockKinds(m.Text, m.Entities, m.MediaType, m.Raw, m.ViaBotID)["url"] {
				t.Fatal("test message should match the URL lock")
			}
		})
	}
}
