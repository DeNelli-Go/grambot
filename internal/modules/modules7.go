package modules

// Connections: link a user's PM to a group they administer, so data commands
// (notes, filters, ...) run in PM act on the group's database.
// Reply strings captured verbatim from the live classic bot (pm_cmds capture).
// The [Admin commands]/[User commands] buttons' callback payloads were not
// captured; they open grambot's own command lists for the connected chat.

import (
	"context"
	"fmt"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
)

// connCmdsKeyboard is the button pair attached to connect/connection replies.
func connCmdsKeyboard() *gogram.InlineKeyboard {
	return gogram.NewInlineKeyboard().
		Row(gogram.CallbackButton("Admin commands", "conncmd:admin")).
		Row(gogram.CallbackButton("User commands", "conncmd:user"))
}

// connectChat verifies the bot is in the chat and the user admins it, then
// links their PM to it. Returns the chat title and a failure string ("" = ok).
func connectChat(ctx context.Context, b *core.Bot, userID, chatID int64) (string, string) {
	title := chatTitle(ctx, b, chatID)
	if title == "" {
		return "", "You need to be in the chat to connect to it."
	}
	if !b.IsAdmin(ctx, chatID, userID) {
		return title, "You need to be an admin in this chat to connect to it."
	}
	if err := b.Store.SetConnection(userID, chatID); err != nil {
		logf("set connection for %d failed: %v", userID, err)
		return title, "Something went wrong connecting to that chat."
	}
	if err := b.Store.PushConnHistory(userID, chatID); err != nil {
		logf("conn history for %d failed: %v", userID, err)
	}
	return title, ""
}

// handleConnDeepLink processes a /start connect_<chatid> payload in PM.
func handleConnDeepLink(ctx context.Context, b *core.Bot, m *gogram.Message, chatID int64) {
	title, fail := connectChat(ctx, b, m.FromID, chatID)
	if fail != "" {
		m.Reply(ctx, fail)
		return
	}
	htmlReply(ctx, m, fmt.Sprintf("You have been connected to %s!", title), connCmdsKeyboard())
}

// connHistoryKeyboard lists the user's recent chats as reconnect buttons,
// nil when there is no history.
func connHistoryKeyboard(ctx context.Context, b *core.Bot, userID int64) *gogram.InlineKeyboard {
	hist := b.Store.ConnHistory(userID)
	if len(hist) == 0 {
		return nil
	}
	kb := gogram.NewInlineKeyboard()
	for _, id := range hist {
		kb.Row(gogram.CallbackButton(" "+chatTitle(ctx, b, id), fmt.Sprintf("conn:%d", id)))
	}
	return kb
}

