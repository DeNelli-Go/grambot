package modules

// Stage 2 modules: custom filters, admin promotion, purge, AFK, user info
// and report-to-admins.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

func registerFilters(b *core.Bot) {
	b.OnCommand("filter", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		name, text, _ := strings.Cut(strings.TrimSpace(args), " ")
		if name == "" || strings.TrimSpace(text) == "" {
			m.Reply(ctx, "Usage: /filter <word> <reply>")
			return
		}
		if err := b.Store.SetFilter(m.ChatID, strings.ToLower(name), text); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Filter %q saved.", name))
	}))
	b.OnCommand("stop", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		name := strings.ToLower(strings.TrimSpace(args))
		ok, err := b.Store.DeleteFilter(m.ChatID, name)
		if err != nil {
			m.Reply(ctx, "Could not remove: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, "No filter with that word.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Filter %q removed.", name))
	}))
	b.OnCommand("filters", func(ctx context.Context, m *gogram.Message, _ string) {
		names := b.Store.FilterNames(m.ChatID)
		if len(names) == 0 {
			m.Reply(ctx, "No filters set here.")
			return
		}
		sort.Strings(names)
		m.Reply(ctx, "Filters in this chat:\n- "+strings.Join(names, "\n- "))
	})
	// Answer messages that contain a filter word.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || strings.HasPrefix(m.Text, "/") {
			return
		}
		words := strings.Fields(strings.ToLower(m.Text))
		for _, w := range words {
			if r, ok := b.Store.Filter(m.ChatID, w); ok {
				m.Reply(ctx, r)
				return
			}
		}
	})
}

func registerAdmin(b *core.Bot) {
	b.OnCommand("promote", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Promote(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Promote failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Promoted %d.", id))
	}))
	b.OnCommand("demote", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Demote(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Demote failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Demoted %d.", id))
	}))
	b.OnCommand("adminlist", func(ctx context.Context, m *gogram.Message, _ string) {
		names, err := b.AdminList(ctx, m.ChatID)
		if err != nil {
			m.Reply(ctx, "Could not list admins: "+err.Error())
			return
		}
		m.Reply(ctx, "Admins here:\n- "+strings.Join(names, "\n- "))
	})
}

func registerPurge(b *core.Bot) {
	b.OnCommand("purge", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ReplyToMessageID == 0 {
			m.Reply(ctx, "Reply to the first message to purge from.")
			return
		}
		ids := make([]int, 0, m.ID-m.ReplyToMessageID+1)
		for i := m.ReplyToMessageID; i <= m.ID; i++ {
			ids = append(ids, i)
		}
		if _, err := b.DeleteMessages(ctx, m.ChatID, ids...); err != nil {
			m.Reply(ctx, "Purge failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Purged %d messages.", len(ids)), gogram.Silent())
	}))
	b.OnCommand("del", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ReplyToMessageID == 0 {
			m.Reply(ctx, "Reply to the message to delete.")
			return
		}
		if _, err := b.DeleteMessages(ctx, m.ChatID, m.ReplyToMessageID, m.ID); err != nil {
			m.Reply(ctx, "Delete failed: "+err.Error())
		}
	}))
}

func registerAFK(b *core.Bot) {
	b.OnCommand("afk", func(ctx context.Context, m *gogram.Message, args string) {
		reason := strings.TrimSpace(args)
		if err := b.Store.SetAFK(m.ChatID, m.FromID, reason, time.Now().Unix()); err != nil {
			m.Reply(ctx, "Could not set AFK: "+err.Error())
			return
		}
		if reason == "" {
			m.Reply(ctx, "You are now AFK.")
		} else {
			m.Reply(ctx, "You are now AFK: "+reason)
		}
	})
	// Clear AFK when a marked user speaks; answer mentions of AFK users.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service {
			return
		}
		if a, ok := b.Store.AFK(m.ChatID, m.FromID); ok {
			b.Store.ClearAFK(m.ChatID, m.FromID)
			m.Reply(ctx, fmt.Sprintf("Welcome back! You were away for %s.", since(a.Since)), gogram.Silent())
			return
		}
		for _, e := range m.Entities {
			if e.Type != "mention" {
				continue
			}
			un := mentionText(m, e)
			if id, err := b.ResolveUser(ctx, m, "@"+un); err == nil {
				if a, ok := b.Store.AFK(m.ChatID, id); ok {
					msg := fmt.Sprintf("%s is AFK (%s)", un, since(a.Since))
					if a.Reason != "" {
						msg += ": " + a.Reason
					}
					m.Reply(ctx, msg, gogram.Silent())
				}
			}
		}
	})
}

