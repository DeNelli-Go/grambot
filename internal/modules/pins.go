package modules

import (
	"context"
	"fmt"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"

	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

// msgLink returns a t.me link to a message in a supergroup, or "" for chats
// that have no public message links (basic groups).
func msgLink(chatID int64, id int) string {
	const base = -1000000000000
	if chatID >= base {
		return ""
	}
	return fmt.Sprintf("https://t.me/c/%d/%d", base-chatID, id)
}

// linkedThis renders "[link]this message" the way Rose words it.
func linkedThis(chatID int64, id int) string {
	if l := msgLink(chatID, id); l != "" {
		return fmt.Sprintf(`<a href="%s">this message</a>`, l)
	}
	return "this message"
}

// isLinkedPost reports whether m is Telegram's automatic forward of a post
// from the chat's linked channel.
func isLinkedPost(m *gogram.Message) bool {
	if m.Raw == nil || m.Service {
		return false
	}
	fwd := m.Raw.Obj("fwd_from")
	if fwd == nil || fwd.Int("channel_post") == 0 {
		return false
	}
	return m.FromID == 777000 || m.FromID <= -1000000000000 || m.FromID == 0
}

// strictBool parses yes/no/on/off for the pin family's toggles.
func strictBool(arg string) (val, ok bool) {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "yes", "on":
		return true, true
	case "no", "off":
		return false, true
	}
	return false, false
}

