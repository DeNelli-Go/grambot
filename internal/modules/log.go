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
	{"settings", "Changes to the chat settings, such as locks, welcome and rules."},
	{"admin", "Admin actions: bans, mutes, kicks, warns, pins and purges."},
	{"user", "Things users do: joins, leaves and reports."},
	{"automated", "Actions the bot took on its own: antiflood, blocklists, captchas."},
	{"reports", "User reports sent to the admins."},
	{"other", "Everything else."},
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
		if s.LogChannel == 0 {
			m.Reply(ctx, "No log channel has been set for this chat!") // NOT CAPTURED
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("This group has all it's logs sent to: <b>%s</b> (<code>%d</code>)", // NOT CAPTURED
			esc(chatTitle(ctx, b, s.LogChannel)), s.LogChannel), nil)
	}))

	b.OnCommand("setlog", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.Post {
			// Sent in the channel: ask for the forward.
			m.Reply(ctx, "Now, forward the /setlog to the group you want to tie this channel to!") // NOT CAPTURED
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
			m.Reply(ctx, "Send /setlog in your log channel first, then forward that message here.") // NOT CAPTURED
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.LogChannel = ch }) {
			return
		}
		b.SendMessage(ctx, ch, fmt.Sprintf("This channel has been set as the log channel for %s.", chatTitle(ctx, b, m.ChatID))) // NOT CAPTURED
		m.Reply(ctx, "Successfully set log channel!")                                                                            // NOT CAPTURED
	})

	b.OnCommand("unsetlog", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		if s.LogChannel == 0 {
			m.Reply(ctx, "No log channel has been set for this chat!") // NOT CAPTURED
			return
		}
		old := s.LogChannel
		if !save(ctx, m, func(s *store.Settings) { s.LogChannel = 0 }) {
			return
		}
		b.SendMessage(ctx, old, fmt.Sprintf("Channel has been unlinked from %s.", chatTitle(ctx, b, m.ChatID))) // NOT CAPTURED
		m.Reply(ctx, "Log channel has been un-set.")                                                            // NOT CAPTURED
	}))

	b.OnCommand("logcategories", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		var lines []string
		for _, c := range logCategories {
			lines = append(lines, fmt.Sprintf("- <code>%s</code>: %s", c.name, esc(c.desc)))
		}
		htmlReply(ctx, m, "These are the currently supported log categories:\n"+strings.Join(lines, "\n"), nil) // NOT CAPTURED
	}))

	toggle := func(on bool) func(ctx context.Context, m *gogram.Message, args string) {
		return needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			cat := strings.ToLower(strings.TrimSpace(args))
			if cat == "" {
				m.Reply(ctx, "You need to specify a log category! Use /logcategories to see them.") // NOT CAPTURED
				return
			}
			if !validLogCategory(cat) {
				m.Reply(ctx, fmt.Sprintf("'%s' is not a recognised log category.", cat)) // NOT CAPTURED
				return
			}
			if !save(ctx, m, func(s *store.Settings) {
				if s.LogOff == nil {
					s.LogOff = map[string]bool{}
				}
				if on {
					delete(s.LogOff, cat)
				} else {
					s.LogOff[cat] = true
				}
			}) {
				return
			}
			if on {
				m.Reply(ctx, fmt.Sprintf("Enabled logging of %s actions.", cat)) // NOT CAPTURED
			} else {
				m.Reply(ctx, fmt.Sprintf("Disabled logging of %s actions.", cat)) // NOT CAPTURED
			}
		})
	}
	b.OnCommand("log", toggle(true))
	b.OnCommand("nolog", toggle(false))

	b.OnCommand("checkchat", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		if s.LogChannel == 0 {
			m.Reply(ctx, "No log channel has been set for this chat!") // NOT CAPTURED
			return
		}
		if _, err := b.SendMessage(ctx, s.LogChannel, "Log channel check for "+chatTitle(ctx, b, m.ChatID)); err != nil {
			m.Reply(ctx, "I can't send messages to the log channel. Make sure I'm an admin there.") // NOT CAPTURED
			return
		}
		m.Reply(ctx, "The log channel works.") // NOT CAPTURED
	}))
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
