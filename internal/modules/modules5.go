package modules

// Batch 2 modules: antiraid and join captcha (Rose's antiraid/captcha modules).

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

// raidActive reports whether raid mode is on: -1 means on indefinitely,
// 0 means off, any other value is the unix time it switches off.
func raidActive(until, now int64) bool {
	return until == -1 || until > now
}

// raidDuration is the chat's default raid length (Rose default 6h).
func raidDuration(s store.Settings) int64 {
	if s.RaidTime > 0 {
		return s.RaidTime
	}
	return 6 * 3600
}

// humanDuration renders seconds like Rose's "6 hours".
func humanDuration(sec int64) string {
	switch {
	case sec%86400 == 0:
		n := sec / 86400
		if n == 1 {
			return "1 day"
		}
		return fmt.Sprintf("%d days", n)
	case sec%3600 == 0:
		n := sec / 3600
		if n == 1 {
			return "1 hour"
		}
		return fmt.Sprintf("%d hours", n)
	case sec%60 == 0:
		n := sec / 60
		if n == 1 {
			return "1 minute"
		}
		return fmt.Sprintf("%d minutes", n)
	default:
		return fmt.Sprintf("%d seconds", sec)
	}
}

func registerAntiraid(b *core.Bot) {
	var mu sync.Mutex
	joins := map[int64][]int64{} // chat -> recent join times, for autoantiraid

	b.OnCommand("antiraid", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		arg := strings.TrimSpace(strings.ToLower(args))
		if arg == "" {
			if raidActive(s.AntiraidUntil, time.Now().Unix()) {
				m.Reply(ctx, fmt.Sprintf("Raid mode is currently enabled in %s.", chatTitle(ctx, b, m.ChatID)))
				return
			}
			kb := gogram.NewInlineKeyboard().Row(
				gogram.CallbackButton("Enable raidmode", "antiraid_on"),
				gogram.CallbackButton("Cancel", "antiraid_cancel"))
			htmlReply(ctx, m, fmt.Sprintf("Raid mode is currently disabled in %s.\n\nWould you like to enable raid mode for %s?", esc(chatTitle(ctx, b, m.ChatID)), humanDuration(raidDuration(s))), kb)
			return
		}
		switch arg {
		case "on", "yes":
			s.AntiraidUntil = -1
		case "off", "no":
			s.AntiraidUntil = 0
		default:
			dur, ok := parseDuration(arg)
			if !ok {
				m.Reply(ctx, "That is not a valid time - use on, off, or a duration like 6h.")
				return
			}
			s.AntiraidUntil = time.Now().Unix() + dur
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if raidActive(s.AntiraidUntil, time.Now().Unix()) {
			m.Reply(ctx, "Raid mode has been enabled.")
		} else {
			m.Reply(ctx, "Raid mode has been disabled.")
		}
	}))
	b.OnCommand("raidtime", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		arg := strings.TrimSpace(strings.ToLower(args))
		if arg == "" {
			d := humanDuration(raidDuration(s))
			m.Reply(ctx, fmt.Sprintf("The raid mode duration in %s is %s.\nRaid mode will last %s, and then turn off automatically.", chatTitle(ctx, b, m.ChatID), d, d))
			return
		}
		dur, ok := parseDuration(arg)
		if !ok {
			m.Reply(ctx, "That is not a valid time - use something like 6h or 1d.")
			return
		}
		s.RaidTime = dur
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Raid time set to %s.", humanDuration(dur)))
	}))
	b.OnCommand("raidactiontime", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			cur := b.Store.Settings(m.ChatID).RaidActionTime
			if cur <= 0 {
				cur = 3600
			}
			d := humanDuration(cur)
			m.Reply(ctx, fmt.Sprintf("The raid action duration in %s is %s.\nAny users joining during a raid will be temporarily banned for %s.", chatTitle(ctx, b, m.ChatID), d, d))
			return
		}
		dur, ok := parseDuration(strings.TrimSpace(strings.ToLower(args)))
		if !ok {
			m.Reply(ctx, "That is not a valid time - use something like 1h or 30m.")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.RaidActionTime = dur
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Raid action time set to %s.", strings.TrimSpace(args)))
	}))
	b.OnCommand("autoantiraid", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		arg := strings.TrimSpace(strings.ToLower(args))
		s := b.Store.Settings(m.ChatID)
		if arg == "" {
			// Disabled wording captured from Rose; enabled wording is NOT CAPTURED.
			if s.AutoAntiraid == 0 {
				m.Reply(ctx, fmt.Sprintf("Automatic antiraid is currently disabled in %s.", chatTitle(ctx, b, m.ChatID)))
			} else {
				m.Reply(ctx, fmt.Sprintf("Automatic antiraid is currently enabled in %s: raid mode starts after %d joins per minute.", chatTitle(ctx, b, m.ChatID), s.AutoAntiraid))
			}
			return
		}
		if arg == "off" || arg == "no" {
			s.AutoAntiraid = 0
		} else {
			n, err := strconv.Atoi(arg)
			if err != nil || n < 1 {
				m.Reply(ctx, "Usage: /autoantiraid <number>|off")
				return
			}
			s.AutoAntiraid = n
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if s.AutoAntiraid == 0 {
			m.Reply(ctx, "Autoantiraid has been disabled.")
		} else {
			m.Reply(ctx, fmt.Sprintf("Autoantiraid has been set to %d joins per minute.", s.AutoAntiraid))
		}
	}))
	// Enable/cancel buttons for /antiraid with no arguments.
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if !b.IsAdmin(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "You need to be an admin to do this.", true)
			return
		}
		s := b.Store.Settings(q.ChatID)
		switch string(q.Data) {
		case "antiraid_on":
			dur := raidDuration(s)
			s.AntiraidUntil = time.Now().Unix() + dur
			if err := b.Store.SetSettings(q.ChatID, s); err != nil {
				q.Answer(ctx, "Could not save.", true)
				return
			}
			b.EditMessage(ctx, q.ChatID, q.MessageID, fmt.Sprintf("Raid mode has been enabled for %s.", humanDuration(dur)))
		case "antiraid_cancel":
			b.EditMessage(ctx, q.ChatID, q.MessageID, "Raid mode setup cancelled.")
		}
	}, "antiraid_")
	// Ban raiders on join; count joins for autoantiraid.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if !m.Service || m.ChatID >= 0 {
			return
		}
		var joined []int64
		switch m.Action {
		case "messageActionChatAddUser":
			for _, u := range m.ActionUsers {
				if id, ok := u.(int64); ok {
					joined = append(joined, id)
				}
			}
		case "messageActionChatJoinedByLink", "messageActionChatJoinedByRequest":
			joined = append(joined, m.FromID)
		default:
			return
		}
		now := time.Now().Unix()
		s := b.Store.Settings(m.ChatID)
		mu.Lock()
		for range joined {
			joins[m.ChatID] = append(joins[m.ChatID], now)
		}
		recent := joins[m.ChatID][:0]
		for _, t := range joins[m.ChatID] {
			if t >= now-60 {
				recent = append(recent, t)
			}
		}
		joins[m.ChatID] = recent
		count := len(recent)
		mu.Unlock()
		if s.AutoAntiraid > 0 && count >= s.AutoAntiraid && !raidActive(s.AntiraidUntil, now) {
			s.AntiraidUntil = now + 900
			if err := b.Store.SetSettings(m.ChatID, s); err == nil {
				b.SendMessage(ctx, m.ChatID, "Raid mode has been auto-enabled for 15 minutes due to join spam.")
			}
		}
		if !raidActive(s.AntiraidUntil, now) {
			return
		}
		banFor := s.RaidActionTime
		if banFor <= 0 {
			banFor = 3600
		}
		for _, id := range joined {
			if id == b.Me().ID {
				continue
			}
			b.BanFor(ctx, m.ChatID, id, now+banFor)
		}
	})
}

