// Package modules holds the bot's feature modules, registered at startup.
package modules

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/i18n"
)

// startText is the PM /start greeting (classic wording, bot name swapped).
const startText = "Hey there! My name is Clara - I'm here to help you manage your groups! Use /help to find out how to use me to my full potential.\n\nJoin my <a href=\"https://t.me/ClaraSupportChannel\">news channel</a> to get information on all the latest updates.\n\nCheck /privacy to view the privacy policy, and interact with your data."

// Register wires every module's commands onto the bot.
func Register(b *core.Bot) {
	// Built-in replies and button labels follow the chat's /setlang choice.
	// Admin-written text is never matched, so it is sent as written.
	b.SetLocalizer(func(chat int64, text string) string {
		return i18n.Translate(b.Store.Settings(chat).Lang, text)
	})
	b.SetCommandScope(func(m *gogram.Message, name string) *gogram.Message {
		return commandScope(b, m, name)
	})
	b.SetCallbackScope(func(q *gogram.CallbackQuery) *gogram.CallbackQuery {
		return callbackScope(b, q)
	})
	registerMisc(b)
	registerBans(b)
	registerMutes(b)
	registerWarns(b)
	registerApprovals(b)
	registerSilent(b)
	registerNotes(b)
	registerWelcome(b)
	registerFilters(b)
	registerAdmin(b)
	registerChatData(b)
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
	registerFederations(b)
	registerPins(b)
	registerAdminSettings(b)
	registerMiscExtras(b)
	registerTopics(b)
	registerRSS(b)
	registerTranslations(b)
	registerUsers(b)
	registerExtras(b)
	registerAntiraid(b)
	registerLockTypes(b)
	registerCaptcha(b)
	registerHelp(b)
	registerConnections(b)
	registerCleaning(b)
	registerExport(b)
	registerImport(b)
	registerSetLang(b)
	registerOwnerLog(b)
	registerPrivacy(b)
}

func registerMisc(b *core.Bot) {
	b.OnCommand("start", func(ctx context.Context, m *gogram.Message, args string) {
		log.Printf("/start from %d in chat %d", m.FromID, m.ChatID)
		if m.ChatID < 0 {
			m.Reply(ctx, greetStart(firstName(ctx, b, m.FromID), "group"))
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
						replyFmt(ctx, b, m, n.Text, nil, cid)
					} else {
						m.Reply(ctx, "This note does not exist!")
					}
					return
				}
			}
		}
		if cid, ok := captchaPayload(args); ok && captchaStart != nil {
			captchaStart(ctx, m, cid)
			return
		}
		if cid, ok := parseConnPayload(args); ok {
			handleConnDeepLink(ctx, b, m, cid)
			return
		}
		if chatID, err := strconv.ParseInt(strings.TrimSpace(args), 10, 64); err == nil && chatID < 0 {
			// Deep link from a group's "Rules" button: DM that chat's rules.
			if rules := b.Store.Settings(chatID).Rules; rules != "" {
				replyFmt(ctx, b, m, rules, nil, chatID)
			} else {
				m.Reply(ctx, "The group admins haven't set any rules for this chat yet. This probably doesn't mean it's lawless though...!")
			}
			return
		}
		kb := gogram.NewInlineKeyboard().Row(
			gogram.URLButton("Add me to your chat!", fmt.Sprintf("https://t.me/%s?startgroup=true", b.Me().Username)),
			gogram.URLButton("⭐ Get your own Clara", "https://github.com/shamilhabeebnelli"))
		if _, err := m.Reply(ctx, greetStart(esc(firstName(ctx, b, m.FromID)), "pm"), gogram.Parse("html"), gogram.DisablePreview(), gogram.Markup(kb.Object())); err != nil {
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
			m.Reply(ctx, needChatText)
			return
		}
		if !b.IsAdmin(ctx, m.ChatID, m.FromID) {
			if !b.Store.Settings(m.ChatID).AdminErrorOff {
				m.Reply(ctx, "You need to be an admin to do that.")
			}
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
		logAction(ctx, b, m, m.ChatID, "admin", "BAN", u, reasonExtra(reasonAfterTarget(m, args)))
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
		logAction(ctx, b, m, m.ChatID, "admin", "UNBAN", u, "") // tag NOT CAPTURED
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
		logAction(ctx, b, m, m.ChatID, "admin", "KICK", u, reasonExtra(reasonAfterTarget(m, args))) // tag NOT CAPTURED
	}))
	b.OnCommand("kickme", func(ctx context.Context, m *gogram.Message, _ string) {
		if b.IsAdmin(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "Ha, I'm not kicking you, you're an admin! You're stuck with everyone here.")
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
		logAction(ctx, b, m, m.ChatID, "admin", "MUTE", u, reasonExtra(reasonAfterTarget(m, args))) // tag NOT CAPTURED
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
		logAction(ctx, b, m, m.ChatID, "admin", "UNMUTE", u, "") // tag NOT CAPTURED
	}))
}

