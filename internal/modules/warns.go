package modules

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

const defaultWarnLimit = 3

var punishModes = "ban/mute/kick/tban/tmute"

func warnLimitOf(s store.Settings) int {
	if s.WarnLimit > 0 {
		return s.WarnLimit
	}
	return defaultWarnLimit
}

// modeWord describes a punishment the way the classic bot words it ("banned",
// "temporarily muted for 3 days").
func modeWord(mode string, secs int64) string {
	switch mode {
	case "mute":
		return "muted"
	case "kick":
		return "kicked"
	case "tban":
		return "temporarily banned for " + humanDuration(secs)
	case "tmute":
		return "temporarily muted for " + humanDuration(secs)
	}
	return "banned"
}

// parseMode reads "<mode> [duration]" for /warnmode and /floodmode.
func parseMode(args string) (mode string, secs int64, errText string) {
	f := strings.Fields(strings.ToLower(args))
	if len(f) == 0 {
		return "", 0, ""
	}
	mode = f[0]
	switch mode {
	case "ban", "mute", "kick":
		return mode, 0, ""
	case "tban", "tmute":
		if len(f) < 2 {
			return "", 0, "Looks like you're trying to set a temporary value for warnings, but haven't specified a time; use /setwarnmode tban <timevalue>.\nExample time values: 4m = 4 minutes, 3h = 3 hours, 6d = 6 days, 5w = 5 weeks."
		}
		d, ok := parseDuration(f[1])
		if !ok {
			return "", 0, "Invalid time amount specified."
		}
		return mode, d, ""
	}
	return "", 0, fmt.Sprintf("Unknown type '%s'. Please use one of: %s", f[0], punishModes)
}

// punish applies a warn/flood/blocklist mode to a user.
func punish(ctx context.Context, b *core.Bot, chatID, userID int64, mode string, secs int64) error {
	switch mode {
	case "mute":
		return b.Mute(ctx, chatID, userID)
	case "kick":
		return b.Kick(ctx, chatID, userID)
	case "tban":
		return b.BanFor(ctx, chatID, userID, time.Now().Unix()+secs)
	case "tmute":
		return b.MuteFor(ctx, chatID, userID, time.Now().Unix()+secs)
	}
	return b.Ban(ctx, chatID, userID)
}

// reasonAfterTarget is the command text that follows the target: all of it
// when the command replies to a message, else everything after the first word.
func reasonAfterTarget(m *gogram.Message, args string) string {
	args = strings.TrimSpace(args)
	if m.ReplyToMessageID != 0 {
		return args
	}
	_, rest, _ := strings.Cut(args, " ")
	return strings.TrimSpace(rest)
}

// warnUser adds a warn and reports it in the chat (or silently).
func warnUser(ctx context.Context, b *core.Bot, m *gogram.Message, chatID int64, u *gogram.User, reason string, silent bool) {
	s := b.Store.Settings(chatID)
	b.Store.ExpireWarns(chatID, u.ID, s.WarnTime)
	n, err := b.Store.AddWarnReason(chatID, u.ID, reason)
	if err != nil {
		if !silent {
			m.Reply(ctx, "Could not save the warn: "+err.Error())
		}
		return
	}
	limit := warnLimitOf(s)
	say := func(text string, kb *gogram.InlineKeyboard) {
		if !silent {
			htmlReply(ctx, m, text, kb)
		}
	}
	if n >= limit {
		reasons := b.Store.Reasons(chatID, u.ID)
		b.Store.ResetWarns(chatID, u.ID)
		mode := s.WarnMode
		word := modeWord(mode, s.WarnModeTime)
		if err := punish(ctx, b, chatID, u.ID, mode, s.WarnModeTime); err != nil {
			say(fmt.Sprintf("%d warnings, %s should have been %s, but I couldn't do it!", limit, mentionUser(u), word), nil)
			return
		}
		out := fmt.Sprintf("That's %d/%d warnings; %s is %s!", n, limit, mentionUser(u), word)
		if len(reasons) > 0 {
			out += "\nReasons:"
			for i, r := range reasons {
				out += fmt.Sprintf("\n%d: %s", i+1, esc(r))
			}
		}
		say(out, nil)
		return
	}
	out := fmt.Sprintf("User %s has %d/%d warnings; be careful!", mentionUser(u), n, limit)
	if reason != "" {
		out += "\nReason:\n" + esc(reason)
	}
	kb := gogram.NewInlineKeyboard().Row(gogram.CallbackButton("Remove warn (admin only)", fmt.Sprintf("rm_warn(%d)", u.ID)))
	say(out, kb)
}