// pendingCaptcha is one unsolved join captcha.
type pendingCaptcha struct {
	MsgID  int
	Answer string // expected text/answer for math and text modes; "" for button mode
	Timer  *time.Timer
}

// captchaToggle handles /captcha and /captchas.
func captchaToggle(ctx context.Context, b *core.Bot, m *gogram.Message, args string) {
	s := b.Store.Settings(m.ChatID)
	switch strings.TrimSpace(strings.ToLower(args)) {
	case "on", "yes":
		s.Captcha = true
	case "off", "no":
		s.Captcha = false
	default:
		// Rose's bare /captcha replies with the join-mute status text.
		if s.Captcha {
			m.Reply(ctx, "Before being allowed to speak, people will be asked to complete a CAPTCHA.\nTo change this setting, try this command again followed by one of yes/no/on/off")
		} else {
			m.Reply(ctx, "Users will NOT be muted when joining the chat.\nTo change this setting, try this command again followed by one of yes/no/on/off")
		}
		return
	}
	if err := b.Store.SetSettings(m.ChatID, s); err != nil {
		m.Reply(ctx, "Could not save: "+err.Error())
		return
	}
	if s.Captcha {
		m.Reply(ctx, "CAPTCHAs have been enabled. New members will be muted until they solve one.")
	} else {
		m.Reply(ctx, "CAPTCHAs have been disabled.")
	}
}

