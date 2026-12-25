package modules

// Stage 3 modules: antiflood, blacklist, global bans, locks, log channel.

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
)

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
	lockArgs := func(args string) (valid, bad []string) {
		for _, w := range strings.Fields(strings.ToLower(args)) {
			if validLock(w) {
				valid = append(valid, w)
			} else {
				bad = append(bad, w)
			}
		}
		return
	}
	b.OnCommand("lock", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "Failed to check for custom lock action: empty lock action input")
			return
		}
		valid, bad := lockArgs(args)
		if len(bad) > 0 {
			m.Reply(ctx, "Unknown lock types:\n- "+strings.Join(bad, "\n- ")+"\nCheck /locktypes!")
			return
		}
		s := b.Store.Settings(m.ChatID)
		if s.Locks == nil {
			s.Locks = map[string]bool{}
		}
		for _, w := range valid {
			s.Locks[w] = true
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Locked "+strings.Join(valid, ", ")+".")
	}))
	b.OnCommand("unlock", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You haven't specified a type to unlock.")
			return
		}
		valid, bad := lockArgs(args)
		if len(bad) > 0 {
			m.Reply(ctx, "Unknown lock types:\n- "+strings.Join(bad, "\n- ")+"\nCheck /locktypes!")
			return
		}
		s := b.Store.Settings(m.ChatID)
		for _, w := range valid {
			delete(s.Locks, w)
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Unlocked "+strings.Join(valid, ", ")+".")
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
		s := b.Store.Settings(m.ChatID)
		if len(s.Locks) == 0 || lockProtectedSender(ctx, m, b.GetChat) || b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		kinds := lockKinds(m.Text, m.Entities, m.MediaType, m.Raw, m.ViaBotID)
		kind := ""
		for _, name := range lockTypeList {
			if s.Locks[name] && kinds[name] {
				kind = name
				break
			}
		}
		if kind != "" && !b.Store.IsApproved(m.ChatID, m.FromID) {
			b.DeleteMessages(ctx, m.ChatID, m.ID)
			if s.LockWarns {
				if u, err := b.GetUser(ctx, m.FromID); err == nil && u != nil {
					warnUser(ctx, b, m, m.ChatID, u, "Sent a locked message type: "+kind, false)
				}
			}
		}
	})
}

// lockTypeList is the full list shown in /locktypes.
var lockTypeList = []string{"all", "album", "anonchannel", "audio", "bot", "botlink", "button", "cashtag", "checklist", "cjk", "collage", "command", "comment", "contact", "cyrillic", "document", "email", "emoji", "emojicustom", "emojigame", "emojionly", "externalreply", "forward", "forwardbot", "forwardchannel", "forwardstory", "forwarduser", "game", "gif", "guestbot", "inline", "invitelink", "location", "outsidereaction", "phone", "photo", "poll", "reaction", "richmessage", "rtl", "slideshow", "spoiler", "sticker", "stickeranimated", "stickerpremium", "text", "url", "video", "videonote", "voice", "widget", "zalgo"}

func registerLockTypes(b *core.Bot) {
	b.OnCommand("locktypes", func(ctx context.Context, m *gogram.Message, _ string) {
		kb := gogram.NewInlineKeyboard()
		for i := 0; i < len(lockTypeList); i += 3 {
			end := i + 3
			if end > len(lockTypeList) {
				end = len(lockTypeList)
			}
			var row []*gogram.Object
			for _, t := range lockTypeList[i:end] {
				row = append(row, gogram.CallbackButton(t, "locktype:"+t))
			}
			kb.Row(row...)
		}
		htmlReply(ctx, m, "The available locktypes are:", kb)
	})
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		q.Answer(ctx, "", false)
	}, "locktype:")
}

func lockTypes() []string {
	return []string{"photo", "video", "audio", "voice", "document", "sticker", "url"}
}

func validLock(s string) bool {
	for _, t := range lockTypeList {
		if t == s {
			return true
		}
	}
	return false
}