func registerWarns(b *core.Bot) {
	b.OnCommand("warn", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "I'm not going to warn an admin!")
			return
		}
		reason := reasonAfterTarget(m, args)
		warnUser(ctx, b, m, m.ChatID, u, reason, false)
		extra := ""
		if reason != "" {
			extra = "<b>Reason</b>: " + esc(reason)
		}
		logAction(ctx, b, m, m.ChatID, "admin", "WARN", u, extra)
	}))
	b.OnCommand("dwarn", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		msgID, rest, ok := messageActionTarget(ctx, b, m, args)
		if !ok {
			m.Reply(ctx, "Reply to a message, or give me the id of one, to delete it and warn the user.")
			return
		}
		u, err := actionUser(ctx, b, m, msgID, rest)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "I'm not going to warn an admin!")
			return
		}
		b.DeleteMessages(ctx, m.ChatID, msgID)
		warnUser(ctx, b, m, m.ChatID, u, strings.TrimSpace(rest), false)
	}))
	b.OnCommand("swarn", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		b.DeleteMessages(ctx, sayChat(m), m.ID)
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			return
		}
		warnUser(ctx, b, m, m.ChatID, u, reasonAfterTarget(m, args), true)
	}))
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		data := string(q.Data)
		if !strings.HasPrefix(data, "rm_warn(") || !strings.HasSuffix(data, ")") {
			return
		}
		id, _ := strconv.ParseInt(data[len("rm_warn("):len(data)-1], 10, 64)
		if !b.IsAdmin(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "You need to be an admin to do this.", true)
			return
		}
		admin, _ := b.GetUser(ctx, q.FromID)
		name := ""
		if admin != nil {
			name = admin.FirstName
		}
		ok, err := b.Store.RemoveWarn(q.ChatID, id)
		if err != nil || !ok {
			b.EditMessage(ctx, callbackHome(q), q.MessageID, "User has already has no warns.", gogram.Parse("html"))
			return
		}
		b.EditMessage(ctx, callbackHome(q), q.MessageID, fmt.Sprintf("Warn removed by %s.", mention(q.FromID, name)), gogram.Parse("html"))
	}, "rm_warn(")
	b.OnCommand("warns", func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			u = &gogram.User{ID: m.FromID}
			if fu, ferr := b.GetUser(ctx, m.FromID); ferr == nil && fu != nil {
				u = fu
			}
		}
		s := b.Store.Settings(m.ChatID)
		n := b.Store.ExpireWarns(m.ChatID, u.ID, s.WarnTime)
		if n == 0 {
			htmlReply(ctx, m, fmt.Sprintf("User %s has no warnings!", mentionUser(u)), nil)
			return
		}
		out := fmt.Sprintf("User %s has %d/%d warnings.", mentionUser(u), n, warnLimitOf(s))
		var lines []string
		for _, r := range b.Store.Reasons(m.ChatID, u.ID) {
			if r != "" {
				lines = append(lines, "\n - "+esc(r))
			}
		}
		if len(lines) > 0 {
			out += " Reasons are:" + strings.Join(lines, "")
		}
		htmlReply(ctx, m, out, nil)
	})
	for _, cmdName := range []string{"rmwarn", "unwarn"} {
		b.OnCommand(cmdName, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			u, err := targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			ok, err := b.Store.RemoveWarn(m.ChatID, u.ID)
			if err != nil || !ok {
				htmlReply(ctx, m, fmt.Sprintf("User %s has no warnings to delete!", mentionUser(u)), nil)
				return
			}
			htmlReply(ctx, m, fmt.Sprintf("Removed %s's last warn.", mentionUser(u)), nil)
			logAction(ctx, b, m, m.ChatID, "admin", "RMWARN", u, "Last warn removed.") // text NOT CAPTURED
		}))
	}
	for _, name := range []string{"resetwarn", "resetwarns"} {
		b.OnCommand(name, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			u, err := targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			if b.Store.Warns(m.ChatID, u.ID) == 0 {
				htmlReply(ctx, m, fmt.Sprintf("User %s has no warnings to delete!", mentionUser(u)), nil)
				return
			}
			if err := b.Store.ResetWarns(m.ChatID, u.ID); err != nil {
				m.Reply(ctx, "Could not reset: "+err.Error())
				return
			}
			htmlReply(ctx, m, fmt.Sprintf("User %s has had all their previous warns removed.", mentionUser(u)), nil)
			logAction(ctx, b, m, m.ChatID, "admin", "RMWARN", u, "All warns removed.")
		}))
	}
	registerWarnSettings(b)
}