func registerPins(b *core.Bot) {
	save := func(ctx context.Context, m *gogram.Message, mut func(s *store.Settings)) bool {
		s := b.Store.Settings(m.ChatID)
		mut(&s)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return false
		}
		return true
	}
	pinErr := func(err error) string {
		msg := err.Error()
		return "failed to pin message: unable to pinChatMessage: Bad Request: " + strings.ToLower(strings.ReplaceAll(msg, "_", " "))
	}

	b.OnCommand("pinned", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID > 0 {
			m.Reply(ctx, "This command works in groups.")
			return
		}
		title := esc(chatTitle(ctx, b, m.ChatID))
		p, err := b.PinnedMessage(ctx, m.ChatID)
		if err != nil || p == nil {
			htmlReply(ctx, m, fmt.Sprintf("There are no pinned messages in %s!", title), nil) // NOT CAPTURED
			return
		}
		if l := msgLink(m.ChatID, p.ID); l != "" {
			htmlReply(ctx, m, fmt.Sprintf(`The pinned message in %s is <a href="%s">here</a>.`, title, l), nil)
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("The pinned message in %s is here.", title), nil)
		b.ForwardMessages(ctx, m.ChatID, m.ChatID, p.ID)
	})

	b.OnCommand("pin", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if m.ReplyToMessageID == 0 {
			m.Reply(ctx, "You need to reply to a message to pin it!") // NOT CAPTURED
			return
		}
		mode := strings.ToLower(strings.TrimSpace(args))
		notify := mode == "loud" || mode == "notify" || mode == "violent"
		if err := b.PinMessage(ctx, m.ChatID, m.ReplyToMessageID, !notify); err != nil {
			m.Reply(ctx, pinErr(err))
			return
		}
		save(ctx, m, func(s *store.Settings) { s.LastPin = m.ReplyToMessageID })
		t := fmt.Sprintf("I have pinned %s.", linkedThis(m.ChatID, m.ReplyToMessageID))
		if notify {
			t = fmt.Sprintf("I have pinned %s and notified all members.", linkedThis(m.ChatID, m.ReplyToMessageID))
		}
		htmlReply(ctx, m, t, nil)
	}))

	b.OnCommand("permapin", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		raw := strings.TrimSpace(args)
		if raw == "" {
			m.Reply(ctx, "You need to give me something to pin!") // NOT CAPTURED
			return
		}
		r := renderRose(raw, fillFor(ctx, b, m.FromID, m.ChatID))
		sent, err := b.SendMessage(ctx, m.ChatID, r.HTML, r.sendOpts(0)...)
		if err != nil || sent == nil {
			m.Reply(ctx, "Could not send that message.")
			return
		}
		if err := b.PinMessage(ctx, m.ChatID, sent.ID, true); err != nil {
			m.Reply(ctx, pinErr(err))
			return
		}
		save(ctx, m, func(s *store.Settings) { s.LastPin = sent.ID })
		m.Reply(ctx, "Pinned message.")
	}))

	b.OnCommand("unpin", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ReplyToMessageID != 0 {
			if err := b.UnpinMessage(ctx, m.ChatID, m.ReplyToMessageID); err != nil {
				m.Reply(ctx, "failed to unpin message: "+err.Error())
				return
			}
			htmlReply(ctx, m, fmt.Sprintf("Unpinned %s.", linkedThis(m.ChatID, m.ReplyToMessageID)), nil)
			return
		}
		p, err := b.PinnedMessage(ctx, m.ChatID)
		if err != nil || p == nil {
			m.Reply(ctx, "There are no pinned messages to unpin!") // NOT CAPTURED
			return
		}
		if err := b.UnpinMessage(ctx, m.ChatID, p.ID); err != nil {
			m.Reply(ctx, "failed to unpin message: "+err.Error())
			return
		}
		m.Reply(ctx, "Unpinned the last pinned message.")
	}))

	b.OnCommand("unpinall", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		kb := gogram.NewInlineKeyboard().Row(
			gogram.CallbackButton("Yes", "unpinallConfirm"),
			gogram.CallbackButton("No", "unpinallCancel"))
		htmlReply(ctx, m, "Are you sure you want to unpin all messages?", kb)
	}))
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if q.ChatID == 0 || !b.IsAdmin(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "You need to be an admin to do that.", true)
			return
		}
		if string(q.Data) == "unpinallCancel" {
			b.EditMessage(ctx, q.ChatID, q.MessageID, "Unpinning of all pinned messages has been cancelled.") // NOT CAPTURED
			return
		}
		if err := b.UnpinAllMessages(ctx, q.ChatID); err != nil {
			q.Answer(ctx, "Could not unpin: "+err.Error(), true)
			return
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, "All pinned messages have been unpinned.")
	}, "unpinall")

	toggle := func(name string, get func(s store.Settings) bool, set func(s *store.Settings, v bool), on, off, status func(title string, cur bool) string) {
		b.OnCommand(name, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			title := esc(chatTitle(ctx, b, m.ChatID))
			if strings.TrimSpace(args) == "" {
				htmlReply(ctx, m, status(title, get(b.Store.Settings(m.ChatID))), nil)
				return
			}
			v, ok := strictBool(args)
			if !ok {
				m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
				return
			}
			if !save(ctx, m, func(s *store.Settings) { set(s, v) }) {
				return
			}
			if v {
				htmlReply(ctx, m, on(title, v), nil)
			} else {
				htmlReply(ctx, m, off(title, v), nil)
			}
		}))
	}
	toggle("antichannelpin",
		func(s store.Settings) bool { return s.AntiChannelPin },
		func(s *store.Settings, v bool) { s.AntiChannelPin = v },
		func(string, bool) string {
			return "<b>Enabled</b> anti channel pins. Automatic pins from a channel will now be replaced with the previous pin."
		},
		func(string, bool) string {
			return "<b>Disabled</b> anti channel pins. Automatic pins from a channel will not be removed."
		},
		func(_ string, cur bool) string { // NOT CAPTURED
			if cur {
				return "Anti channel pins are currently <b>enabled</b>. Automatic pins from a channel are replaced with the previous pin."
			}
			return "Anti channel pins are currently <b>disabled</b>. Automatic pins from a channel will not be removed."
		})
	toggle("cleanlinked",
		func(s store.Settings) bool { return s.CleanLinked },
		func(s *store.Settings, v bool) { s.CleanLinked = v },
		func(t string, _ bool) string {
			return fmt.Sprintf("<b>Enabled</b> linked channel post deletion in %s. Messages sent from the linked channel will be deleted.", t)
		},
		func(t string, _ bool) string {
			return fmt.Sprintf("<b>Disabled</b> linked channel post deletion in %s.", t)
		},
		func(t string, cur bool) string { // NOT CAPTURED
			if cur {
				return fmt.Sprintf("Linked channel post deletion is currently <b>enabled</b> in %s.", t)
			}
			return fmt.Sprintf("Linked channel post deletion is currently <b>disabled</b> in %s.", t)
		})

	// Linked-channel posts: delete them (cleanlinked) and restore the
	// previous pin when Telegram auto-pins one (antichannelpin).
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.ChatID > 0 || m.Out {
			return
		}
		s := b.Store.Settings(m.ChatID)
		if isLinkedPost(m) && s.CleanLinked {
			b.DeleteMessages(ctx, m.ChatID, m.ID)
			return
		}
		if m.Action == "messageActionPinMessage" && s.AntiChannelPin && m.ReplyToMessageID != 0 {
			pinned, err := b.GetMessage(ctx, m.ChatID, m.ReplyToMessageID)
			if err != nil || !isLinkedPost(pinned) {
				return
			}
			b.UnpinMessage(ctx, m.ChatID, pinned.ID)
			if s.LastPin != 0 && s.LastPin != pinned.ID {
				b.PinMessage(ctx, m.ChatID, s.LastPin, true)
			}
		}
	})
}
