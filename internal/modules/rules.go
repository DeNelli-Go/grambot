package modules

import (
	"context"
	"fmt"
	"strings"

	"denelli.in/gogram/gogram"

	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

const noRulesText = "This chat doesn't seem to have had any rules set yet... I wouldn't take that as an invitation though."

func rulesHeader(title string) string {
	return fmt.Sprintf("<b>The rules for </b><code>%s</code><b> are:</b>", esc(title))
}

// privateNoteButton answers /get and #name with a PM button when the chat
// has private notes on. It reports whether it replied.
func privateNoteButton(ctx context.Context, b *core.Bot, m *gogram.Message, name string) bool {
	if scoped(m) || m.ChatID > 0 || !b.Store.Settings(m.ChatID).PrivateNotes {
		return false
	}
	kb := gogram.NewInlineKeyboard().Row(gogram.URLButton("Click me!",
		fmt.Sprintf("https://t.me/%s?start=note_%d_%s", b.Me().Username, m.ChatID, name)))
	htmlReply(ctx, m, fmt.Sprintf("Tap here to view '%s' in your private chat.", esc(name)), kb) // NOT CAPTURED
	return true
}

func registerRules(b *core.Bot) {
	save := func(ctx context.Context, m *gogram.Message, mut func(s *store.Settings)) bool {
		s := b.Store.Settings(m.ChatID)
		mut(&s)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return false
		}
		return true
	}
	b.OnCommand("setrules", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		text := strings.TrimSpace(args)
		if text == "" && m.ReplyToMessageID != 0 {
			if r, err := b.GetReplyTarget(ctx, m.ChatID, m.ID); err == nil && r != nil {
				text = strings.TrimSpace(r.Text)
			}
		}
		if text == "" {
			m.Reply(ctx, "You need to give me rules to set!")
			return
		}
		if save(ctx, m, func(s *store.Settings) { s.Rules = text }) {
			htmlReply(ctx, m, fmt.Sprintf("New rules for %s set successfully!", esc(chatTitle(ctx, b, m.ChatID))), nil)
			logAction(ctx, b, m, m.ChatID, "settings", "RULES", nil, "New rules have been set.\n\n"+esc(text))
		}
	}))
	clear := func(ctx context.Context, m *gogram.Message, _ string) {
		if save(ctx, m, func(s *store.Settings) { s.Rules = "" }) {
			htmlReply(ctx, m, fmt.Sprintf("Rules for %s were successfully cleared!", esc(chatTitle(ctx, b, m.ChatID))), nil)
			logAction(ctx, b, m, m.ChatID, "settings", "RULES", nil, "Rules have been reset.")
		}
	}
	b.OnCommand("clearrules", needAdmin(b, clear))
	b.OnCommand("resetrules", needAdmin(b, clear))

	b.OnCommand("rules", func(ctx context.Context, m *gogram.Message, args string) {
		chatID := scopedChat(b, m)
		s := b.Store.Settings(chatID)
		title := chatTitle(ctx, b, chatID)
		if s.Rules == "" {
			htmlReply(ctx, m, rulesHeader(title)+"\n\n"+noRulesText, nil)
			return
		}
		if !scoped(m) && m.ChatID < 0 && s.PrivateRules {
			label := s.RulesButton
			if label == "" {
				label = "Rules"
			}
			kb := gogram.NewInlineKeyboard().Row(gogram.URLButton(label, fmt.Sprintf("https://t.me/%s?start=%d", b.Me().Username, m.ChatID)))
			htmlReply(ctx, m, "Click on the button to see the chat rules!", kb)
			return
		}
		if strings.EqualFold(strings.TrimSpace(args), "noformat") {
			htmlReply(ctx, m, rulesHeader(title)+"\n\n"+esc(s.Rules), nil) // NOT CAPTURED
			return
		}
		r := renderFmt(s.Rules, fillFor(ctx, b, m.FromID, chatID))
		opts := r.sendOpts(replyMsgID(m))
		if _, err := b.SendMessage(ctx, sayChat(m), rulesHeader(title)+"\n\n"+r.HTML, opts...); err != nil { // header NOT CAPTURED
			logf("rules reply to %d failed: %v", m.ChatID, err)
		}
	})

	b.OnCommand("privaterules", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		title := esc(chatTitle(ctx, b, m.ChatID))
		say := func(v bool) {
			if v {
				htmlReply(ctx, m, "Use of /rules will send the rules to the user's PM.", nil)
			} else {
				htmlReply(ctx, m, fmt.Sprintf("All /rules commands will send the rules to %s.", title), nil)
			}
		}
		if strings.TrimSpace(args) == "" {
			if b.Store.Settings(m.ChatID).Rules == "" {
				m.Reply(ctx, "You haven't set any rules yet; how about you do that first?")
				return
			}
			say(b.Store.Settings(m.ChatID).PrivateRules)
			return
		}
		v, ok := strictBool(args)
		if !ok {
			m.Reply(ctx, "I only understand the following: yes/no/on/off")
			return
		}
		if save(ctx, m, func(s *store.Settings) { s.PrivateRules = v }) {
			say(v)
		}
	}))
	b.OnCommand("setrulesbutton", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		name := strings.TrimSpace(args)
		if name == "" {
			cur := b.Store.Settings(m.ChatID).RulesButton
			if cur == "" {
				cur = "Rules"
			}
			m.Reply(ctx, "The rules button will be called:\n"+cur+"\nTo change the button name, try this command again followed by the new name")
			return
		}
		if save(ctx, m, func(s *store.Settings) { s.RulesButton = name }) {
			htmlReply(ctx, m, "Updated the rules button name!", nil)
		}
	}))
	b.OnCommand("resetrulesbutton", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if save(ctx, m, func(s *store.Settings) { s.RulesButton = "" }) {
			m.Reply(ctx, "Reset the rules button name to default")
		}
	}))

	b.OnCommand("reports", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			if b.Store.Settings(m.ChatID).ReportsOff {
				htmlReply(ctx, m, "Reports are currently disabled in this chat.\nUsers will not be able to use the /report command or mention @admin.\n\nTo change this setting, try this command again, with one of the following args: yes/no/on/off", nil) // NOT CAPTURED
			} else {
				htmlReply(ctx, m, "Reports are currently enabled in this chat.\nUsers can use the /report command, or mention <a href=\"https://t.me/admin\">@admin</a>, to tag all admins.\n\nTo change this setting, try this command again, with one of the following args: yes/no/on/off", nil)
			}
			return
		}
		v, ok := strictBool(args)
		if !ok {
			m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.ReportsOff = !v }) {
			return
		}
		if v {
			m.Reply(ctx, "Users will now be able to report messages.")
		} else {
			htmlReply(ctx, m, `Users will no longer be able to report via <a href="https://t.me/admin">@admin</a> or /report.`, nil)
		}
	}))
	b.OnCommand("privatenotes", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			if b.Store.Settings(m.ChatID).PrivateNotes {
				m.Reply(ctx, "Your notes are currently being sent in private. Users will be given a button to get them in PM.") // NOT CAPTURED
			} else {
				m.Reply(ctx, "Your notes are currently being sent in the group.")
			}
			return
		}
		a := strings.ToLower(strings.TrimSpace(args))
		var v bool
		switch a {
		case "y", "yes", "on":
			v = true
		case "n", "no", "off":
		default:
			m.Reply(ctx, "failed to get boolean value from input: expected one of y/yes/on or n/no/off; got: "+strings.TrimSpace(args))
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.PrivateNotes = v }) {
			return
		}
		if v {
			m.Reply(ctx, "Clara will now send a message to your chat with a button redirecting to PM, where the user will receive the note.")
		} else {
			m.Reply(ctx, "Clara will now send notes straight to the group.")
		}
	}))
}

