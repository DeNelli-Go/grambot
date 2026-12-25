package modules

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"denelli.in/gogram/gogram"

	"github.com/DeNelli-Go/grambot/internal/core"
)

// purgeIDs lists the message ids from..to inclusive, in chunks of at most 100
// (Telegram's per-call delete limit).
func purgeIDs(from, to int) [][]int {
	var out [][]int
	for lo := from; lo <= to; lo += 100 {
		hi := lo + 99
		if hi > to {
			hi = to
		}
		ids := make([]int, 0, hi-lo+1)
		for i := lo; i <= hi; i++ {
			ids = append(ids, i)
		}
		out = append(out, ids)
	}
	return out
}

func purgeRange(ctx context.Context, b *core.Bot, chatID int64, from, to int) error {
	for _, ids := range purgeIDs(from, to) {
		if _, err := b.DeleteMessages(ctx, chatID, ids...); err != nil {
			return err
		}
	}
	return nil
}

// replyTargetID returns the id of the message m replies to, or false when m
// carries no usable reply reference. Reply metadata can report an id that is
// zero, negative, or not before the command's own id; purge and pin style
// handlers must treat every one of those as "no reply" and answer with their
// usage error instead of acting on a bogus target.
func replyTargetID(m *gogram.Message) (int, bool) {
	if m.ReplyToMessageID <= 0 || m.ReplyToMessageID >= m.ID {
		return 0, false
	}
	return m.ReplyToMessageID, true
}

// deleteTooOldText is the reply when Telegram refuses to delete a message:
// MESSAGE_DELETE_FORBIDDEN means the message is over two days old.
const deleteTooOldText = "You cannot delete messages over two days old. Please choose a more recent message."

// deleteForbidden reports whether err is Telegram's MESSAGE_DELETE_FORBIDDEN,
// returned when the bot may not delete the message.
func deleteForbidden(err error) bool {
	return err != nil && strings.Contains(err.Error(), "MESSAGE_DELETE_FORBIDDEN")
}

// purgeFail answers a failed purge-family delete: the friendly too-old text
// when Telegram refused, otherwise the raw error with its prefix.
func purgeFail(ctx context.Context, m *gogram.Message, prefix string, err error) {
	if deleteForbidden(err) {
		m.Reply(ctx, deleteTooOldText)
		return
	}
	m.Reply(ctx, prefix+err.Error())
}

// purgeBounds is the message range a purge deletes: the replied-to message up
// to the command message, or the ids given as arguments, ending at the newest
// message when only the start is given.
func purgeBounds(ctx context.Context, b *core.Bot, m *gogram.Message, args string) (int, int, bool) {
	if m.ReplyToMessageID > 0 && m.ReplyToMessageID < m.ID && strings.TrimSpace(args) == "" {
		return m.ReplyToMessageID, m.ID, true
	}
	fields := strings.Fields(args)
	if len(fields) == 0 {
		return 0, 0, false
	}
	resolve := func(username string) int64 { return chatByUsername(ctx, b, username) }
	from, ok := messageRef(m.ChatID, fields[0], resolve)
	if !ok {
		return 0, 0, false
	}
	to := replyMsgID(m)
	if len(fields) > 1 {
		to, ok = messageRef(m.ChatID, fields[1], resolve)
		if !ok {
			return 0, 0, false
		}
	} else if to == 0 {
		last, err := b.LatestMessageID(ctx, m.ChatID)
		if err != nil {
			return 0, 0, false
		}
		to = last
	}
	if from > to {
		from, to = to, from
	}
	return from, to, true
}

