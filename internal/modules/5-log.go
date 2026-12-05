package modules

// Rose's log channel module. A channel is bound to a chat by sending /setlog
// in the channel and forwarding that message to the group. Actions are logged
// per category; /nolog switches a category off.
//
// Strings marked NOT CAPTURED are placeholders until Rose's replies are
// captured live.

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

// logCategories are the log categories in display order.
var logCategories = []struct{ name, desc string }{
	{"settings", "Bot settings which can be toggled or edited - such as blocklists, welcomes, rules, etc."},
	{"admin", "Admin actions - such as bans, mutes, kicks, and warns."},
	{"user", "User actions - such as kickme, or joining/leaving."},
	{"automated", "Automated admin actions taken after locks, blocklists, or antiflood have been triggered"},
	{"reports", "Reports from users - through @admin, or /report."},
	{"other", "Logs regarding extra features, such as notes and filters."},
}

func validLogCategory(s string) bool {
	for _, c := range logCategories {
		if c.name == s {
			return true
		}
	}
	return false
}

// channelFromForward returns the channel id a message was forwarded from,
// or 0.
func channelFromForward(m *gogram.Message) int64 {
	if m.Raw == nil {
		return 0
	}
	fwd := m.Raw.Obj("fwd_from")
	if fwd == nil {
		return 0
	}
	from := fwd.Obj("from_id")
	if from == nil || from.Name != "peerChannel" {
		return 0
	}
	return -1000000000000 - from.Int("channel_id")
}

// logEnabled reports whether a category would be logged in a chat.
func logEnabled(s store.Settings, category string) bool {
	return s.LogChannel != 0 && !s.LogOff[category]
}

// logEvent sends a line to the chat's log channel when the category is on.
func logEvent(ctx context.Context, b *core.Bot, chatID int64, category, text string) {
	s := b.Store.Settings(chatID)
	if !logEnabled(s, category) {
		return
	}
	if _, err := b.SendMessage(ctx, s.LogChannel, text, gogram.Silent()); err != nil {
		logf("log channel %d for %d: %v", s.LogChannel, chatID, err)
	}
}

func registerLogChannel(b *core.Bot) {
	// Lines the store's helpers log go to the "other" category.
	b.Store.SetLogger(func(ctx context.Context, chat int64, text string) {
		logEvent(ctx, b, chat, "other", text)
	})

	save := func(ctx context.Context, m *gogram.Message, mut func(s *store.Settings)) bool {
		s := b.Store.Settings(m.ChatID)
		mut(&s)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return false
		}
		return true
	}

	b.OnCommand("logchannel", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		if s.LogChannel == 0 || chatTitle(ctx, b, s.LogChannel) == "" {
			m.Reply(ctx, "There are no log channels assigned to this chat.")
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("I am currently logging admin actions in '%s'.", esc(chatTitle(ctx, b, s.LogChannel))), nil)
	}))

	b.OnCommand("setlog", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.Post {
			m.Reply(ctx, "Now, forward the previous message (your /setlog command) to the chat you wish to log here.")
			return
		}
		if m.ChatID > 0 {
			m.Reply(ctx, "This command works in groups.")
			return
		}
		if !b.IsAdmin(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "You need to be an admin to do that.")
			return
		}
		ch := channelFromForward(m)
		if ch == 0 {
			m.Reply(ctx, "You need to forward the /setlog message from a channel to set that channel as this chat's log channel. More info in /help.")
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.LogChannel = ch }) {
			return
		}
		notice := fmt.Sprintf("This channel has been set as the log channel for %s. All new admin actions will be logged here.", chatTitle(ctx, b, m.ChatID))
		b.SendMessage(ctx, ch, notice)
		m.Reply(ctx, notice) // group reply NOT CAPTURED
	})

	b.OnCommand("unsetlog", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		if s.LogChannel == 0 {
			m.Reply(ctx, "There are no log channels assigned to this chat.") // NOT CAPTURED
			return
		}
		old := s.LogChannel
		if !save(ctx, m, func(s *store.Settings) { s.LogChannel = 0 }) {
			return
		}
		b.SendMessage(ctx, old, fmt.Sprintf("Channel has been unlinked from %s.", chatTitle(ctx, b, m.ChatID))) // NOT CAPTURED
		m.Reply(ctx, "Successfully unset log channel. Admin actions will no longer be logged.")
	}))

	b.OnCommand("logcategories", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		var lines []string
		for _, c := range logCategories {
			lines = append(lines, fmt.Sprintf("- <code>%s</code>: %s", c.name, esc(c.desc)))
		}
		htmlReply(ctx, m, "The following log categories are supported:\n"+strings.Join(lines, "\n")+"\nEnable or disable them to change what data is logged in your logchannel.", nil)
	}))

	toggle := func(on bool) func(ctx context.Context, m *gogram.Message, args string) {
		return needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			cats := strings.Fields(strings.ToLower(args))
			verb := "disable"
			if on {
				verb = "enable"
			}
			if len(cats) == 0 {
				htmlReply(ctx, m, fmt.Sprintf("You need to specify which categories to %s.\n%s\n\n\nCheck supported categories through <code>/logcategories</code>.",
					verb, enabledCategoriesText(b.Store.Settings(m.ChatID))), nil)
				return
			}
			var unknown []string
			for _, c := range cats {
				if !validLogCategory(c) {
					unknown = append(unknown, "- "+c)
				}
			}
			if len(unknown) > 0 {
				htmlReply(ctx, m, "Unknown log categories:\n"+esc(strings.Join(unknown, "\n"))+"\nCheck supported categories through <code>/logcategories</code>.", nil)
				return
			}
			if !save(ctx, m, func(s *store.Settings) {
				if s.LogOff == nil {
					s.LogOff = map[string]bool{}
				}
				for _, c := range cats {
					if on {
						delete(s.LogOff, c)
					} else {
						s.LogOff[c] = true
					}
				}
			}) {
				return
			}
			word := "Disabled"
			if on {
				word = "Enabled"
			}
			m.Reply(ctx, fmt.Sprintf("%s log categories: %s", word, strings.Join(cats, ", ")))
			state := "disabled"
			if on {
				state = "enabled"
			}
			var lines []string
			for _, c := range cats {
				lines = append(lines, "- "+c)
			}
			logAction(ctx, b, m, m.ChatID, "settings", "LOGCHANNEL", nil,
				fmt.Sprintf("The following log categories have been %s:\n%s", state, esc(strings.Join(lines, "\n"))))
		})
	}
	b.OnCommand("log", toggle(true))
	b.OnCommand("nolog", toggle(false))

	b.OnCommand("checkchat", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		if s.LogChannel == 0 {
			m.Reply(ctx, "There are no log channels assigned to this chat.") // NOT CAPTURED
			return
		}
		if _, err := b.SendMessage(ctx, s.LogChannel, "Log channel check for "+chatTitle(ctx, b, m.ChatID)); err != nil {
			m.Reply(ctx, "I can't send messages to the log channel. Make sure I'm an admin there.") // NOT CAPTURED
		}
	}))
}