func registerAdminSettings(b *core.Bot) {
	b.OnCommand("anonadmin", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		title := esc(chatTitle(ctx, b, m.ChatID))
		if strings.TrimSpace(args) == "" {
			if b.Store.Settings(m.ChatID).AnonAdmin { // NOT CAPTURED
				htmlReply(ctx, m, fmt.Sprintf("%s currently allows all anonymous admins to use any admin command without restriction.", title), nil)
			} else {
				htmlReply(ctx, m, fmt.Sprintf("%s currently requires anonymous admins to press a button to confirm their permissions.", title), nil)
			}
			return
		}
		v, ok := strictBool(args)
		if !ok {
			m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.AnonAdmin = v
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("The anon admin setting for %s has been updated to %t.", title, v), nil)
	}))
	b.OnCommand("adminerror", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		title := esc(chatTitle(ctx, b, m.ChatID))
		say := func(on bool) {
			if on {
				htmlReply(ctx, m, fmt.Sprintf("%s now has admin errors <code>enabled</code>. Admin commands from non admins will be replied to, explaining why the command failed.", title), nil)
			} else {
				htmlReply(ctx, m, fmt.Sprintf("%s now has admin errors <code>disabled</code>. Admin commands from non admins will be ignored.", title), nil)
			}
		}
		if strings.TrimSpace(args) == "" {
			if b.Store.Settings(m.ChatID).AdminErrorOff { // disabled wording NOT CAPTURED
				htmlReply(ctx, m, fmt.Sprintf("%s currently has admin errors <code>disabled</code>. Admin commands from non admins will be ignored.", title), nil)
			} else {
				htmlReply(ctx, m, fmt.Sprintf("%s currently has admin errors <code>enabled</code>. Admin commands from non admins will be replied to, explaining why the command failed.", title), nil)
			}
			return
		}
		v, ok := strictBool(args)
		if !ok {
			m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.AdminErrorOff = !v
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		say(v)
	}))
}
