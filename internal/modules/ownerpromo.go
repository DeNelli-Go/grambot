package modules

// Owner log, second half: the invite link a promotion unlocks. A user adds the
// bot first and promotes it afterwards, and re-adding drops admin rights, so
// at add time Clara is almost always a plain member and cannot export an
// invite link. This watches the chats where that happened and posts a short
// follow-up entry, with the link, once the promotion lands.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/DeNelli-Go/grambot/internal/core"
)

// A watched chat is polled quickly at first, because a promotion usually
// follows the add within seconds, then more slowly, and not at all after
// promoWatchFor.
var (
	promoPollEvery = 10 * time.Second
	promoFirstWait = 10 * time.Second
	promoMaxWait   = time.Minute
	promoWatchFor  = 30 * time.Minute
)

// promotionWatch is one chat Clara joined without admin rights.
type promotionWatch struct {
	chatID int64
	title  string
	since  time.Time
	next   time.Time
	every  time.Duration
}

type promotionWatcher struct {
	mu    sync.Mutex
	chats map[int64]*promotionWatch
}

func newPromotionWatcher() *promotionWatcher {
	return &promotionWatcher{chats: map[int64]*promotionWatch{}}
}

// watch adds a chat to the watch list. A newer watch replaces an older one for
// the same chat, so a re-add does not leave a stale watch behind.
func (w *promotionWatcher) watch(chatID int64, title string, now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.chats[chatID] = &promotionWatch{
		chatID: chatID,
		title:  title,
		since:  now,
		next:   now.Add(promoFirstWait),
		every:  promoFirstWait,
	}
}

func (w *promotionWatcher) forget(chatID int64) {
	w.mu.Lock()
	delete(w.chats, chatID)
	w.mu.Unlock()
}

// due returns the chats whose next check has come.
func (w *promotionWatcher) due(now time.Time) []promotionWatch {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []promotionWatch
	for _, p := range w.chats {
		if !now.Before(p.next) {
			out = append(out, *p)
		}
	}
	return out
}

// later pushes a chat's next check further out, doubling the interval up to
// promoMaxWait.
func (w *promotionWatcher) later(chatID int64, now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	p, ok := w.chats[chatID]
	if !ok {
		return
	}
	p.every *= 2
	if p.every > promoMaxWait {
		p.every = promoMaxWait
	}
	p.next = now.Add(p.every)
}

// needsPromotionWatch reports whether a link line means the link has to wait
// for a promotion.
func needsPromotionWatch(link string) bool {
	return strings.HasPrefix(link, "Link: none - Clara is not an admin")
}

type promotionDecision int

const (
	promotionWait promotionDecision = iota // not an admin yet, keep watching
	promotionPost                          // Clara can make a link now
	promotionStop                          // no link will come from this chat
)

// decidePromotion turns one member-status answer into the next step. A watch
// runs for promoWatchFor after the add; a bot that has left stops it early.
func decidePromotion(status string, err error, age time.Duration) promotionDecision {
	if err != nil {
		if age > promoWatchFor {
			return promotionStop
		}
		return promotionWait
	}
	switch status {
	case "administrator", "creator":
		return promotionPost
	case "left", "kicked":
		return promotionStop
	}
	if age > promoWatchFor {
		return promotionStop
	}
	return promotionWait
}

// run checks the watched chats until the bot stops.
func (w *promotionWatcher) run(b *core.Bot) {
	t := time.NewTicker(promoPollEvery)
	defer t.Stop()
	for range t.C {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		w.check(ctx, b, time.Now())
		cancel()
	}
}

// check polls one status per due chat and posts the follow-up entry when Clara
// has become an admin.
func (w *promotionWatcher) check(ctx context.Context, b *core.Bot, now time.Time) {
	for _, p := range w.due(now) {
		status, err := botAPIChatMemberStatus(ctx, p.chatID, b.Me().ID)
		switch decidePromotion(status, err, now.Sub(p.since)) {
		case promotionStop:
			w.forget(p.chatID)
			logf("owner log: stopped watching chat %d for a promotion", p.chatID)
		case promotionPost:
			ch := b.Store.OwnerLog()
			if ch == 0 {
				w.forget(p.chatID)
				break
			}
			chat, _ := b.GetChat(ctx, p.chatID)
			entry := ownerChannelEntry("Clara is now an admin here", p.chatID, chat, chatLinkLine(ctx, p.chatID, chat))
			if err := sendOwnerLog(ctx, b, ch, entry); err != nil {
				// The log did not take it; try again on a later check.
				logf("owner log: promotion in %d: %v", p.chatID, err)
				w.later(p.chatID, now)
				break
			}
			logf("owner log: promotion in %d posted", p.chatID)
			w.forget(p.chatID)
		default:
			w.later(p.chatID, now)
		}
	}
}

// botAPIChatMemberStatus asks the Bot API for a member's status in a chat:
// "creator", "administrator", "member", "restricted", "left" or "kicked".
func botAPIChatMemberStatus(ctx context.Context, chatID, userID int64) (string, error) {
	token := os.Getenv("GRAMBOT_BOT_TOKEN")
	if token == "" {
		return "", errors.New("no bot token in the environment")
	}
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	form.Set("user_id", strconv.FormatInt(userID, 10))
	req, err := http.NewRequestWithContext(ctx, "POST",
		botAPIBase+"/bot"+token+"/getChatMember", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			Status string `json:"status"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", errors.New("bot api: unreadable answer")
	}
	if !out.OK {
		if out.Description == "" {
			out.Description = resp.Status
		}
		return "", errors.New(out.Description)
	}
	return out.Result.Status, nil
}
