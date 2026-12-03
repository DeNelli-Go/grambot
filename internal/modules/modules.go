// Package modules holds the bot's feature modules, registered at startup.
package modules

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// Register wires every module's commands onto the bot.
func Register(b *core.Bot) {
	registerMisc(b)
	registerBans(b)
	registerMutes(b)
	registerWarns(b)
	registerNotes(b)
	registerWelcome(b)
	registerFilters(b)
	registerAdmin(b)
	registerPurge(b)
	registerAFK(b)
	registerUserInfo(b)
	registerReports(b)
	registerTimed(b)
	registerAntiflood(b)
	registerBlacklist(b)
	registerGBan(b)
	registerLocks(b)
	registerLogChannel(b)
	registerDisable(b)
	registerRSS(b)
	registerTranslations(b)
	registerUsers(b)
	registerExtras(b)
}

func registerMisc(b *core.Bot) {
	b.OnCommand("start", func(ctx context.Context, m *gogram.Message, _ string) {
		log.Printf("/start from %d in chat %d", m.FromID, m.ChatID)
		m.Reply(ctx, fmt.Sprintf("Hi! I am @%s, a group manager running on go-gram. /help lists what I can do.", b.Me().Username))
	})
	b.OnCommand("help", func(ctx context.Context, m *gogram.Message, _ string) {
		m.Reply(ctx, "Commands:\n"+
			"/id /info - user info\n"+
			"/ban /unban /kick /tban - ban tools (admins)\n"+
			"/mute /unmute /tmute - silence tools (admins)\n"+
			"/warn /warns /resetwarns - warnings, ban at 3 (admins)\n"+
			"/promote /demote /adminlist - admin tools\n"+
			"/purge /del - message cleanup (admins)\n"+
			"/save /get #tag /clear /notes - notes\n"+
			"/filter /stop /filters - auto replies\n"+
			"/afk [reason] - away status\n"+
			"/report [reason] - alert the admins\n"+
			"/welcome on|off [text] - greet new members\n"+
			"/setrules /rules - group rules")
	})
	b.OnCommand("id", func(ctx context.Context, m *gogram.Message, _ string) {
		m.Reply(ctx, fmt.Sprintf("Your id: %d\nThis chat: %d", m.FromID, m.ChatID))
	})
}

// needAdmin runs h only when the sender is a chat admin or bot owner.
func needAdmin(b *core.Bot, h func(ctx context.Context, m *gogram.Message, args string)) func(context.Context, *gogram.Message, string) {
	return func(ctx context.Context, m *gogram.Message, args string) {
		if m.ChatID > 0 {
			m.Reply(ctx, "This command works in groups.")
			return
		}
		if !b.IsAdmin(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "You need to be an admin to do that.")
			return
		}
		h(ctx, m, args)
	}
}

func registerBans(b *core.Bot) {
	b.OnCommand("ban", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if b.IsAdmin(ctx, m.ChatID, id) {
			m.Reply(ctx, "I cannot ban an admin.")
			return
		}
		if err := b.Ban(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Ban failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Banned %d.", id))
	}))
	b.OnCommand("unban", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Unban(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Unban failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Unbanned %d.", id))
	}))
	b.OnCommand("kick", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Kick(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Kick failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Kicked %d.", id))
	}))
}

func registerMutes(b *core.Bot) {
	b.OnCommand("mute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Mute(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Mute failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Muted %d.", id))
	}))
	b.OnCommand("unmute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Unmute(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Unmute failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Unmuted %d.", id))
	}))
}