// enabledCategoriesText is the "Currently enabled categories" block.
func enabledCategoriesText(s store.Settings) string {
	var sb strings.Builder
	sb.WriteString("Currently enabled categories:")
	for _, c := range logCategories {
		if !s.LogOff[c.name] {
			sb.WriteString("\n- <code>" + c.name + "</code>")
		}
	}
	return sb.String()
}

// buildLogText renders one log channel entry in Rose's layout. userName is
// empty for entries with no target user; link is empty when the chat has no
// message links; extra goes on the lines after the link.
func buildLogText(tag, chatTitle string, adminID int64, adminName string, userID int64, userName, link, extra string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "<a href=\"tg://search_hashtag?hashtag=%s\">#%s</a>:\n<b>Chat</b>: %s\n", tag, tag, esc(chatTitle))
	fmt.Fprintf(&sb, "<b>Admin</b>: <a href=\"tg://user?id=%d\">%s</a> (ID: <code>%d</code>)\n", adminID, esc(adminName), adminID)
	if userName != "" || userID != 0 {
		fmt.Fprintf(&sb, "<b>User</b>: %s (ID: <code>%d</code>)\n", esc(userName), userID)
	}
	if link != "" {
		fmt.Fprintf(&sb, "<b>Message link</b>: <a href=\"%s\">link</a>\n", link)
	}
	sb.WriteString(extra)
	return strings.TrimRight(sb.String(), "\n")
}

// logAction posts an entry for an admin action to the chat's log channel when
// its category is on. user is the target, when the action has one.
func logAction(ctx context.Context, b *core.Bot, m *gogram.Message, chatID int64, category, tag string, user *gogram.User, extra string) {
	s := b.Store.Settings(chatID)
	if !logEnabled(s, category) {
		return
	}
	var uid int64
	var uname string
	if user != nil {
		uid, uname = user.ID, strings.TrimSpace(user.FirstName+" "+user.LastName)
	}
	text := buildLogText(tag, chatTitle(ctx, b, chatID), m.FromID, firstName(ctx, b, m.FromID), uid, uname, msgLink(m.ChatID, m.ID), extra)
	if _, err := b.SendMessage(ctx, s.LogChannel, text, gogram.Parse("html"), gogram.DisablePreview(), gogram.Silent()); err != nil {
		logf("log channel %d for %d: %v", s.LogChannel, chatID, err)
	}
}

// disabledLogCategories lists the categories switched off, sorted.
func disabledLogCategories(s store.Settings) []string {
	var out []string
	for k, v := range s.LogOff {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// reasonExtra renders the optional reason line of a log entry.
func reasonExtra(reason string) string {
	if strings.TrimSpace(reason) == "" {
		return ""
	}
	return "<b>Reason</b>: " + esc(reason)
}
