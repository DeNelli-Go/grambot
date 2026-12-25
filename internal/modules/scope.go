package modules

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
)

const needChatText = "This command works in groups, or in PM while connected to a chat. Use /connect in the group to link it."

// pmCommands are the commands that act on the user or on the bot itself, so a
// connected chat must not redirect them.
var pmCommands = map[string]bool{
	"start": true, "help": true, "connect": true, "connection": true, "connections": true,
	"disconnect": true, "reconnect": true, "privacy": true, "id": true,
	"info": true, "afk": true, "markdownhelp": true, "donate": true,
	"ping": true, "echo": true, "runs": true, "limits": true,
	"users": true, "ownerstats": true, "ownerlog": true, "setownerlog": true,
	"unsetownerlog": true, "newfed": true, "myfeds": true, "fedinfo": true,
	"fedstat": true, "fedadmins": true, "fedsubs": true, "fednotif": true,
	"fedreason": true, "joinfed": true, "leavefed": true, "subfed": true,
	"unsubfed": true, "renamefed": true, "delfed": true, "fedexport": true,
	"fedimport": true, "fbanlist": true, "gbanlist": true, "quietfed": true,
	"fban": true, "unfban": true, "gban": true, "ungban": true,
	"fbroadcast": true, "fpromote": true, "fdemote": true, "feddemoteme": true,
	"fbanstat": true,
}

// commandScope points a PM command at the chat the sender is connected to, so
// admin commands act there while every reply still lands in the PM.
func commandScope(b *core.Bot, m *gogram.Message, name string) *gogram.Message {
	if m.ChatID <= 0 || pmCommands[name] {
		return m
	}
	chat, ok := b.Store.Connection(m.FromID)
	if !ok || chat >= 0 {
		return m
	}
	sc := *m
	sc.ChatID = chat
	sc.OriginChatID = m.ChatID
	sc.ReplyToMessageID = 0
	return &sc
}

// pmCallbacks belong to the PM itself or to the user, not to a chat.
var pmCallbacks = []string{"help:", "conncmd:", "conn:", "privacy", "donate", "delfed_", "fedadm:", "fprom_"}

// callbackScope points a PM button press at the chat the presser is connected
// to, so the buttons a command showed act on that chat.
func callbackScope(b *core.Bot, q *gogram.CallbackQuery) *gogram.CallbackQuery {
	if q.ChatID <= 0 {
		return q
	}
	for _, p := range pmCallbacks {
		if strings.HasPrefix(string(q.Data), p) {
			return q
		}
	}
	chat, ok := b.Store.Connection(q.FromID)
	if !ok || chat >= 0 {
		return q
	}
	sc := *q
	sc.ChatID = chat
	sc.OriginChatID = q.ChatID
	return &sc
}

// callbackHome is the chat a button's own message lives in.
func callbackHome(q *gogram.CallbackQuery) int64 {
	if q.OriginChatID != 0 {
		return q.OriginChatID
	}
	return q.ChatID
}

// scoped reports whether the message acts on a connected chat from PM.
func scoped(m *gogram.Message) bool { return m.OriginChatID != 0 }

// sayChat is where a command's own output belongs: the PM the command came
// from when the message is scoped, otherwise the chat itself.
func sayChat(m *gogram.Message) int64 {
	if m.OriginChatID != 0 {
		return m.OriginChatID
	}
	return m.ChatID
}

// replyMsgID is the message a send into the acting chat should reply to. A
// scoped command's own message lives in PM, so it cannot be replied to there.
func replyMsgID(m *gogram.Message) int {
	if m.OriginChatID != 0 {
		return 0
	}
	return m.ID
}

// messageRef reads a message id or a t.me message link for chatID.
func messageRef(chatID int64, arg string, resolve func(string) int64) (int, bool) {
	s := strings.TrimSpace(arg)
	if s == "" {
		return 0, false
	}
	if id, err := strconv.Atoi(s); err == nil {
		if id <= 0 {
			return 0, false
		}
		return id, true
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	s = strings.TrimPrefix(s, "www.")
	switch {
	case strings.HasPrefix(s, "t.me/"):
		s = strings.TrimPrefix(s, "t.me/")
	case strings.HasPrefix(s, "telegram.me/"):
		s = strings.TrimPrefix(s, "telegram.me/")
	default:
		return 0, false
	}
	parts := strings.Split(s, "/")
	switch {
	case len(parts) == 3 && parts[0] == "c":
		internal, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, false
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil || id <= 0 || chatID > -1000000000000 || internal != -1000000000000-chatID {
			return 0, false
		}
		return id, true
	case len(parts) == 2:
		id, err := strconv.Atoi(parts[1])
		if err != nil || id <= 0 || resolve == nil {
			return 0, false
		}
		if resolve(parts[0]) == chatID {
			return id, true
		}
	}
	return 0, false
}

// chatByUsername resolves a public username to its chat id, 0 when unknown.
func chatByUsername(ctx context.Context, b *core.Bot, username string) int64 {
	ch, err := b.GetChat(ctx, username)
	if err != nil || ch == nil {
		return 0
	}
	return ch.ID
}

// actionTarget is the message a message-action command works on: the replied-to
// message, or a message id or link given as the argument.
func actionTarget(ctx context.Context, b *core.Bot, m *gogram.Message, arg string) (int, bool) {
	if id, ok := replyTargetID(m); ok {
		return id, true
	}
	return messageRef(m.ChatID, arg, func(username string) int64 { return chatByUsername(ctx, b, username) })
}

// messageActionTarget is actionTarget for the delete-and-act family: it also
// returns the argument text left after the message reference.
func messageActionTarget(ctx context.Context, b *core.Bot, m *gogram.Message, args string) (int, string, bool) {
	if id, ok := replyTargetID(m); ok {
		return id, args, true
	}
	fields := strings.Fields(args)
	if len(fields) == 0 {
		return 0, args, false
	}
	id, ok := messageRef(m.ChatID, fields[0], func(username string) int64 { return chatByUsername(ctx, b, username) })
	if !ok {
		return 0, args, false
	}
	return id, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(args), fields[0])), true
}

var errNoTargetUser = errors.New("no target user")

// actionUser is the user a delete-and-act command works on: the sender of the
// target message when the arguments name no user of their own.
func actionUser(ctx context.Context, b *core.Bot, m *gogram.Message, msgID int, rest string) (*gogram.User, error) {
	if strings.TrimSpace(rest) == "" && m.ReplyToMessageID == 0 {
		u, ok := senderOf(ctx, b, m.ChatID, msgID)
		if !ok {
			return nil, errNoTargetUser
		}
		return u, nil
	}
	return targetUser(ctx, b, m, rest)
}

// senderOf is the user who sent a message in the acting chat.
func senderOf(ctx context.Context, b *core.Bot, chatID int64, id int) (*gogram.User, bool) {
	msg, err := b.GetMessage(ctx, chatID, id)
	if err != nil || msg == nil || msg.FromID == 0 {
		return nil, false
	}
	u, err := b.GetUser(ctx, msg.FromID)
	if err != nil || u == nil {
		return &gogram.User{ID: msg.FromID}, true
	}
	return u, true
}