func registerPurge(b *core.Bot) {
	var mu sync.Mutex
	marks := map[int64]int{}

	b.OnCommand("purge", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		from, to, ok := purgeBounds(ctx, b, m, args)
		if !ok {
			m.Reply(ctx, "Reply to a message, or give me the id of one, to show me where to purge from.")
			return
		}
		if err := purgeRange(ctx, b, m.ChatID, from, to); err != nil {
			purgeFail(ctx, m, "Purge failed: ", err)
			return
		}
		htmlReply(ctx, m, "Purge complete.", nil)
	}))
	b.OnCommand("spurge", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		from, to, ok := purgeBounds(ctx, b, m, args)
		if !ok {
			m.Reply(ctx, "Reply to a message, or give me the id of one, to show me where to purge from.")
			return
		}
		if err := purgeRange(ctx, b, m.ChatID, from, to); err != nil && deleteForbidden(err) {
			m.Reply(ctx, deleteTooOldText)
		}
	}))
	b.OnCommand("purgefrom", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		from, ok := actionTarget(ctx, b, m, args)
		if !ok {
			m.Reply(ctx, "Reply to a message, or give me the id of one, to show me where to purge from.") // NOT CAPTURED
			return
		}
		mu.Lock()
		marks[m.ChatID] = from
		mu.Unlock()
		m.Reply(ctx, "Message marked for deletion. Reply to another message with /purgeto to delete all messages in between.")
	}))
	b.OnCommand("purgeto", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		mu.Lock()
		from, ok := marks[m.ChatID]
		mu.Unlock()
		if !ok {
			m.Reply(ctx, "Use /purgefrom on a message first, then reply to another message with /purgeto.") // NOT CAPTURED
			return
		}
		to, ok := actionTarget(ctx, b, m, args)
		if !ok {
			m.Reply(ctx, "Reply to the message to purge up to.") // NOT CAPTURED
			return
		}
		lo, hi := from, to
		if lo > hi {
			lo, hi = hi, lo
		}
		if err := purgeRange(ctx, b, m.ChatID, lo, hi); err != nil {
			purgeFail(ctx, m, "Purge failed: ", err)
			return
		}
		mu.Lock()
		delete(marks, m.ChatID)
		mu.Unlock()
		htmlReply(ctx, m, "Purge complete.", nil)
	}))
	b.OnCommand("del", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		target, ok := actionTarget(ctx, b, m, args)
		if !ok {
			m.Reply(ctx, "Reply to a message, or give me the id of one, to let me know what to delete.")
			return
		}
		if scoped(m) {
			if _, err := b.DeleteMessages(ctx, m.ChatID, target); err != nil {
				purgeFail(ctx, m, "Delete failed: ", err)
				return
			}
			htmlReply(ctx, m, "Purge complete.", nil)
			return
		}
		if _, err := b.DeleteMessages(ctx, m.ChatID, target, m.ID); err != nil {
			purgeFail(ctx, m, "Delete failed: ", err)
			return
		}
		htmlReply(ctx, m, "Purge complete.", nil)
	}))
}

func registerChatData(b *core.Bot) {
	registerPurge(b)
	b.OnCommand("clearall", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID > 0 {
			m.Reply(ctx, "This command works in groups.")
			return
		}
		if !b.IsCreator(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "Only the chat creator can do that.") // NOT CAPTURED
			return
		}
		kb := gogram.NewInlineKeyboard().
			Row(gogram.CallbackButton("Delete all notes", "clearall_yes")).
			Row(gogram.CallbackButton("Cancel", "clearall_no"))
		htmlReply(ctx, m, fmt.Sprintf("Are you sure you would like to clear <b>ALL</b> notes in %s? This action cannot be undone.", esc(chatTitle(ctx, b, m.ChatID))), kb)
	})
	b.OnCommand("reset", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID > 0 {
			m.Reply(ctx, "This command works in groups.")
			return
		}
		if !b.IsCreator(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "Only the chat creator can do that.") // NOT CAPTURED
			return
		}
		kb := gogram.NewInlineKeyboard().Row(
			gogram.CallbackButton("Confirm", "reset_yes"),
			gogram.CallbackButton("Cancel", "reset_no"))
		htmlReply(ctx, m, fmt.Sprintf("Are you sure you want to reset all the chat settings for '%s'?\n\nThis will remove the federation, as well as all blocklists, filters, notes, warnings, etc.", esc(chatTitle(ctx, b, m.ChatID))), kb)
	})
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		data := string(q.Data)
		if q.ChatID == 0 || !b.IsCreator(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "Only the chat creator can do that.", true)
			return
		}
		home := callbackHome(q)
		switch data {
		case "clearall_no":
			b.EditMessage(ctx, home, q.MessageID, "Clearing all notes has been cancelled.") // NOT CAPTURED
		case "clearall_yes":
			if _, err := b.Store.ClearNotes(q.ChatID); err != nil {
				q.Answer(ctx, "Could not save.", true)
				return
			}
			b.EditMessage(ctx, home, q.MessageID, "Deleted all chat notes.")
		case "reset_no":
			b.EditMessage(ctx, home, q.MessageID, "Chat reset has been cancelled.") // NOT CAPTURED
		case "reset_yes":
			backup, err := b.Store.ExportChat(q.ChatID)
			if err == nil {
				err = b.Store.ResetChat(q.ChatID)
			}
			if err != nil {
				q.Answer(ctx, "Could not reset: "+err.Error(), true)
				return
			}
			b.DeleteMessages(ctx, home, q.MessageID)
			b.SendMessage(ctx, home, "Chat has been reset! A backup of the old settings is attached; you can restore it with /import.") // NOT CAPTURED
			b.SendDocument(ctx, home, backup, "", []gogram.DocumentOption{gogram.FileName("chat_backup.json"), gogram.MimeType("application/json")})
		}
	}, "clearall_", "reset_")
}
