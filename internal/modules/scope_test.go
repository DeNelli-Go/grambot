package modules

import (
	"path/filepath"
	"testing"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

const (
	testGroup = int64(-1001234567890)
	testPM    = int64(749673781)
)

func scopeBot(t *testing.T) *core.Bot {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	return &core.Bot{Store: st}
}

func connected(t *testing.T, b *core.Bot) {
	t.Helper()
	if err := b.Store.SetConnection(testPM, testGroup); err != nil {
		t.Fatal(err)
	}
}

func TestCommandScopeGroupMessageUnchanged(t *testing.T) {
	b := scopeBot(t)
	connected(t, b)
	m := &gogram.Message{ID: 7, ChatID: testGroup, FromID: testPM}
	got := commandScope(b, m, "ban")
	if got != m || got.ChatID != testGroup || got.OriginChatID != 0 {
		t.Fatalf("group message was scoped: %+v", got)
	}
}

func TestCommandScopePMWithoutConnection(t *testing.T) {
	b := scopeBot(t)
	m := &gogram.Message{ID: 7, ChatID: testPM, FromID: testPM}
	got := commandScope(b, m, "ban")
	if got != m || got.ChatID != testPM {
		t.Fatalf("unconnected PM was scoped: %+v", got)
	}
}

func TestCommandScopePMConnected(t *testing.T) {
	b := scopeBot(t)
	connected(t, b)
	m := &gogram.Message{ID: 7, ChatID: testPM, FromID: testPM, ReplyToMessageID: 3}
	got := commandScope(b, m, "ban")
	if got == m {
		t.Fatal("connected PM command was not scoped")
	}
	if got.ChatID != testGroup {
		t.Fatalf("chat = %d, want %d", got.ChatID, testGroup)
	}
	if got.OriginChatID != testPM || got.ID != 7 {
		t.Fatalf("origin/id = %d/%d", got.OriginChatID, got.ID)
	}
	if got.ReplyToMessageID != 0 {
		t.Fatalf("PM reply reference survived: %d", got.ReplyToMessageID)
	}
	if m.ChatID != testPM || m.ReplyToMessageID != 3 {
		t.Fatal("the original message was mutated")
	}
	if sayChat(got) != testPM || replyMsgID(got) != 0 || !scoped(got) {
		t.Fatalf("output helpers: chat %d id %d scoped %v", sayChat(got), replyMsgID(got), scoped(got))
	}
}

func TestCommandScopePMCommandStaysInPM(t *testing.T) {
	b := scopeBot(t)
	connected(t, b)
	for _, name := range []string{"help", "privacy", "id", "newfed", "fban", "afk"} {
		m := &gogram.Message{ID: 7, ChatID: testPM, FromID: testPM}
		if got := commandScope(b, m, name); got != m {
			t.Errorf("/%s was scoped to %d", name, got.ChatID)
		}
	}
}

func TestCallbackScope(t *testing.T) {
	b := scopeBot(t)
	connected(t, b)
	q := &gogram.CallbackQuery{ID: 1, FromID: testPM, ChatID: testPM, MessageID: 9, Data: []byte("reset_yes")}
	got := callbackScope(b, q)
	if got.ChatID != testGroup || got.OriginChatID != testPM || got.MessageID != 9 {
		t.Fatalf("scoped callback = %+v", got)
	}
	if callbackHome(got) != testPM || callbackHome(q) != testPM {
		t.Fatalf("callbackHome: %d %d", callbackHome(got), callbackHome(q))
	}
	help := &gogram.CallbackQuery{FromID: testPM, ChatID: testPM, Data: []byte("help:Admin")}
	if callbackScope(b, help) != help {
		t.Fatal("PM help button was scoped")
	}
	group := &gogram.CallbackQuery{FromID: testPM, ChatID: testGroup, Data: []byte("reset_yes")}
	if callbackScope(b, group) != group {
		t.Fatal("group button was scoped")
	}
}

func TestMessageRef(t *testing.T) {
	resolve := func(username string) int64 {
		if username == "denellichat" {
			return testGroup
		}
		return 0
	}
	cases := []struct {
		arg  string
		want int
		ok   bool
	}{
		{"42", 42, true},
		{"0", 0, false},
		{"-3", 0, false},
		{"https://t.me/c/1234567890/88", 88, true},
		{"t.me/c/1234567890/88", 88, true},
		{"https://t.me/c/999/88", 0, false},
		{"https://t.me/denellichat/15", 15, true},
		{"https://t.me/otherchat/15", 0, false},
		{"https://example.com/15", 0, false},
		{"spam", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		id, ok := messageRef(testGroup, c.arg, resolve)
		if id != c.want || ok != c.ok {
			t.Errorf("messageRef(%q) = %d,%v want %d,%v", c.arg, id, ok, c.want, c.ok)
		}
	}
}

func TestPurgeBoundsFromArgs(t *testing.T) {
	b := scopeBot(t)
	m := &gogram.Message{ID: 40, ChatID: testGroup, FromID: testPM}
	from, to, ok := purgeBounds(nil, b, m, "10 20")
	if !ok || from != 10 || to != 20 {
		t.Fatalf("two ids: %d %d %v", from, to, ok)
	}
	from, to, ok = purgeBounds(nil, b, m, "10")
	if !ok || from != 10 || to != 40 {
		t.Fatalf("one id: %d %d %v", from, to, ok)
	}
	from, to, ok = purgeBounds(nil, b, m, "30 10")
	if !ok || from != 10 || to != 30 {
		t.Fatalf("reversed ids: %d %d %v", from, to, ok)
	}
	if _, _, ok = purgeBounds(nil, b, m, ""); ok {
		t.Fatal("no reply and no ids must fail")
	}
}

func TestMessageActionTarget(t *testing.T) {
	b := scopeBot(t)
	reply := &gogram.Message{ID: 40, ChatID: testGroup, FromID: testPM, ReplyToMessageID: 31}
	id, rest, ok := messageActionTarget(nil, b, reply, "loud")
	if !ok || id != 31 || rest != "loud" {
		t.Fatalf("reply: %d %q %v", id, rest, ok)
	}
	pm := &gogram.Message{ID: 5, ChatID: testGroup, FromID: testPM}
	id, rest, ok = messageActionTarget(nil, b, pm, "77 loud")
	if !ok || id != 77 || rest != "loud" {
		t.Fatalf("id argument: %d %q %v", id, rest, ok)
	}
	if _, _, ok = messageActionTarget(nil, b, pm, "loud"); ok {
		t.Fatal("a bare word is not a message reference")
	}
}

func TestNeedChatText(t *testing.T) {
	if needChatText == "" {
		t.Fatal("no refusal text")
	}
}