func registerWarns(b *core.Bot) {
	const limit = 3
	b.OnCommand("warn", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		n, err := b.Store.AddWarn(m.ChatID, id)
		if err != nil {
			m.Reply(ctx, "Could not save the warn: "+err.Error())
			return
		}
		if n >= limit {
			if err := b.Ban(ctx, m.ChatID, id); err != nil {
				m.Reply(ctx, fmt.Sprintf("%d hit %d warns but the ban failed: %s", id, n, err))
				return
			}
			b.Store.ResetWarns(m.ChatID, id)
			m.Reply(ctx, fmt.Sprintf("%d reached %d warns and is banned.", id, limit))
			return
		}
		m.Reply(ctx, fmt.Sprintf("Warned %d (%d/%d).", id, n, limit))
	}))
	b.OnCommand("warns", func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			id = m.FromID
		}
		m.Reply(ctx, fmt.Sprintf("%d has %d/%d warns.", id, b.Store.Warns(m.ChatID, id), limit))
	})
	b.OnCommand("resetwarns", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.Store.ResetWarns(m.ChatID, id); err != nil {
			m.Reply(ctx, "Could not reset: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Cleared warns for %d.", id))
	}))
}

func registerNotes(b *core.Bot) {
	b.OnCommand("save", func(ctx context.Context, m *gogram.Message, args string) {
		name, text, _ := strings.Cut(strings.TrimSpace(args), " ")
		if name == "" || strings.TrimSpace(text) == "" {
			m.Reply(ctx, "Usage: /save <name> <text>")
			return
		}
		if err := b.Store.SetNote(m.ChatID, name, text); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Saved #%s.", name))
	})
	b.OnCommand("get", func(ctx context.Context, m *gogram.Message, args string) {
		name := strings.TrimSpace(args)
		n, ok := b.Store.Note(m.ChatID, name)
		if !ok {
			m.Reply(ctx, "No note with that name.")
			return
		}
		m.Reply(ctx, n.Text)
	})
	b.OnCommand("clear", func(ctx context.Context, m *gogram.Message, args string) {
		ok, err := b.Store.DeleteNote(m.ChatID, strings.TrimSpace(args))
		if err != nil {
			m.Reply(ctx, "Could not clear: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, "No note with that name.")
			return
		}
		m.Reply(ctx, "Note cleared.")
	})
	b.OnCommand("notes", func(ctx context.Context, m *gogram.Message, _ string) {
		names := b.Store.NoteNames(m.ChatID)
		if len(names) == 0 {
			m.Reply(ctx, "No notes saved here.")
			return
		}
		sort.Strings(names)
		m.Reply(ctx, "Notes in this chat:\n#"+strings.Join(names, "\n#"))
	})
	// "#name" recalls a note.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || !strings.HasPrefix(m.Text, "#") || strings.ContainsAny(m.Text, " \n") {
			return
		}
		if n, ok := b.Store.Note(m.ChatID, m.Text[1:]); ok {
			m.Reply(ctx, n.Text)
		}
	})
}

func registerWelcome(b *core.Bot) {
	b.OnCommand("welcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		f := strings.Fields(args)
		if len(f) == 0 {
			s := b.Store.Settings(m.ChatID)
			state := "off"
			if s.Welcome {
				state = "on"
			}
			m.Reply(ctx, "Welcome messages are "+state+".")
			return
		}
		s := b.Store.Settings(m.ChatID)
		switch f[0] {
		case "on":
			s.Welcome = true
			if len(f) > 1 {
				s.WelcomeText = strings.TrimSpace(strings.TrimPrefix(args, "on "))
			}
		case "off":
			s.Welcome = false
		default:
			m.Reply(ctx, "Usage: /welcome on|off [text]")
			return
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if s.Welcome {
			m.Reply(ctx, "Welcome messages on.")
		} else {
			m.Reply(ctx, "Welcome messages off.")
		}
	}))
	b.OnCommand("setrules", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "Usage: /setrules <text>")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.Rules = args
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Rules set.")
	}))
	b.OnCommand("rules", func(ctx context.Context, m *gogram.Message, _ string) {
		r := b.Store.Settings(m.ChatID).Rules
		if r == "" {
			m.Reply(ctx, "No rules set here.")
			return
		}
		m.Reply(ctx, r)
	})
	// Greet new members: joins arrive as service messages.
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
		if !s.Welcome {
			return
		}
		text := s.WelcomeText
		if text == "" {
			text = "Welcome!"
		}
		for range joined {
			b.SendMessage(ctx, m.ChatID, text)
		}
	})
}