func mentionText(m *gogram.Message, e gogram.MessageEntity) string {
	r := []rune(m.Text)
	if e.Offset+e.Length > len(r) {
		return ""
	}
	return strings.TrimPrefix(string(r[e.Offset:e.Offset+e.Length]), "@")
}

func since(ts int64) string {
	d := time.Since(time.Unix(ts, 0)).Round(time.Minute)
	if d < time.Hour {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	}
	return fmt.Sprintf("%d hours", int(d.Hours()))
}

func registerUserInfo(b *core.Bot) {
	b.OnCommand("info", func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			id = m.FromID
		}
		u, err := b.GetUser(ctx, id)
		if err != nil {
			m.Reply(ctx, "Could not fetch that user.")
			return
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "ID: %d\nName: %s", u.ID, u.Name())
		if u.Username != "" {
			fmt.Fprintf(&sb, "\nUsername: @%s", u.Username)
		}
		if u.Bot {
			sb.WriteString("\nBot: yes")
		}
		m.Reply(ctx, sb.String())
	})
	b.OnCommand("id", func(ctx context.Context, m *gogram.Message, args string) {
		if id, err := b.ResolveUser(ctx, m, args); err == nil && id != m.FromID {
			m.Reply(ctx, fmt.Sprintf("That user: %d\nThis chat: %d", id, m.ChatID))
			return
		}
		m.Reply(ctx, fmt.Sprintf("Your id: %d\nThis chat: %d", m.FromID, m.ChatID))
	})
}

func registerReports(b *core.Bot) {
	b.OnCommand("report", func(ctx context.Context, m *gogram.Message, args string) {
		if m.ChatID > 0 {
			return
		}
		reason := strings.TrimSpace(args)
		admins, err := b.AdminList(ctx, m.ChatID)
		if err != nil || len(admins) == 0 {
			m.Reply(ctx, "Could not reach the admins.")
			return
		}
		text := fmt.Sprintf("Report from %d", m.FromID)
		if reason != "" {
			text += ": " + reason
		}
		m.Reply(ctx, "Reported to admins: @"+strings.Join(admins, " @"), gogram.Silent())
		_ = text
	})
}

// parseDuration reads "30m", "2h", "7d" into seconds.
func parseDuration(s string) (int64, bool) {
	if len(s) < 2 {
		return 0, false
	}
	var n int64
	for _, c := range s[:len(s)-1] {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	var mult int64
	switch s[len(s)-1] {
	case 'm':
		mult = 60
	case 'h':
		mult = 3600
	case 'd':
		mult = 86400
	default:
		return 0, false
	}
	return n * mult, true
}

func registerTimed(b *core.Bot) {
	b.OnCommand("tban", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		dur, id, err := timedArgs(b, ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.BanFor(ctx, m.ChatID, id, time.Now().Unix()+dur); err != nil {
			m.Reply(ctx, "Temp ban failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Banned %d for %s.", id, args))
	}))
	b.OnCommand("tmute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		dur, id, err := timedArgs(b, ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.MuteFor(ctx, m.ChatID, id, time.Now().Unix()+dur); err != nil {
			m.Reply(ctx, "Temp mute failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Muted %d for %s.", id, args))
	}))
}

// timedArgs reads "<duration> [@user]" (or a reply plus "<duration>").
func timedArgs(b *core.Bot, ctx context.Context, m *gogram.Message, args string) (int64, int64, error) {
	f := strings.Fields(args)
	if len(f) == 0 {
		return 0, 0, fmt.Errorf("usage: /tban 1h (reply) or /tban 1h @user")
	}
	dur, ok := parseDuration(f[0])
	if !ok {
		return 0, 0, fmt.Errorf("bad duration %q, try 30m, 2h or 7d", f[0])
	}
	rest := ""
	if len(f) > 1 {
		rest = f[1]
	}
	id, err := b.ResolveUser(ctx, m, rest)
	if err != nil {
		return 0, 0, err
	}
	return dur, id, nil
}