func registerCaptcha(b *core.Bot) {
	var mu sync.Mutex
	pending := map[int64]map[int64]*pendingCaptcha{} // chat -> user -> captcha

	drop := func(chat, user int64) {
		mu.Lock()
		defer mu.Unlock()
		if p := pending[chat][user]; p != nil && p.Timer != nil {
			p.Timer.Stop()
		}
		delete(pending[chat], user)
	}

	b.OnCommand("welcomemute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		if strings.TrimSpace(args) == "" {
			if s.WelcomeMute {
				m.Reply(ctx, "Users will be muted when joining the chat.\nTo change this setting, try this command again followed by one of yes/no/on/off")
			} else {
				m.Reply(ctx, "Users will NOT be muted when joining the chat.\nTo change this setting, try this command again followed by one of yes/no/on/off")
			}
			return
		}
		v, ok := onOff(args)
		if !ok {
			m.Reply(ctx, yesNoText)
			return
		}
		s.WelcomeMute = v
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		// NOT CAPTURED: acknowledgements.
		if v {
			m.Reply(ctx, "Users will be muted when joining the chat.")
		} else {
			m.Reply(ctx, "Users will NOT be muted when joining the chat.")
		}
	}))
	b.OnCommand("captcha", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		captchaToggle(ctx, b, m, args)
	}))
	b.OnCommand("captchas", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		captchaToggle(ctx, b, m, args)
	}))
	captchaTimeCmd := func(ctx context.Context, m *gogram.Message, args string) {
		arg := strings.TrimSpace(strings.ToLower(args))
		s := b.Store.Settings(m.ChatID)
		if arg == "" {
			cur := "Users will stay muted until they use the CAPTCHA."
			if s.CaptchaMuteTime > 0 {
				cur = fmt.Sprintf("Users will be unmuted after %s if they haven't used the CAPTCHA.", humanDuration(s.CaptchaMuteTime))
			}
			note := ""
			if !s.Captcha {
				note = fmt.Sprintf("\nNote: CAPTCHAs are not currently enabled in %s.", chatTitle(ctx, b, m.ChatID))
			}
			m.Reply(ctx, cur+note+"\nTo change the CAPTCHA mute time, try this command again with a time value.\nExample time values: 4m = 4 minutes, 3h = 3 hours, 6d = 6 days, 5w = 5 weeks.")
			return
		}
		if arg == "off" || arg == "no" {
			s.CaptchaMuteTime = 0
		} else {
			dur, ok := parseDuration(arg)
			if !ok {
				m.Reply(ctx, "That is not a valid time - use something like 5m or 1h, or off.")
				return
			}
			s.CaptchaMuteTime = dur
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if s.CaptchaMuteTime == 0 {
			m.Reply(ctx, "Users will stay muted until they solve the CAPTCHA.")
		} else {
			m.Reply(ctx, fmt.Sprintf("Users will be automatically unmuted after %s if they haven't solved the CAPTCHA.", humanDuration(s.CaptchaMuteTime)))
		}
	}
	b.OnCommand("captchamutetime", needAdmin(b, captchaTimeCmd))
	b.OnCommand("captchatime", needAdmin(b, captchaTimeCmd))
	b.OnCommand("captchamode", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		mode := s.CaptchaMode
		if mode == "" {
			mode = "button"
		}
		arg := strings.TrimSpace(strings.ToLower(args))
		if arg == "" {
			desc := map[string]string{
				"button": "Button CAPTCHAs simply require a user to press a button in their welcome message to confirm they're human.",
				"math":   "Math CAPTCHAs require a user to solve a basic maths question.",
				"text":   "Text CAPTCHAs require a user to type a given word or phrase.",
				"text2":  "Text CAPTCHAs require a user to type a given word or phrase.",
			}[mode]
			m.Reply(ctx, fmt.Sprintf("The current CAPTCHA mode is: %s\n%s\n\nAvailable CAPTCHA modes are: button/math/text/text2", mode, desc))
			return
		}
		switch arg {
		case "button", "math", "text", "text2":
			s.CaptchaMode = arg
		default:
			m.Reply(ctx, fmt.Sprintf("'%s' is not a recognised CAPTCHA mode! Try one of: button/math/text/text2", strings.TrimSpace(args)))
			return
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("The CAPTCHA mode has been set to: %s", arg))
	}))
	b.OnCommand("captchakick", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		if strings.TrimSpace(args) == "" {
			t := chatTitle(ctx, b, m.ChatID)
			if s.CaptchaKick {
				m.Reply(ctx, fmt.Sprintf("CAPTCHA kicks are currently enabled in %s. Users that don't complete their CAPTCHA will be kicked from the chat.\nTo change this setting, try this command again followed by one of yes/no/on/off", t))
			} else {
				m.Reply(ctx, fmt.Sprintf("CAPTCHA kicks are currently disabled in %s. Users that don't complete their CAPTCHA are allowed to stay in the chat, muted, and can complete the CAPTCHA whenever.\nTo change this setting, try this command again followed by one of yes/no/on/off", t))
			}
			return
		}
		switch strings.TrimSpace(strings.ToLower(args)) {
		case "on", "yes":
			s.CaptchaKick = true
		case "off", "no":
			s.CaptchaKick = false
		default:
			m.Reply(ctx, "Usage: /captchakick on|off")
			return
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if s.CaptchaKick {
			m.Reply(ctx, "Users who fail the CAPTCHA will now be kicked.")
		} else {
			m.Reply(ctx, "Users who fail the CAPTCHA will stay muted, not kicked.")
		}
	}))
	b.OnCommand("captchakicktime", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		if strings.TrimSpace(args) == "" {
			kt := s.CaptchaKickTime
			if kt <= 0 {
				kt = 300
			}
			note := ""
			if !s.CaptchaKick {
				note = "\nNote: CAPTCHA kicks are currently disabled."
			}
			m.Reply(ctx, fmt.Sprintf("Users that haven't completed the CAPTCHA are kicked from %s after %s.%s\nTo change the CAPTCHA kick time, try this command again with a time value.\nExample time values: 4m = 4 minutes, 3h = 3 hours, 6d = 6 days, 5w = 5 weeks.", chatTitle(ctx, b, m.ChatID), humanDuration(kt), note))
			return
		}
		dur, ok := parseDuration(strings.TrimSpace(strings.ToLower(args)))
		if !ok {
			m.Reply(ctx, "That is not a valid time - use something like 5m or 1h.")
			return
		}
		s.CaptchaKickTime = dur
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("CAPTCHA kick time set to %s.", strings.TrimSpace(args)))
	}))
	b.OnCommand("captcharules", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		if strings.TrimSpace(args) == "" {
			st := "disabled"
			if s.CaptchaRules {
				st = "enabled"
			}
			m.Reply(ctx, "CAPTCHA rules are currently "+st+".\nTo change this setting, try this command again followed by one of yes/no/on/off")
			return
		}
		switch strings.TrimSpace(strings.ToLower(args)) {
		case "on", "yes":
			s.CaptchaRules = true
		case "off", "no":
			s.CaptchaRules = false
		default:
			m.Reply(ctx, "Usage: /captcharules on|off")
			return
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if s.CaptchaRules {
			m.Reply(ctx, "CAPTCHA messages will now include a rules button.")
		} else {
			m.Reply(ctx, "CAPTCHA messages will no longer include a rules button.")
		}
	}))
	b.OnCommand("setcaptchatext", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			cur := b.Store.Settings(m.ChatID).CaptchaText
			if cur == "" {
				cur = "Click here to prove you're human"
			}
			m.Reply(ctx, "Users will be welcomed with a button containing the following:\n"+cur+"\nTo change the text, try this command again followed by your new text")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.CaptchaText = args
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "The new CAPTCHA text has been saved!")
	}))
	b.OnCommand("resetcaptchatext", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		s.CaptchaText = ""
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "The CAPTCHA text has been reset to default!")
	}))

	// Mute new joins and ask the captcha.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if !m.Service || m.ChatID >= 0 {
			return
		}
		var joined []int64
		switch m.Action {
		case "messageActionChatAddUser":
			for _, u := range m.ActionUsers {
				if id, ok := u.(int64); ok {
					joined = append(joined, id)
				}
			}
		case "messageActionChatJoinedByLink", "messageActionChatJoinedByRequest":
			joined = append(joined, m.FromID)
		default:
			return
		}
		s := b.Store.Settings(m.ChatID)
		if !s.Captcha {
			if s.WelcomeMute {
				for _, id := range joined {
					if id != b.Me().ID && !b.IsAdmin(ctx, m.ChatID, id) {
						_ = b.Mute(ctx, m.ChatID, id)
					}
				}
			}
			return
		}
		mode := s.CaptchaMode
		if mode == "" {
			mode = "button"
		}
		kickIn := s.CaptchaKickTime
		if kickIn <= 0 {
			kickIn = 120
		}
		for _, id := range joined {
			if id == b.Me().ID || b.IsAdmin(ctx, m.ChatID, id) {
				continue
			}
			if err := b.Mute(ctx, m.ChatID, id); err != nil {
				if captchaOwnsWelcome(ctx, b, m.ChatID, id) {
					greetWithButton(ctx, m.ChatID, id, nil) // no rights to mute: just welcome
				}
				continue // nothing to enforce
			}
			u, _ := b.GetUser(ctx, id)
			name := "there"
			if u != nil && u.FirstName != "" {
				name = u.FirstName
			}
			text := s.CaptchaText
			if text == "" {
				text = fmt.Sprintf("Welcome %s! Please press the button below to prove you're human.", name)
			}
			var kb *gogram.InlineKeyboard
			answer := ""
			switch mode {
			case "math":
				a, c := rand.Intn(8)+1, rand.Intn(8)+1
				answer = strconv.Itoa(a + c)
				text = fmt.Sprintf("Welcome %s! Solve this to prove you're human: %d + %d = ?", name, a, c)
				opts := map[int]bool{a + c: true}
				var row []int
				for len(row) < 4 {
					n := a + c + rand.Intn(5) - 2
					if n >= 0 && !opts[n] {
						opts[n] = true
						row = append(row, n)
					}
				}
				row[rand.Intn(4)] = a + c
				var btns []*gogram.Object
				for _, n := range row {
					btns = append(btns, gogram.CallbackButton(strconv.Itoa(n), fmt.Sprintf("captcha:%d:%d:%d", m.ChatID, id, n)))
				}
				kb = gogram.NewInlineKeyboard().Row(btns...)
			case "text", "text2":
				answer = "human"
				text = fmt.Sprintf("Welcome %s! Type the word \"human\" to prove you're not a bot.", name)
			default:
				kb = gogram.NewInlineKeyboard().Row(gogram.CallbackButton("Click here to prove you're human", fmt.Sprintf("captcha:%d:%d:", m.ChatID, id)))
			}
			if s.CaptchaRules && s.Rules != "" {
				if kb == nil {
					kb = gogram.NewInlineKeyboard()
				}
				kb.Row(gogram.URLButton("📜 Rules", fmt.Sprintf("https://t.me/%s?start=%d", b.Me().Username, m.ChatID)))
			}
			sentID := 0
			if captchaOwnsWelcome(ctx, b, m.ChatID, id) && !(s.CaptchaRules && s.Rules != "") && s.CaptchaText == "" {
				// Rose puts the button under the welcome message itself.
				btn := gogram.CallbackButton("Click here to prove you're human", fmt.Sprintf("captcha:%d:%d:", m.ChatID, id))
				sentID = greetWithButton(ctx, m.ChatID, id, btn)
			}
			if sentID == 0 {
				opts := []gogram.SendOption{}
				if kb != nil {
					opts = append(opts, gogram.Markup(kb.Object()))
				}
				sent, err := b.SendMessage(ctx, m.ChatID, text, opts...)
				if err != nil {
					b.Unmute(ctx, m.ChatID, id)
					continue
				}
				if sent != nil {
					sentID = sent.ID
				}
			}
			chat, user := m.ChatID, id
			p := &pendingCaptcha{Answer: answer}
			p.MsgID = sentID
			p.Timer = time.AfterFunc(time.Duration(kickIn)*time.Second, func() {
				mu.Lock()
				_, stillPending := pending[chat][user]
				mu.Unlock()
				if !stillPending {
					return
				}
				drop(chat, user)
				if b.Store.Settings(chat).CaptchaKick {
					b.Kick(context.Background(), chat, user)
				}
			})
			mu.Lock()
			if pending[chat] == nil {
				pending[chat] = map[int64]*pendingCaptcha{}
			}
			pending[chat][user] = p
			mu.Unlock()
		}
	})
	// Captcha button answers.
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		parts := strings.Split(string(q.Data), ":")
		if len(parts) != 4 {
			return
		}
		chat, _ := strconv.ParseInt(parts[1], 10, 64)
		user, _ := strconv.ParseInt(parts[2], 10, 64)
		if q.FromID != user {
			q.Answer(ctx, "This CAPTCHA isn't for you!", true)
			return
		}
		mu.Lock()
		p := pending[chat][user]
		mu.Unlock()
		if p == nil {
			q.Answer(ctx, "You're already verified!", false)
			return
		}
		if p.Answer != "" && parts[3] != p.Answer {
			q.Answer(ctx, "Wrong answer, try again!", true)
			return
		}
		drop(chat, user)
		b.Unmute(ctx, chat, user)
		if p.MsgID != 0 {
			b.DeleteMessages(ctx, chat, p.MsgID)
		}
		q.Answer(ctx, "You're verified - welcome!", false)
	}, "captcha:")
	// Text captcha answers arrive as normal messages.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.ChatID >= 0 {
			return
		}
		mu.Lock()
		p := pending[m.ChatID][m.FromID]
		mu.Unlock()
		if p == nil || p.Answer == "" {
			return
		}
		if !strings.EqualFold(strings.TrimSpace(m.Text), p.Answer) {
			return
		}
		chat, user := m.ChatID, m.FromID
		drop(chat, user)
		b.Unmute(ctx, chat, user)
		if p.MsgID != 0 {
			b.DeleteMessages(ctx, chat, p.MsgID)
		}
		b.DeleteMessages(ctx, chat, m.ID)
	})
}

// captchaOwnsWelcome reports whether the join captcha sends the welcome
// message itself (button mode with the welcome on), so the button sits under
// the welcome like Rose's does and no second message is sent.
func captchaOwnsWelcome(ctx context.Context, b *core.Bot, chat, user int64) bool {
	s := b.Store.Settings(chat)
	if !s.Captcha || !s.WelcomeOn() || greetWithButton == nil {
		return false
	}
	if s.CaptchaMode != "" && s.CaptchaMode != "button" {
		return false
	}
	return user != b.Me().ID && !b.IsAdmin(ctx, chat, user)
}