func connList(active int64, has bool, hist []int64, title func(int64) string) string {
	ids := make([]int64, 0, len(hist)+1)
	if has {
		ids = append(ids, active)
	}
	for _, id := range hist {
		if has && id == active {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return ""
	}
	lines := []string{"Connected chats:"}
	for _, id := range ids {
		name, named := "", false
		if t := title(id); t != "" {
			name, named = "\""+esc(t)+"\"", true
		}
		switch {
		case named && has && id == active:
			lines = append(lines, fmt.Sprintf("- %s (%d) [active]", name, id))
		case named:
			lines = append(lines, fmt.Sprintf("- %s (%d)", name, id))
		case has && id == active:
			lines = append(lines, fmt.Sprintf("- %d [active]", id))
		default:
			lines = append(lines, fmt.Sprintf("- %d", id))
		}
	}
	lines = append(lines, "Use /connect with a chat id to switch.")
	return strings.Join(lines, "\n")
}

func registerConnections(b *core.Bot) {
	b.OnCommand("connect", func(ctx context.Context, m *gogram.Message, args string) {
		args = strings.TrimSpace(args)
		if m.ChatID < 0 {
			if !b.IsAdmin(ctx, m.ChatID, m.FromID) {
				m.Reply(ctx, "You need to be an admin to do that.")
				return
			}
			kb := gogram.NewInlineKeyboard().Row(gogram.URLButton("Connect to chat",
				fmt.Sprintf("https://t.me/%s?start=connect_%d", b.Me().Username, m.ChatID)))
			htmlReply(ctx, m, "Tap the following button to connect to this chat in PM", kb)
			return
		}
		if args == "" {
			kb := connHistoryKeyboard(ctx, b, m.FromID)
			if kb == nil {
				m.Reply(ctx, "You need to give me a chat to connect to! Use /connect <chatid>.")
				return
			}
			htmlReply(ctx, m, "Select a chat to reconnect to:", kb)
			return
		}
		id, err := parseChatRef(args)
		if err != nil {
			m.Reply(ctx, "You need to be in the chat to connect to it.")
			return
		}
		title, fail := connectChat(ctx, b, m.FromID, id)
		if fail != "" {
			m.Reply(ctx, fail)
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("You have been connected to %s!", title), connCmdsKeyboard())
	})

	b.OnCommand("disconnect", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			m.Reply(ctx, "You need to be in pm to use this.")
			return
		}
		if _, ok := b.Store.Connection(m.FromID); !ok {
			m.Reply(ctx, "You aren't connected to any chats! Anything you save here is for your eyes only :)")
			return
		}
		if err := b.Store.ClearConnection(m.FromID); err != nil {
			logf("clear connection for %d failed: %v", m.FromID, err)
		}
		m.Reply(ctx, "Disconnected from chat.")
	})

	b.OnCommand("connection", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			m.Reply(ctx, "You need to be in pm to use this.")
			return
		}
		chatID, ok := b.Store.Connection(m.FromID)
		if !ok {
			m.Reply(ctx, "You aren't connected to any chats! Anything you save here is for your eyes only :)")
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("You are currently connected to \"%s\".", chatTitle(ctx, b, chatID)), connCmdsKeyboard())
	})

	b.OnCommand("connections", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			m.Reply(ctx, "You need to be in pm to use this.")
			return
		}
		active, has := b.Store.Connection(m.FromID)
		text := connList(active, has, b.Store.ConnHistory(m.FromID), func(id int64) string {
			return chatTitle(ctx, b, id)
		})
		if text == "" {
			m.Reply(ctx, "You aren't connected to any chats! Anything you save here is for your eyes only :)")
			return
		}
		htmlReply(ctx, m, text, nil)
	})

	b.OnCommand("reconnect", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			m.Reply(ctx, "You need to be in pm to use this.")
			return
		}
		kb := connHistoryKeyboard(ctx, b, m.FromID)
		if kb == nil {
			m.Reply(ctx, "You have no recent chats to reconnect to!")
			return
		}
		htmlReply(ctx, m, "Select a chat to reconnect to:", kb)
	})

	// History pick from the reconnect list.
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		id, err := parseChatRef(strings.TrimPrefix(string(q.Data), "conn:"))
		if err != nil {
			q.Answer(ctx, "You need to be in the chat to connect to it.", false)
			return
		}
		title, fail := connectChat(ctx, b, q.FromID, id)
		if fail != "" {
			q.Answer(ctx, fail, false)
			return
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, fmt.Sprintf("You have been connected to %s!", title),
			gogram.Markup(connCmdsKeyboard().Object()))
		q.Answer(ctx, "", false)
	}, "conn:")

	// [Admin commands]/[User commands] on connect replies: list what the user
	// can run against the connected chat from PM. (Button callbacks were not
	// captured; lists follow the help pages.)
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		var text string
		if string(q.Data) == "conncmd:back" {
			text = "You aren't connected to any chats! Anything you save here is for your eyes only :)"
			if chatID, ok := b.Store.Connection(q.FromID); ok {
				text = fmt.Sprintf("You are currently connected to \"%s\".", chatTitle(ctx, b, chatID))
			}
			b.EditMessage(ctx, q.ChatID, q.MessageID, text, gogram.Markup(connCmdsKeyboard().Object()))
			q.Answer(ctx, "", false)
			return
		}
		if string(q.Data) == "conncmd:admin" {
			text = "Admin commands you can use here:\n" +
				"/save, /clear - manage notes\n/filter, /stop - manage filters\n" +
				"/setrules - set the chat's rules\n/disconnect - leave this chat"
		} else {
			text = "User commands you can use here:\n" +
				"/get, /notes - view notes\n/filters - view filters\n/rules - view the chat's rules"
		}
		kb := gogram.NewInlineKeyboard().Row(gogram.CallbackButton("Back", "conncmd:back"))
		b.EditMessage(ctx, q.ChatID, q.MessageID, text, gogram.Markup(kb.Object()))
		q.Answer(ctx, "", false)
	}, "conncmd:")
}
