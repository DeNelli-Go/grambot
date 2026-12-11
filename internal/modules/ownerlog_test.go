package modules

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"denelli.in/gogram/gogram"
)

func TestOwnerChannelEntry(t *testing.T) {
	got := ownerChannelEntry("Bot added to a channel", -1006057693997, &gogram.Chat{
		ID: -1006057693997, Title: "Clara Owner Log", Username: "claralog", MembersCount: 3,
	}, "Link: https://t.me/claralog")
	want := "Bot added to a channel\nChat ID: -1006057693997\nChat: Clara Owner Log\nChat username: @claralog\nMembers: 3\nLink: https://t.me/claralog"
	if got != want {
		t.Fatalf("entry:\n got %q\nwant %q", got, want)
	}
	// a removal has no chat to describe
	got = ownerChannelEntry("Bot removed from a channel", -1001234567890, nil, "")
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

// stubBotAPI answers every Bot API call with the given status and body, and
// checks that the call was createChatInviteLink for a chat id.
func stubBotAPI(t *testing.T, status int, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/createChatInviteLink") {
			t.Errorf("unexpected Bot API method %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("form: %v", err)
		}
		if r.Form.Get("chat_id") == "" {
			t.Errorf("no chat_id in %v", r.Form)
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestChatLinkLine(t *testing.T) {
	ctx := context.Background()
	t.Setenv("GRAMBOT_BOT_TOKEN", "test-token")
	oldBase := botAPIBase
	oldTries, oldWait := inviteLinkTries, inviteLinkWait
	inviteLinkWait = 0 // the retry wait is real time in production
	defer func() { botAPIBase, inviteLinkTries, inviteLinkWait = oldBase, oldTries, oldWait }()

	// a public chat: its t.me link, no Bot API call at all
	if got := chatLinkLine(ctx, -1001111111111, &gogram.Chat{ID: -1001111111111, Username: "claralab"}); got != "Link: https://t.me/claralab" {
		t.Fatalf("public: %q", got)
	}
	// a basic group has no invite link, so no call is made either
	if got := chatLinkLine(ctx, -123456, &gogram.Chat{ID: -123456, Type: gogram.ChatGroup}); got != "Link: none - this is a basic group, not a supergroup" {
		t.Fatalf("basic group: %q", got)
	}

	// a private supergroup where Clara is an admin: a fresh invite link
	botAPIBase = stubBotAPI(t, http.StatusOK, `{"ok":true,"result":{"invite_link":"https://t.me/+AbCdEf"}}`)
	if got := chatLinkLine(ctx, -1002222222222, &gogram.Chat{ID: -1002222222222, Type: gogram.ChatSupergroup}); got != "Invite link: https://t.me/+AbCdEf" {
		t.Fatalf("private: %q", got)
	}

	// a private supergroup where Clara is only a member: no link, and the
	// entry says why in plain words
	botAPIBase = stubBotAPI(t, http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: not enough rights to create chat invite link"}`)
	if got := chatLinkLine(ctx, -1003333333333, &gogram.Chat{ID: -1003333333333, Type: gogram.ChatSupergroup}); got != "Link: none - Clara is not an admin here, so she cannot make an invite link" {
		t.Fatalf("not admin: %q", got)
	}

	// any other refusal: still no raw Telegram error in the log, and no retry
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: CHAT_INVALID"}`)
	}))
	t.Cleanup(srv.Close)
	botAPIBase = srv.URL
	if got := chatLinkLine(ctx, -1004444444444, &gogram.Chat{ID: -1004444444444, Type: gogram.ChatSupergroup}); got != "Link: none - Telegram did not give an invite link" {
		t.Fatalf("other error: %q", got)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("a non-rights failure should not be retried, got %d calls", n)
	}

	// a promotion that lands just after the join: the second try gets the link
	calls = 0
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: not enough rights to create chat invite link"}`)
			return
		}
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `{"ok":true,"result":{"invite_link":"https://t.me/+Promoted"}}`)
	}))
	t.Cleanup(srv2.Close)
	botAPIBase = srv2.URL
	if got := chatLinkLine(ctx, -1006666666666, &gogram.Chat{ID: -1006666666666, Type: gogram.ChatSupergroup}); got != "Invite link: https://t.me/+Promoted" {
		t.Fatalf("promotion race: %q", got)
	}

	// no chat object at all: the call still goes out and its answer is used
	botAPIBase = stubBotAPI(t, http.StatusOK, `{"ok":true,"result":{"invite_link":"https://t.me/+ZzZ"}}`)
	if got := chatLinkLine(ctx, -1005555555555, nil); got != "Invite link: https://t.me/+ZzZ" {
		t.Fatalf("no chat object: %q", got)
	}
}
