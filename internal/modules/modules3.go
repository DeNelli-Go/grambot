package modules

// Stage 3 modules: antiflood, blacklist, global bans, locks, log channel.

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

func registerAntiflood(b *core.Bot) {
	var mu sync.Mutex
	last := map[int64]map[int64][]int64{} // chat -> user -> message times
	limit := func(chat int64) int {
		if n := b.Store.Settings(chat).FloodLimit; n > 0 {
			return n
		}
		return 5
	}
	b.OnCommand("setflood", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		n, err := strconv.Atoi(strings.TrimSpace(args))
		if err != nil || n < 0 {
			m.Reply(ctx, "Usage: /setflood <number> (0 disables)")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.FloodLimit = n
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Antiflood settings for %s have been updated to %d", chatTitle(ctx, b, m.ChatID), n))
	}))
	b.OnCommand("antiflood", func(ctx context.Context, m *gogram.Message, _ string) {
		n := b.Store.Settings(m.ChatID).FloodLimit
		if n <= 0 {
			m.Reply(ctx, "This chat is not currently enforcing flood control.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("This chat is currently enforcing flood control after %d messages.", n))
	})
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.ChatID >= 0 || limit(m.ChatID) == 0 {
			return
		}
		if b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		now := time.Now().Unix()
		mu.Lock()
		times := last[m.ChatID][m.FromID]
		cut := now - 5
		keep := times[:0]
		for _, t := range times {
			if t >= cut {
				keep = append(keep, t)
			}
		}
		keep = append(keep, now)
		if last[m.ChatID] == nil {
			last[m.ChatID] = map[int64][]int64{}
		}
		last[m.ChatID][m.FromID] = keep
		flooding := len(keep) > limit(m.ChatID)
		if flooding {
			last[m.ChatID][m.FromID] = nil
		}
		mu.Unlock()
		if flooding {
			if err := b.Mute(ctx, m.ChatID, m.FromID); err == nil {
				m.Reply(ctx, fmt.Sprintf("Muted %d for flooding.", m.FromID), gogram.Silent())
			}
		}
	})
}

func registerBlacklist(b *core.Bot) {
	b.OnCommand("addblacklist", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		word := strings.ToLower(strings.TrimSpace(args))
		if word == "" {
			m.Reply(ctx, "Usage: /addblacklist <word>")
			return
		}
		if err := b.Store.AddBlacklist(m.ChatID, word); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Blacklisted %q.", word))
	}))
	b.OnCommand("unblacklist", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		word := strings.ToLower(strings.TrimSpace(args))
		ok, err := b.Store.DeleteBlacklist(m.ChatID, word)
		if err != nil {
			m.Reply(ctx, "Could not remove: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, "Not blacklisted.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Removed %q from the blacklist.", word))
	}))
	b.OnCommand("blacklist", func(ctx context.Context, m *gogram.Message, _ string) {
		words := b.Store.Blacklist(m.ChatID)
		if len(words) == 0 {
			m.Reply(ctx, "No blacklisted words here.")
			return
		}
		m.Reply(ctx, "Blacklisted words:\n- "+strings.Join(words, "\n- "))
	})
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.Text == "" || m.ChatID >= 0 {
			return
		}
		if b.Store.IsApproved(m.ChatID, m.FromID) || b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		text := strings.ToLower(m.Text)
		for _, w := range b.Store.Blacklist(m.ChatID) {
			if strings.Contains(text, w) {
				b.DeleteMessages(ctx, m.ChatID, m.ID)
				return
			}
		}
	})
}

