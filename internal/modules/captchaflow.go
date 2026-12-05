package modules

// Rose's picture captcha: the welcome button opens the bot's PM, where the
// user solves a picture challenge. Wrong answers redraw the picture in place,
// the last wrong answer bans, a right one unmutes.

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/captchagen"
	"github.com/DeNelli-Go/grambot/internal/captchaimg"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/i18n"
)

// captchaStart is set by registerCaptchaDM; /start cap_<chat> calls it.
var captchaStart func(ctx context.Context, m *gogram.Message, chat int64)

// captchaLink is the welcome button's URL: it opens the bot's PM for chat.
func captchaLink(b *core.Bot, chat int64) string {
	return fmt.Sprintf("https://t.me/%s?start=cap_%d", b.Me().Username, -chat)
}

// captchaPayload reads the chat id out of a /start "cap_<n>" payload.
func captchaPayload(args string) (int64, bool) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(args), "cap_")
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return -n, true
}

func registerCaptchaDM(b *core.Bot, mu *sync.Mutex, pending map[int64]map[int64]*pendingCaptcha, drop func(chat, user int64)) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	var rmu sync.Mutex
	next := func(kind string) (captchagen.Challenge, []byte) {
		rmu.Lock()
		defer rmu.Unlock()
		c := captchagen.New(kind, rng)
		return c, captchaimg.Render(c.Text, rng)
	}
	tr := func(chat int64, s string) string { return i18n.Translate(b.Store.Settings(chat).Lang, s) }
	keyboard := func(chat int64, c captchagen.Challenge) *gogram.Object {
		kb := gogram.NewInlineKeyboard()
		abs := -chat
		if c.Kind == "text2" {
			for i := 0; i < len(c.Opts); i += 5 {
				var row []*gogram.Object
				for _, o := range c.Opts[i:min(i+5, len(c.Opts))] {
					row = append(row, gogram.CallbackButton(o, fmt.Sprintf("capc:%d:%s", abs, o)))
				}
				kb.Row(row...)
			}
			kb.Row(
				gogram.CallbackButton(tr(chat, "Complete"), fmt.Sprintf("capd:%d:1", abs)),
				gogram.CallbackButton(tr(chat, "Clear"), fmt.Sprintf("capx:%d:1", abs)))
			return kb.Object()
		}
		for i := 0; i < len(c.Opts); i += 3 {
			var row []*gogram.Object
			for _, o := range c.Opts[i:min(i+3, len(c.Opts))] {
				row = append(row, gogram.CallbackButton(o, fmt.Sprintf("capa:%d:%s", abs, o)))
			}
			kb.Row(row...)
		}
		return kb.Object()
	}

	captchaStart = func(ctx context.Context, m *gogram.Message, chat int64) {
		user := m.FromID
		mu.Lock()
		p := pending[chat][user]
		mu.Unlock()
		kind := b.Store.Settings(chat).CaptchaMode
		if p == nil || !captchagen.Valid(kind) {
			m.Reply(ctx, "You're already verified!")
			return
		}
		c, img := next(kind)
		sent, err := b.SendPhoto(ctx, user, img, tr(chat, captchagen.Prompt(kind, captchagen.Tries, false)), gogram.Markup(keyboard(chat, c)))
		if err != nil || sent == nil {
			return
		}
		mu.Lock()
		old := p.DMMsg
		p.Ch, p.Left, p.Sel, p.DMMsg = c, captchagen.Tries, "", sent.ID
		mu.Unlock()
		if old != 0 {
			b.DeleteMessages(ctx, user, old)
		}
	}

	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		parts := strings.SplitN(string(q.Data), ":", 3)
		if len(parts) != 3 {
			return
		}
		abs, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || abs <= 0 {
			return
		}
		chat, user := -abs, q.FromID
		mu.Lock()
		p := pending[chat][user]
		if p == nil || p.DMMsg == 0 {
			mu.Unlock()
			q.Answer(ctx, "You're already verified!", false)
			return
		}
		var solved, decided bool
		switch parts[0] {
		case "capa":
			solved, decided = captchagen.Check(p.Ch, parts[2]), true
		case "capd":
			solved, decided = captchagen.Check(p.Ch, p.Sel), true
		case "capc":
			if len(p.Sel) < 12 {
				p.Sel += parts[2]
			}
		case "capx":
			p.Sel = ""
		}
		msg, kind, left := p.DMMsg, p.Ch.Kind, p.Left
		mu.Unlock()
		if !decided {
			q.Answer(ctx, "", false)
			return
		}
		q.Answer(ctx, "", false)
		if solved {
			drop(chat, user)
			b.Unmute(ctx, chat, user)
			b.EditMessage(ctx, user, msg, tr(chat, captchagen.Passed))
			return
		}
		left--
		if left <= 0 {
			drop(chat, user)
			b.Ban(ctx, chat, user)
			b.EditMessage(ctx, user, msg, tr(chat, captchagen.OutOfTries))
			return
		}
		c, img := next(kind)
		mu.Lock()
		p.Ch, p.Left, p.Sel = c, left, ""
		mu.Unlock()
		b.EditPhoto(ctx, user, msg, img, tr(chat, captchagen.Prompt(kind, left, true)), gogram.Markup(keyboard(chat, c)))
	}, "capa:", "capc:", "capd:", "capx:")
}