func registerNotes(b *core.Bot) {
	b.OnCommand("save", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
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
		htmlReply(ctx, m, fmt.Sprintf("Saved note <code>%s</code>.", esc(name)), nil)
		logAction(ctx, b, m, scopedChat(b, m), "settings", "SAVENOTE", nil, "<b>Note name</b>: "+esc(name))
	}))
	b.OnCommand("get", func(ctx context.Context, m *gogram.Message, args string) {
		name := strings.TrimSpace(args)
		if name == "" {
			m.Reply(ctx, "Not enough arguments!")
			return
		}
		n, ok := b.Store.Note(scopedChat(b, m), name)
		if !ok {
			m.Reply(ctx, "Note not found.")
			return
		}
		if privateNoteButton(ctx, b, m, name) {
			return
		}
		replyFmt(ctx, b, m, n.Text, nil, scopedChat(b, m))
	})
	b.OnCommand("clear", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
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
		htmlReply(ctx, m, fmt.Sprintf("Note '<code>%s</code>' deleted!", esc(name)), nil)
		logAction(ctx, b, m, scopedChat(b, m), "settings", "CLEARNOTE", nil, "<b>Note name</b>: "+esc(name))
	}))
	notesList := func(ctx context.Context, m *gogram.Message, _ string) {
		names := b.Store.NoteNames(scopedChat(b, m))
		if len(names) == 0 {
			m.Reply(ctx, fmt.Sprintf("No notes in %s!", chatTitle(ctx, b, scopedChat(b, m))))
			return
		}
		sort.Strings(names)
		m.Reply(ctx, fmt.Sprintf("List of notes in %s:\n - %s\nYou can retrieve these notes by using /get notename, or #notename", chatTitle(ctx, b, scopedChat(b, m)), strings.Join(names, "\n - ")))
	}
	b.OnCommand("notes", notesList)
	b.OnCommand("saved", notesList)
	// "#name" recalls a note.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || !strings.HasPrefix(m.Text, "#") || strings.ContainsAny(m.Text, " \n") {
			return
		}
		chatID := scopedChat(b, m)
		if n, ok := b.Store.Note(chatID, m.Text[1:]); ok {
			if privateNoteButton(ctx, b, m, m.Text[1:]) {
				return
			}
			replyFmt(ctx, b, m, n.Text, nil, chatID)
		}
	})
}

func registerWelcome(b *core.Bot) {
	registerGreetings(b)
	registerRules(b)
}

// greetStart personalises the /start greeting with the sender's first name.
// where is "pm" for the private-chat text or "group" for the short group reply.
func greetStart(first, where string) string {
	first = strings.TrimSpace(first)
	if where == "group" {
		if first == "" {
			return "Heya :) PM me if you have any questions on how to use me!"
		}
		return "Heya " + first + " :) PM me if you have any questions on how to use me!"
	}
	if first == "" {
		return startText
	}
	return strings.Replace(startText, "Hey there! ", "Hi "+first+"! ", 1)
}
