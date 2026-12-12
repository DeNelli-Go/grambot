package modules

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNeedsPromotionWatch(t *testing.T) {
	yes := "Link: none - Clara is not an admin here, so she cannot make an invite link"
	if !needsPromotionWatch(yes) {
		t.Fatalf("not-admin line should be watched: %q", yes)
	}
	for _, no := range []string{
		"Invite link: https://t.me/+AbCdEf",
		"Link: https://t.me/claralab",
		"Link: none - this is a basic group, not a supergroup",
		"Link: none - Clara is not a member here",
		"",
	} {
		if needsPromotionWatch(no) {
			t.Errorf("should not be watched: %q", no)
		}
	}
}

func TestDecidePromotion(t *testing.T) {
	fresh := time.Minute
	stale := promoWatchFor + time.Minute
	cases := []struct {
		name   string
		status string
		err    error
		age    time.Duration
		want   promotionDecision
	}{
		{"promoted", "administrator", nil, fresh, promotionPost},
		{"creator", "creator", nil, fresh, promotionPost},
		{"still member", "member", nil, fresh, promotionWait},
		{"left", "left", nil, fresh, promotionStop},
		{"kicked", "kicked", nil, fresh, promotionStop},
		{"member after the window", "member", nil, stale, promotionStop},
		{"error inside the window", "", io.ErrUnexpectedEOF, fresh, promotionWait},
		{"error after the window", "", io.ErrUnexpectedEOF, stale, promotionStop},
	}
	for _, c := range cases {
		if got := decidePromotion(c.status, c.err, c.age); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestPromotionWatcherSchedule(t *testing.T) {
	now := time.Now()
	w := newPromotionWatcher()
	w.watch(-1001111111111, "Club", now)

	// nothing is due before the first wait is over
	if due := w.due(now.Add(promoFirstWait - time.Second)); len(due) != 0 {
		t.Fatalf("due too early: %+v", due)
	}
	due := w.due(now.Add(promoFirstWait))
	if len(due) != 1 || due[0].chatID != -1001111111111 || due[0].title != "Club" {
		t.Fatalf("due: %+v", due)
	}

	// each miss doubles the wait
	at := now.Add(promoFirstWait)
	w.later(-1001111111111, at)
	if due := w.due(at.Add(19 * time.Second)); len(due) != 0 {
		t.Fatalf("due before the doubled wait elapsed: %+v", due)
	}
	if due := w.due(at.Add(20 * time.Second)); len(due) != 1 {
		t.Fatalf("doubled wait should be due: %+v", due)
	}
	// and it stops growing at promoMaxWait
	for i := 0; i < 10; i++ {
		w.later(-1001111111111, at)
	}
	due = w.due(at.Add(promoMaxWait))
	if len(due) != 1 {
		t.Fatalf("capped wait should be due a minute later: %+v", due)
	}
	if due[0].every > promoMaxWait {
		t.Fatalf("wait grew past the cap: %v", due[0].every)
	}

	// a re-add replaces the older watch instead of stacking a second one
	w.watch(-1001111111111, "Club again", now.Add(time.Hour))
	due = w.due(now.Add(time.Hour + promoFirstWait))
	if len(due) != 1 || due[0].title != "Club again" {
		t.Fatalf("re-add should replace the watch: %+v", due)
	}

	w.forget(-1001111111111)
	if due := w.due(now.Add(4 * time.Hour)); len(due) != 0 {
		t.Fatalf("forgotten chat still due: %+v", due)
	}
}

func TestBotAPIChatMemberStatus(t *testing.T) {
	t.Setenv("GRAMBOT_BOT_TOKEN", "test-token")
	old := botAPIBase
	defer func() { botAPIBase = old }()

	var seenPath, seenChat, seenUser string
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		_ = r.ParseForm()
		seenChat = r.Form.Get("chat_id")
		seenUser = r.Form.Get("user_id")
		io.WriteString(rw, `{"ok":true,"result":{"status":"administrator"}}`)
	}))
	t.Cleanup(srv.Close)
	botAPIBase = srv.URL

	status, err := botAPIChatMemberStatus(context.Background(), -1002222222222, 9085149900)
	if err != nil || status != "administrator" {
		t.Fatalf("status %q err %v", status, err)
	}
	if seenPath != "/bottest-token/getChatMember" || seenChat != "-1002222222222" || seenUser != "9085149900" {
		t.Fatalf("request: path %q chat %q user %q", seenPath, seenChat, seenUser)
	}

	// a refusal comes back as an error, which the watcher treats as "keep
	// watching until the window runs out"
	bad := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusBadRequest)
		io.WriteString(rw, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`)
	}))
	t.Cleanup(bad.Close)
	botAPIBase = bad.URL
	if _, err := botAPIChatMemberStatus(context.Background(), -1003333333333, 1); err == nil {
		t.Fatal("a refusal should be an error")
	}
}
