package modules

// Welcome, goodbye and cleanwelcome modules. Joins and leaves arrive
// as service messages.

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

const (
	defaultWelcome = "Hey there {first}, and welcome to {chatname}! How are you?"
	defaultGoodbye = "Nice knowing you!"
	yesNoText      = "Your input was not recognised as one of: yes/no/on/off"
)

func cleansService(s store.Settings, kind string) bool {
	for _, t := range s.CleanServices {
		if t == "all" || t == kind {
			return true
		}
	}
	return false
}

// greetWithButton sends the welcome message with one extra button row and
// returns the message id (0 when nothing was sent). Set by registerGreetings.
var greetWithButton func(ctx context.Context, chatID, userID int64, btn *gogram.Object) int

// joinGreetIDs drops the ids a join must never be greeted with: the bot
// itself, which Telegram reports as a joined member when it is added to a
// chat, and empty ids. Rose does the same ("Don't welcome yourself").
func joinGreetIDs(joined []int64, self int64) []int64 {
	out := make([]int64, 0, len(joined))
	for _, id := range joined {
		if id == 0 || id == self {
			continue
		}
		out = append(out, id)
	}
	return out
}

func registerGreetings(b *core.Bot) {
	var mu sync.Mutex
	last := map[int64][]int{} // chat -> previous welcome/goodbye message ids

	save := func(ctx context.Context, m *gogram.Message, mut func(s *store.Settings)) bool {
		s := b.Store.Settings(m.ChatID)
		mut(&s)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return false
		}
		return true
	}
	showText := func(ctx context.Context, m *gogram.Message, text string) {
		r := renderFmt(text, fillFor(ctx, b, m.FromID, m.ChatID))
		if r.HTML == "" {
			m.Reply(ctx, text)
			return
		}
		if _, err := b.SendMessage(ctx, sayChat(m), r.HTML, r.sendOpts(0)...); err != nil {
			m.Reply(ctx, text)
		}
	}

	b.OnCommand("welcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		f := strings.Fields(args)
		s := b.Store.Settings(m.ChatID)
		if len(f) == 1 && strings.EqualFold(f[0], "noformat") {
			wt := s.WelcomeText
			if wt == "" {
				wt = defaultWelcome
			}
			m.Reply(ctx, wt)
			return
		}
		if len(f) == 0 {
			cap := "CAPTCHAs are disabled."
			if s.Captcha {
				cap = "CAPTCHAs are enabled."
			}
			htmlReply(ctx, m, "<code>"+esc(fmt.Sprintf("I am currently welcoming users: %t\nI am currently deleting old welcomes: %t\nI am currently deleting service messages: %t\n%s\n\nMembers are currently welcomed with:",
				s.WelcomeOn(), s.CleanWelcome, cleansService(s, "join"), cap))+"</code>", nil)
			wt := s.WelcomeText
			if wt == "" {
				wt = defaultWelcome
			}
			showText(ctx, m, wt)
			return
		}
		v, ok := onOff(f[0])
		if !ok {
			m.Reply(ctx, yesNoText)
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.Welcome = v; s.WelcomeOff = !v }) {
			return
		}
		if v {
			m.Reply(ctx, "I'll be welcoming all new members from now on!")
		} else {
			m.Reply(ctx, "I'll stay quiet when new members join.")
		}
	}))
	b.OnCommand("setwelcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You need to give the welcome message some content!")
			return
		}
		if save(ctx, m, func(s *store.Settings) { s.WelcomeText = args }) {
			m.Reply(ctx, "The new welcome message has been saved!")
		}
	}))
	b.OnCommand("resetwelcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if save(ctx, m, func(s *store.Settings) { s.WelcomeText = "" }) {
			m.Reply(ctx, "The welcome message has been reset to default!")
		}
	}))

	b.OnCommand("goodbye", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		f := strings.Fields(args)
		s := b.Store.Settings(m.ChatID)
		if len(f) == 1 && strings.EqualFold(f[0], "noformat") {
			gt := s.GoodbyeText
			if gt == "" {
				gt = defaultGoodbye
			}
			m.Reply(ctx, gt)
			return
		}
		if len(f) == 0 {
			if s.GoodbyeText == "" {
				m.Reply(ctx, "No custom goodbye message has been set; members are bidden farewell with:")
				showText(ctx, m, defaultGoodbye)
				return
			}
			htmlReply(ctx, m, "<code>"+esc(fmt.Sprintf("I am currently saying goodbye to users: %t\nI am currently deleting old goodbyes: %t\nI am currently deleting service messages: %t\nNOTE: If your group has more than 50 members, it is possible that Clara will stop wishing users goodbye - this is a Telegram restriction.\n\nMembers are currently bidden farewell with:",
				s.GoodbyeOn(), s.CleanWelcome, cleansService(s, "leave")))+"</code>", nil)
			showText(ctx, m, s.GoodbyeText)
			return
		}
		v, ok := onOff(f[0])
		if !ok {
			m.Reply(ctx, yesNoText)
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.Goodbye = v; s.GoodbyeOff = !v }) {
			return
		}
		if v {
			m.Reply(ctx, "I'll be saying goodbye to any leavers from now on!")
		} else {
			m.Reply(ctx, "I'll stay quiet when people leave.")
		}
	}))
	b.OnCommand("setgoodbye", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You need to give the goodbye message some content!")
			return
		}
		if save(ctx, m, func(s *store.Settings) { s.GoodbyeText = args }) {
			m.Reply(ctx, "The new goodbye message has been saved!")
		}
	}))
	b.OnCommand("resetgoodbye", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if save(ctx, m, func(s *store.Settings) { s.GoodbyeText = "" }) {
			m.Reply(ctx, "The goodbye message has been reset to default!")
		}
	}))

	b.OnCommand("cleanwelcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		f := strings.Fields(args)
		if len(f) == 0 {
			// NOT CAPTURED when on: mirrors the captured "not currently" text.
			state := "not currently"
			if b.Store.Settings(m.ChatID).CleanWelcome {
				state = "currently"
			}
			m.Reply(ctx, "I am "+state+" deleting old welcome messages when new members join.\n\nTo change this setting, try this command again followed by one of yes/no/on/off")
			return
		}
		v, ok := onOff(f[0])
		if !ok {
			m.Reply(ctx, yesNoText)
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.CleanWelcome = v }) {
			return
		}
		if v {
			m.Reply(ctx, "I'll be deleting all old welcome/goodbye messages from now on!")
		} else {
			m.Reply(ctx, "I'll leave old welcome/goodbye messages.")
		}
	}))

	greet := func(ctx context.Context, chatID int64, userID int64, text string, clean bool, extra ...*gogram.Object) int {
		r := renderFmt(text, fillFor(ctx, b, userID, chatID))
		if r.HTML == "" {
			return 0
		}
		if len(extra) > 0 {
			if r.Keyboard == nil {
				r.Keyboard = gogram.NewInlineKeyboard()
			}
			r.Keyboard.Row(extra...)
		}
		if clean {
			mu.Lock()
			old := last[chatID]
			last[chatID] = nil
			mu.Unlock()
			if len(old) > 0 {
				b.DeleteMessages(ctx, chatID, old...)
			}
		}
		sent, err := b.SendMessage(ctx, chatID, r.HTML, r.sendOpts(0)...)
		if err != nil {
			// A chat Clara was just added to has no access hash for the MTProto
			// session yet, and a bot cannot refresh its own dialog list, so the
			// first send in a fresh chat fails. CHANNEL_PRIVATE shows up the same
			// way just after a re-add, while the session still thinks it is out.
			// The Bot API needs only the chat id, so fall back to it.
			msg := err.Error()
			if strings.Contains(msg, "no access hash") || strings.Contains(msg, "CHANNEL_PRIVATE") || strings.Contains(msg, "CHANNEL_INVALID") {
				if apiErr := botAPISendHTML(ctx, chatID, r.HTML); apiErr != nil {
					logf("greeting in %d failed: %v (bot api: %v)", chatID, err, apiErr)
					return 0
				}
				logf("greeting in %d sent through the bot api", chatID)
				return 0
			}
			logf("greeting in %d failed: %v", chatID, err)
			return 0
		}
		if clean && sent != nil {
			mu.Lock()
			last[chatID] = append(last[chatID], sent.ID)
			mu.Unlock()
		}
		if sent != nil {
			return sent.ID
		}
		return 0
	}
	greetWithButton = func(ctx context.Context, chatID, userID int64, btn *gogram.Object) int {
		s := b.Store.Settings(chatID)
		text := s.WelcomeText
		if text == "" {
			text = defaultWelcome
		}
		if btn == nil {
			return greet(ctx, chatID, userID, text, s.CleanWelcome)
		}
		return greet(ctx, chatID, userID, text, s.CleanWelcome, btn)
	}

	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if !m.Service || m.ChatID >= 0 {
			return
		}
		s := b.Store.Settings(m.ChatID)
		switch m.Action {
		case "messageActionChatAddUser", "messageActionChatJoinedByLink", "messageActionChatJoinedByRequest":
			if !s.WelcomeOn() {
				return
			}
			var joined []int64
			if m.Action == "messageActionChatAddUser" {
				for _, u := range m.ActionUsers {
					if id, ok := u.(int64); ok {
						joined = append(joined, id)
					}
				}
			} else {
				joined = append(joined, m.FromID)
			}
			text := s.WelcomeText
			if text == "" {
				text = defaultWelcome
			}
			for _, id := range joinGreetIDs(joined, b.Me().ID) {
				if captchaOwnsWelcome(ctx, b, m.ChatID, id) {
					continue // the captcha handler sends the welcome with its button
				}
				greet(ctx, m.ChatID, id, text, s.CleanWelcome)
			}
		case "messageActionChatDeleteUser":
			if !s.GoodbyeOn() {
				return
			}
			id := m.FromID
			if act := m.Raw.Obj("action"); act != nil && act.Int("user_id") != 0 {
				id = act.Int("user_id")
			}
			text := s.GoodbyeText
			if text == "" {
				text = defaultGoodbye
			}
			greet(ctx, m.ChatID, id, text, s.CleanWelcome)
		}
	})
}
