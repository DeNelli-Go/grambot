// Package modules holds the bot's feature modules, registered at startup.
package modules

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// startText is the PM /start greeting (Rose's wording, bot name swapped).
const startText = "Hey there! My name is Clara - I'm here to help you manage your groups! Use /help to find out how to use me to my full potential.\n\nJoin my <a href=\"https://t.me/ClaraSupportChannel\">news channel</a> to get information on all the latest updates.\n\nCheck /privacy to view the privacy policy, and interact with your data."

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
	registerAntiraid(b)
	registerCaptcha(b)
	registerHelp(b)
	registerConnections(b)
	registerCleaning(b)
	registerExport(b)
	registerOwnerLog(b)
	registerPrivacy(b)
}

func registerMisc(b *core.Bot) {
	b.OnCommand("start", func(ctx context.Context, m *gogram.Message, args string) {
		log.Printf("/start from %d in chat %d", m.FromID, m.ChatID)
		if m.ChatID < 0 {
			m.Reply(ctx, "Heya :) PM me if you have any questions on how to use me!")
			return
		}
		if strings.TrimSpace(args) == "help" {
			htmlReplyNoPreview(ctx, m, helpMenuText, helpMenuKeyboard())
			return
		}
		if rest, ok := strings.CutPrefix(strings.TrimSpace(args), "note_"); ok {
			// "[button](buttonurl://#note)" opens the note in PM.
			if cs, name, ok := strings.Cut(rest, "_"); ok {
				if cid, err := strconv.ParseInt(cs, 10, 64); err == nil {
					if n, found := b.Store.Note(cid, name); found {
						replyRose(ctx, b, m, n.Text, nil, cid)
					} else {
						m.Reply(ctx, "This note does not exist!")
					}
					return
				}
			}
		}
		if cid, ok := parseConnPayload(args); ok {
			handleConnDeepLink(ctx, b, m, cid)
			return
		}
		if chatID, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64); err == nil && chatID < 0 {
			// Deep link from a group's "Rules" button: DM that chat's rules.
			if rules := b.Store.Settings(chatID).Rules; rules != "" {
				m.Reply(ctx, rules)
			} else {
				m.Reply(ctx, "The group admins haven't set any rules for this chat yet. This probably doesn't mean it's lawless though...!")
			}
			return
		}
		kb := gogram.NewInlineKeyboard().Row(
			gogram.URLButton("Add me to your chat!", fmt.Sprintf("https://t.me/%s?startgroup=true", b.Me().Username)),
			gogram.URLButton("⭐ Get your own Clara", "https://github.com/shamilhabeebnelli"))
		if _, err := m.Reply(ctx, startText, gogram.Parse("html"), gogram.DisablePreview(), gogram.Markup(kb.Object())); err != nil {
			log.Printf("/start reply to %d failed: %v", m.ChatID, err)
		}
	})
	b.OnCommand("help", func(ctx context.Context, m *gogram.Message, args string) {
		if m.ChatID < 0 {
			helpURL := fmt.Sprintf("https://t.me/%s?start=help", b.Me().Username)
			topic := strings.TrimSpace(args)
			if topic == "" {
				kb := gogram.NewInlineKeyboard().Row(
					gogram.URLButton("Click me for help!", helpURL),
					gogram.URLButton("Website", "https://t.me/"+b.Me().Username))
				htmlReply(ctx, m, "Contact me in PM for help!", kb)
				return
			}
			if topic == "warns" {
				topic = "/warns"
			}
			kb := gogram.NewInlineKeyboard().Row(gogram.URLButton("Click me for help!", helpURL))
			htmlReply(ctx, m, fmt.Sprintf("Contact me in PM for help on %s!", topic), kb)
			return
		}
		htmlReplyNoPreview(ctx, m, helpMenuText, helpMenuKeyboard())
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
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if u.ID == b.Me().ID {
			m.Reply(ctx, "I'm not gonna BAN myself, are you crazy?")
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "I really wish I could ban admins...")
			return
		}
		if err := b.Ban(ctx, m.ChatID, u.ID); err != nil {
			m.Reply(ctx, "Well damn, I can't ban that user.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Another one bites the dust...!\nBanned %s.", firstOf(u)))
	}))
	b.OnCommand("unban", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if u.ID == b.Me().ID {
			m.Reply(ctx, "How would I unban myself if I wasn't here...?")
			return
		}
		if err := b.Unban(ctx, m.ChatID, u.ID); err != nil {
			m.Reply(ctx, "Well damn, I can't unban that user.")
			return
		}
		m.Reply(ctx, "Fine, they can join again.")
	}))
	b.OnCommand("kick", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if u.ID == b.Me().ID {
			m.Reply(ctx, "Yeahhh I'm not gonna do that")
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "I really wish I could kick admins...")
			return
		}
		if err := b.Kick(ctx, m.ChatID, u.ID); err != nil {
			m.Reply(ctx, "Well damn, I can't kick that user.")
			return
		}
		m.Reply(ctx, "Nice knowing you!")
		m.Reply(ctx, fmt.Sprintf("I've kicked %s.", firstOf(u)))
	}))
	b.OnCommand("kickme", func(ctx context.Context, m *gogram.Message, _ string) {
		if b.IsAdmin(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "I wish I could... but you're an admin.")
			return
		}
		if err := b.Kick(ctx, m.ChatID, m.FromID); err != nil {
			m.Reply(ctx, "Huh? I can't :/")
			return
		}
		m.Reply(ctx, "No problem.")
	})
}