func registerGBan(b *core.Bot) {
	owner := func(h func(context.Context, *gogram.Message, string)) func(context.Context, *gogram.Message, string) {
		return func(ctx context.Context, m *gogram.Message, args string) {
			if !b.IsOwner(m.FromID) {
				m.Reply(ctx, "Only my owner can do that.")
				return
			}
			h(ctx, m, args)
		}
	}
	b.OnCommand("gban", owner(func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Store.AddGBan(id); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		b.Ban(ctx, m.ChatID, id)
		m.Reply(ctx, fmt.Sprintf("Globally banned %d.", id))
	}))
	b.OnCommand("ungban", owner(func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		b.Store.DeleteGBan(id)
		m.Reply(ctx, fmt.Sprintf("Global ban lifted for %d.", id))
	}))
	b.OnCommand("gbanlist", owner(func(ctx context.Context, m *gogram.Message, _ string) {
		ids := b.Store.GBanList()
		if len(ids) == 0 {
			m.Reply(ctx, "No global bans.")
			return
		}
		var out []string
		for _, id := range ids {
			out = append(out, fmt.Sprintf("%d", id))
		}
		m.Reply(ctx, "Globally banned:\n- "+strings.Join(out, "\n- "))
	}))
	// Enforce on every message and on joins.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Service {
			for _, u := range m.ActionUsers {
				if id, ok := u.(int64); ok && b.Store.GBanned(id) && m.ChatID < 0 {
					b.Ban(ctx, m.ChatID, id)
				}
			}
			return
		}
		if !m.Out && m.ChatID < 0 && b.Store.GBanned(m.FromID) {
			b.Ban(ctx, m.ChatID, m.FromID)
		}
	})
}

func registerLocks(b *core.Bot) {
	b.OnCommand("lock", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		what := strings.ToLower(strings.TrimSpace(args))
		if what == "" {
			m.Reply(ctx, "Failed to check for custom lock action: empty lock action input")
			return
		}
		if !validLock(what) {
			m.Reply(ctx, "Unknown lock types:\n- "+what+"\nCheck /locktypes!")
			return
		}
		s := b.Store.Settings(m.ChatID)
		if s.Locks == nil {
			s.Locks = map[string]bool{}
		}
		s.Locks[what] = true
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Locked "+what+".")
	}))
	b.OnCommand("unlock", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		what := strings.ToLower(strings.TrimSpace(args))
		if what == "" {
			m.Reply(ctx, "You haven't specified a type to unlock.")
			return
		}
		if !validLock(what) {
			m.Reply(ctx, "Unknown lock types:\n- "+what+"\nCheck /locktypes!")
			return
		}
		s := b.Store.Settings(m.ChatID)
		delete(s.Locks, what)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Unlocked "+what+".")
	}))
	b.OnCommand("locks", func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		var out []string
		for k, v := range s.Locks {
			if v {
				out = append(out, k)
			}
		}
		if len(out) == 0 {
			m.Reply(ctx, fmt.Sprintf("There are no locks active in %s.", chatTitle(ctx, b, m.ChatID)))
			return
		}
		sort.Strings(out)
		m.Reply(ctx, "These are the currently locked values:\n- "+strings.Join(out, "\n- ")+"\nTo see which other locks are available, check /locktypes.")
	})
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.ChatID >= 0 {
			return
		}
		if b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		s := b.Store.Settings(m.ChatID)
		kind := m.MediaType
		if kind == "" && strings.Contains(m.Text, "://") {
			kind = "url"
		}
		if s.Locks[kind] && !b.Store.IsApproved(m.ChatID, m.FromID) {
			b.DeleteMessages(ctx, m.ChatID, m.ID)
			if s.LockWarns {
				if u, err := b.GetUser(ctx, m.FromID); err == nil && u != nil {
					warnUser(ctx, b, m, m.ChatID, u, "Sent a locked message type: "+kind, false)
				}
			}
		}
	})
}

func lockTypes() []string {
	return []string{"photo", "video", "audio", "voice", "document", "sticker", "url"}
}

func validLock(s string) bool {
	for _, t := range lockTypes() {
		if t == s {
			return true
		}
	}
	return false
}

func registerLogChannel(b *core.Bot) {
	log := func(ctx context.Context, chatID int64, text string) {
		ch := b.Store.Settings(chatID).LogChannel
		if ch == 0 {
			return
		}
		b.SendMessage(ctx, ch, text, gogram.Silent())
	}
	b.Store.SetLogger(log)
	b.OnCommand("setlog", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		s.LogChannel = m.ChatID
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "This chat is now the log channel. Use /unsetlog to stop.")
	}))
	b.OnCommand("unsetlog", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		s.LogChannel = 0
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Logging off.")
	}))
}