// confirmAll asks the chat creator to confirm a destructive "all" command.
// The buttons are stacked. done and cancelled are the
// texts the prompt is edited to.
func confirmAll(b *core.Bot, cmd, prompt, yes, yesData, done, cancelled string, do func(ctx context.Context, chatID int64)) {
	b.OnCommand(cmd, func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID >= 0 {
			m.Reply(ctx, "This command is made to be used in group chats.")
			return
		}
		if !b.IsCreator(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "Only the chat creator can do that.")
			return
		}
		kb := gogram.NewInlineKeyboard().
			Row(gogram.CallbackButton(yes, yesData)).
			Row(gogram.CallbackButton("Cancel", yesData+"_cancel"))
		htmlReply(ctx, m, "<b>"+fmt.Sprintf(prompt, esc(chatTitle(ctx, b, m.ChatID)))+"</b>", kb)
	})
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if !b.IsCreator(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "Only the chat creator can do that.", true)
			return
		}
		if string(q.Data) == yesData {
			do(ctx, q.ChatID)
			b.EditMessage(ctx, callbackHome(q), q.MessageID, done)
			return
		}
		b.EditMessage(ctx, callbackHome(q), q.MessageID, cancelled)
	}, yesData)
}

func registerWarnSettings(b *core.Bot) {
	confirmAll(b, "resetallwarns", "Are you sure you would like to reset ALL warnings in %s? This action cannot be undone.",
		"Reset all warnings", "resetallwarns", "Reset all chat warnings.", "Resetting of all warnings has been cancelled.",
		func(ctx context.Context, chat int64) { b.Store.ResetAllWarns(chat) })
	b.OnCommand("warnings", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		mode := strings.TrimPrefix(modeWord(s.WarnMode, s.WarnModeTime), "temporarily ")
		exp := "Warnings do not expire."
		if s.WarnTime > 0 {
			exp = "Warnings expire after " + humanDuration(s.WarnTime) + "."
		}
		m.Reply(ctx, fmt.Sprintf("There is a %d warning limit in %s. When that limit is reached, the user will be %s.\n%s",
			warnLimitOf(s), chatTitle(ctx, b, m.ChatID), mode, exp))
	}))
	for _, cmdName := range []string{"warnlimit", "setwarnlimit"} {
		b.OnCommand(cmdName, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			s := b.Store.Settings(m.ChatID)
			arg := strings.TrimSpace(args)
			if arg == "" {
				htmlReply(ctx, m, fmt.Sprintf("The current warn limit is: %d\nWhen this is reached, users will be %s.\n\nTo change the warn limit, use this command again, specifying the amount of warns.\neg: <code>/warnlimit 6</code>",
					warnLimitOf(s), modeWord(s.WarnMode, s.WarnModeTime)), nil)
				return
			}
			n, err := strconv.Atoi(arg)
			if err != nil {
				m.Reply(ctx, arg+" is not a valid integer.")
				return
			}
			if n < 1 {
				m.Reply(ctx, "The warn limit has to be at least 1.")
				return
			}
			s.WarnLimit = n
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, fmt.Sprintf("Warn limit settings for %s have been updated to %d.", chatTitle(ctx, b, m.ChatID), n))
		}))
	}
	for _, cmdName := range []string{"warnmode", "setwarnmode"} {
		b.OnCommand(cmdName, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			s := b.Store.Settings(m.ChatID)
			if strings.TrimSpace(args) == "" {
				htmlReply(ctx, m, fmt.Sprintf("Users who go over the warning limit are currently: %s\n\nTo change the warn mode, use this command again, with one of %s.\neg: <code>/warnmode ban</code>",
					modeWord(s.WarnMode, s.WarnModeTime), punishModes), nil)
				return
			}
			mode, secs, errText := parseMode(args)
			if errText != "" {
				m.Reply(ctx, errText)
				return
			}
			s.WarnMode, s.WarnModeTime = mode, secs
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, "Updated warning mode to: "+modeWord(mode, secs))
		}))
	}
	for _, cmdName := range []string{"warntime", "setwarntime"} {
		b.OnCommand(cmdName, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			s := b.Store.Settings(m.ChatID)
			arg := strings.ToLower(strings.TrimSpace(args))
			if arg == "" {
				if s.WarnTime == 0 {
					htmlReply(ctx, m, "Warnings currently do not expire. They will remain until removed manually.\n\nTo change the warn duration, use this command again, specifying how long the warning should last for.\neg: <code>/warntime 21d</code>\nExample time values: 4m = 4 minutes, 3h = 3 hours, 6d = 6 days, 5w = 5 weeks.", nil)
				} else {
					htmlReply(ctx, m, fmt.Sprintf("Warnings currently expire after %s.\n\nTo change the warn duration, use this command again, specifying how long the warning should last for.\neg: <code>/warntime 21d</code>\nExample time values: 4m = 4 minutes, 3h = 3 hours, 6d = 6 days, 5w = 5 weeks.", humanDuration(s.WarnTime)), nil)
				}
				return
			}
			if arg == "off" || arg == "no" || arg == "0" {
				s.WarnTime = 0
				b.Store.SetSettings(m.ChatID, s)
				m.Reply(ctx, "The warn time has been disabled. Warns will now last forever.")
				return
			}
			d, ok := parseDuration(arg)
			if !ok {
				m.Reply(ctx, "Invalid time amount specified.")
				return
			}
			s.WarnTime = d
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, "The warn time has been set to "+humanDuration(d)+". Older warns will be automatically removed.")
		}))
	}
	b.OnCommand("lockwarns", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		arg := strings.ToLower(strings.TrimSpace(args))
		switch arg {
		case "":
			if s.LockWarns {
				m.Reply(ctx, fmt.Sprintf("I am currently warning all users who try to use locked message types in %s, and deleting the messages.", chatTitle(ctx, b, m.ChatID)))
			} else {
				m.Reply(ctx, fmt.Sprintf("I am NOT warning all users who try to use locked message types in %s. I will simply delete the messages.", chatTitle(ctx, b, m.ChatID)))
			}
		case "on", "yes":
			s.LockWarns = true
			b.Store.SetSettings(m.ChatID, s)
			m.Reply(ctx, "Lock warns have been enabled. Any user using locked messages will be warned, as well has have their message deleted.")
		case "off", "no":
			s.LockWarns = false
			b.Store.SetSettings(m.ChatID, s)
			m.Reply(ctx, "Lock warns have been disabled. Any user using locked messages will no longer be warned, and will only have their message deleted.")
		default:
			m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
		}
	}))
}
