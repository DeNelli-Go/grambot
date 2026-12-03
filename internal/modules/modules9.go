package modules

// Owner activity log: every user who interacts with the bot, and every chat
// the bot is added to, is recorded as one entry in a private channel only the
// bot owner controls. Only an owner can point the log at a channel, and only
// from a private chat, because channel posts carry no authenticated sender.

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// ownerLogEntry formats one log entry. Message text is never included.
func ownerLogEntry(event string, u *gogram.User, userID, chatID int64, chatTitle string) string {
	name, uname := "unknown", "none"
	if u != nil {
		name = strings.TrimSpace(u.FirstName + " " + u.LastName)
		if name == "" {
			name = "unknown"
		}
		if u.Username != "" {
			uname = "@" + u.Username
		}
	}
	var sb strings.Builder
	sb.WriteString(event + "\n")
	fmt.Fprintf(&sb, "User ID: %d\nName: %s\nUsername: %s\nChat ID: %d", userID, name, uname, chatID)
	if chatTitle != "" {
		fmt.Fprintf(&sb, "\nChat: %s", chatTitle)
	}
	return sb.String()
}

// parseOwnerLogTarget reads the channel id given to /setownerlog.
func parseOwnerLogTarget(args string) (int64, bool) {
	f := strings.Fields(args)
	if len(f) != 1 {
		return 0, false
	}
	id, err := strconv.ParseInt(f[0], 10, 64)
	if err != nil || id >= 0 {
		return 0, false
	}
	return id, true
}

func registerOwnerLog(b *core.Bot) {
	post := func(ctx context.Context, event string, userID, chatID int64) {
		ch := b.Store.OwnerLog()
		if ch == 0 {
			return
		}
		u, _ := b.GetUser(ctx, userID)
		b.SendMessage(ctx, ch, ownerLogEntry(event, u, userID, chatID, chatTitle(ctx, b, chatID)), gogram.Silent())
	}

	ownerOnly := func(h func(ctx context.Context, m *gogram.Message, args string)) func(ctx context.Context, m *gogram.Message, args string) {
		return func(ctx context.Context, m *gogram.Message, args string) {
			// Silent for everyone else, and only in private chat.
			if m.ChatID <= 0 || m.FromID == 0 || !b.IsOwner(m.FromID) || m.ChatID != m.FromID {
				return
			}
			h(ctx, m, args)
		}
	}

	b.OnCommand("setownerlog", ownerOnly(func(ctx context.Context, m *gogram.Message, args string) {
		ch, ok := parseOwnerLogTarget(args)
		if !ok {
			m.Reply(ctx, "Usage: /setownerlog <channel id>. The id looks like -100123456789; add me to the channel as an admin with permission to post first.")
			return
		}
		if _, err := b.SendMessage(ctx, ch, "This channel is now the owner activity log. New users and chats will be logged here.", gogram.Silent()); err != nil {
			m.Reply(ctx, "I couldn't post in that channel. Make sure I'm an admin there with permission to post messages.")
			return
		}
		if err := b.Store.SetOwnerLog(ch); err != nil {
			m.Reply(ctx, "Couldn't save that: "+err.Error())
			return
		}
		m.Reply(ctx, "Done. The owner activity log is now "+strconv.FormatInt(ch, 10)+".")
	}))
	b.OnCommand("unsetownerlog", ownerOnly(func(ctx context.Context, m *gogram.Message, _ string) {
		_ = b.Store.SetOwnerLog(0)
		m.Reply(ctx, "Owner activity log unset.")
	}))
	b.OnCommand("ownerlog", ownerOnly(func(ctx context.Context, m *gogram.Message, _ string) {
		if ch := b.Store.OwnerLog(); ch != 0 {
			m.Reply(ctx, "The owner activity log is "+strconv.FormatInt(ch, 10)+".")
			return
		}
		m.Reply(ctx, "No owner activity log is set.")
	}))

	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Post || m.FromID == 0 || b.Store.OwnerLog() == 0 {
			return
		}
		me := strconv.FormatInt(b.Me().ID, 10)
		if m.Service {
			for _, id := range m.ActionUsers {
				if fmt.Sprint(id) == me {
					post(ctx, "Bot added to a chat", m.FromID, m.ChatID)
					b.Store.FirstSeen(m.FromID, m.ChatID)
					return
				}
			}
			return
		}
		if m.FromID == b.Me().ID || b.IsOwner(m.FromID) {
			return
		}
		if b.Store.FirstSeen(m.FromID, m.ChatID) {
			event := "New user in a group"
			if m.ChatID > 0 {
				event = "New user in private chat"
			}
			post(ctx, event, m.FromID, m.ChatID)
		}
	})
}