func registerMutes(b *core.Bot) {
	b.OnCommand("mute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if u.ID == b.Me().ID {
			m.Reply(ctx, "I'm not muting myself!")
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "Afraid I can't stop an admin from talking!")
			return
		}
		if err := b.Mute(ctx, m.ChatID, u.ID); err != nil {
			m.Reply(ctx, "Well damn, I can't mute that user.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Shhh... quiet now.\nMuted %s.", firstOf(u)))
	}))
	b.OnCommand("unmute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "This is an admin, what do you expect me to do?")
			return
		}
		if err := b.Unmute(ctx, m.ChatID, u.ID); err != nil {
			m.Reply(ctx, "This user isn't even in the chat, unmuting them won't make them talk more than they already do!")
			return
		}
		name := firstOf(u)
		if name == "" {
			name = "this user"
		}
		m.Reply(ctx, fmt.Sprintf("Fine, %s can speak again.", name))
	}))
}

func registerWarns(b *core.Bot) {
	const limit = 3
	b.OnCommand("warn", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if b.IsAdmin(ctx, m.ChatID, u.ID) {
			m.Reply(ctx, "Damn admins, can't even be warned!")
			return
		}
		reason := strings.TrimSpace(args)
		n, err := b.Store.AddWarnReason(m.ChatID, u.ID, reason)
		if err != nil {
			m.Reply(ctx, "Could not save the warn: "+err.Error())
			return
		}
		if n >= limit {
			b.Store.ResetWarns(m.ChatID, u.ID)
			if err := b.Ban(ctx, m.ChatID, u.ID); err != nil {
				htmlReply(ctx, m, fmt.Sprintf("%d warnings, %s should have been banned, but I couldn't ban them!", limit, mentionUser(u)), nil)
				return
			}
			reply := fmt.Sprintf("%d warnings, %s has been banned!", limit, mentionUser(u))
			for _, r := range b.Store.Reasons(m.ChatID, u.ID) {
				reply += "\n - " + esc(r)
			}
			htmlReply(ctx, m, reply, nil)
			return
		}
		reply := fmt.Sprintf("User %s has %d/%d warnings; be careful!", esc(firstOf(u)), n, limit)
		if reason != "" {
			reply += "\nReason:\n" + esc(reason)
		}
		kb := gogram.NewInlineKeyboard().Row(gogram.CallbackButton("Remove warn (admin only)", fmt.Sprintf("rm_warn(%d)", u.ID)))
		htmlReply(ctx, m, reply, kb)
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
			b.EditMessage(ctx, q.ChatID, q.MessageID, "User has already has no warns.", gogram.Parse("html"))
			return
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, fmt.Sprintf("Warn removed by %s.", mention(q.FromID, name)), gogram.Parse("html"))
	}, "rm_warn(")
	b.OnCommand("warns", func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			u = &gogram.User{ID: m.FromID}
			if fu, ferr := b.GetUser(ctx, m.FromID); ferr == nil && fu != nil {
				u = fu
			}
		}
		n := b.Store.Warns(m.ChatID, u.ID)
		if n == 0 {
			name := u.FirstName
			if name == "" {
				name = "that user"
			}
			htmlReply(ctx, m, fmt.Sprintf("User %s has no warnings!", esc(name)), nil)
			return
		}
		reply := fmt.Sprintf("User %s has %d/%d warnings.", esc(firstOf(u)), n, limit)
		reasons := b.Store.Reasons(m.ChatID, u.ID)
		if len(reasons) > 0 {
			reply += " Reasons are:"
			for _, r := range reasons {
				reply += "\n - " + esc(r)
			}
		}
		htmlReply(ctx, m, reply, nil)
	})
	for _, name := range []string{"resetwarn", "resetwarns"} {
		b.OnCommand(name, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			u, err := targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			if b.Store.Warns(m.ChatID, u.ID) == 0 {
				htmlReply(ctx, m, fmt.Sprintf("User %s has no warnings to delete!", esc(firstOf(u))), nil)
				return
			}
			if err := b.Store.ResetWarns(m.ChatID, u.ID); err != nil {
				m.Reply(ctx, "Could not reset: "+err.Error())
				return
			}
			htmlReply(ctx, m, fmt.Sprintf("User %s has had all their previous warns removed.", esc(firstOf(u))), nil)
		}))
	}
}

func registerNotes(b *core.Bot) {
	b.OnCommand("save", needScopedAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		name, text, _ := strings.Cut(strings.TrimSpace(args), " ")
		if name == "" {
			m.Reply(ctx, "You need to give the note a name!")
			return
		}
		if strings.TrimSpace(text) == "" {
			m.Reply(ctx, "You need to give the note some content!")
			return
		}
		if err := b.Store.SetNote(scopedChat(b, m), name, text); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Saved note %s.", name))
	}))
	b.OnCommand("get", func(ctx context.Context, m *gogram.Message, args string) {
		name := strings.TrimSpace(args)
		if name == "" {
			m.Reply(ctx, "Not enough arguments!")
			return
		}
		n, ok := b.Store.Note(scopedChat(b, m), name)
		if !ok {
			m.Reply(ctx, "This note does not exist!")
			return
		}
		replyRose(ctx, b, m, n.Text, nil, scopedChat(b, m))
	})
	b.OnCommand("clear", needScopedAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		name := strings.TrimSpace(args)
		if name == "" {
			m.Reply(ctx, "Not enough arguments!")
			return
		}
		ok, err := b.Store.DeleteNote(scopedChat(b, m), name)
		if err != nil {
			m.Reply(ctx, "Could not clear: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, "You haven't saved any notes with this name yet!")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Note '%s' deleted!", name))
	}))
	b.OnCommand("notes", func(ctx context.Context, m *gogram.Message, _ string) {
		names := b.Store.NoteNames(scopedChat(b, m))
		if len(names) == 0 {
			m.Reply(ctx, fmt.Sprintf("No notes in %s!", chatTitle(ctx, b, scopedChat(b, m))))
			return
		}
		sort.Strings(names)
		m.Reply(ctx, fmt.Sprintf("List of notes in %s:\n - %s\nYou can retrieve these notes by using /get notename, or #notename", chatTitle(ctx, b, scopedChat(b, m)), strings.Join(names, "\n - ")))
	})
	// "#name" recalls a note.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || !strings.HasPrefix(m.Text, "#") || strings.ContainsAny(m.Text, " \n") {
			return
		}
		if n, ok := b.Store.Note(m.ChatID, m.Text[1:]); ok {
			replyRose(ctx, b, m, n.Text, nil, m.ChatID)
		}
	})
}

func registerWelcome(b *core.Bot) {
	b.OnCommand("welcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		f := strings.Fields(args)
		s := b.Store.Settings(m.ChatID)
		if len(f) == 0 {
			cap := "CAPTCHAs are disabled."
			if s.Captcha {
				cap = "CAPTCHAs are enabled."
			}
			m.Reply(ctx, fmt.Sprintf("I am currently welcoming users: %t\nI am currently deleting old welcomes: false\nI am currently deleting service messages: false\n%s\n\nMembers are currently welcomed with:", s.Welcome, cap))
			wt := s.WelcomeText
			if wt == "" {
				wt = "Welcome {first}!"
			}
			m.Reply(ctx, wt)
			return
		}
		switch strings.ToLower(f[0]) {
		case "on", "yes":
			s.Welcome = true
		case "off", "no":
			s.Welcome = false
		default:
			m.Reply(ctx, "I understand 'on/yes' or 'off/no' only!")
			return
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if s.Welcome {
			m.Reply(ctx, "I'll be welcoming all new members from now on!")
		} else {
			m.Reply(ctx, "I'll stay quiet when new members join.")
		}
	}))
	b.OnCommand("setwelcome", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You didn't specify what to reply with!")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.WelcomeText = args
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "The new welcome message has been saved!")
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
		m.Reply(ctx, fmt.Sprintf("New rules for %s set successfully!", chatTitle(ctx, b, m.ChatID)))
	}))
	b.OnCommand("clearrules", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		s.Rules = ""
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not clear: "+err.Error())
			return
		}
		m.Reply(ctx, "Successfully cleared rules!")
	}))
	b.OnCommand("rules", func(ctx context.Context, m *gogram.Message, _ string) {
		r := b.Store.Settings(m.ChatID).Rules
		if r == "" {
			m.Reply(ctx, "The group admins haven't set any rules for this chat yet. This probably doesn't mean it's lawless though...!")
			return
		}
		if m.ChatID > 0 {
			m.Reply(ctx, r)
			return
		}
		kb := gogram.NewInlineKeyboard().Row(gogram.URLButton("Rules", fmt.Sprintf("https://t.me/%s?start=%d", b.Me().Username, m.ChatID)))
		htmlReply(ctx, m, "Click on the button to see the chat rules!", kb)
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
			text = "Welcome {first}!"
		}
		for _, id := range joined {
			r := renderRose(text, fillFor(ctx, b, id, m.ChatID))
			if r.HTML == "" {
				continue
			}
			if _, err := b.SendMessage(ctx, m.ChatID, r.HTML, r.sendOpts(0)...); err != nil {
				logf("welcome in %d failed: %v", m.ChatID, err)
			}
		}
	})
}
