package core

import (
	"context"
	"strings"
	"sync"

	"denelli.in/gogram/gogram"
)

// msgSeen remembers recently handled message keys for one handler so the same
// update delivered twice (live push plus getDifference recovery) runs once.
type msgSeen struct {
	mu    sync.Mutex
	keys  map[[2]int64]struct{}
	order [][2]int64
}

const seenLimit = 512

// first reports whether the message has not been seen by this handler yet.
func (s *msgSeen) first(m *gogram.Message) bool {
	if m.ID == 0 {
		return true
	}
	k := [2]int64{m.ChatID, int64(m.ID)}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys == nil {
		s.keys = make(map[[2]int64]struct{}, seenLimit)
	}
	if _, dup := s.keys[k]; dup {
		return false
	}
	s.keys[k] = struct{}{}
	s.order = append(s.order, k)
	if len(s.order) > seenLimit {
		delete(s.keys, s.order[0])
		s.order = s.order[1:]
	}
	return true
}

// OnMessage registers a handler that runs at most once per message.
func (b *Bot) OnMessage(h func(context.Context, *gogram.Message), filters ...gogram.Filter) {
	var seen msgSeen
	b.Client.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if seen.first(m) {
			h(ctx, m)
		}
	}, filters...)
}

// ScopeFunc rewrites a command message before its handler runs, for example
// to point a PM command at the chat the sender is connected to.
type ScopeFunc func(m *gogram.Message, command string) *gogram.Message

// SetCommandScope installs the rewrite applied to every command message.
func (b *Bot) SetCommandScope(f ScopeFunc) { b.scope = f }

// CallbackScopeFunc rewrites a button press before its handler runs.
type CallbackScopeFunc func(q *gogram.CallbackQuery) *gogram.CallbackQuery

// SetCallbackScope installs the rewrite applied to every button press.
func (b *Bot) SetCallbackScope(f CallbackScopeFunc) { b.cbScope = f }

// OnCallbackQuery registers a button handler behind the callback scope.
func (b *Bot) OnCallbackQuery(h func(context.Context, *gogram.CallbackQuery), dataPrefix ...string) {
	b.Client.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if b.cbScope != nil {
			q = b.cbScope(q)
		}
		h(ctx, q)
	}, dataPrefix...)
}

// OnCommand registers a "/name" handler that runs at most once per message.
func (b *Bot) OnCommand(name string, h func(ctx context.Context, m *gogram.Message, args string)) {
	name = strings.ToLower(strings.TrimPrefix(name, "/"))
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if n, a, ok := b.Command(m); ok && n == name {
			if b.scope != nil {
				m = b.scope(m, n)
			}
			if b.commandDisabled(ctx, m, n) {
				return
			}
			if b.Store != nil {
				b.Store.CountCommand(m.ChatID)
			}
			h(ctx, m, a)
		}
	})
}

// messageHome is the chat a message itself lives in, which differs from ChatID
// when the message has been scoped to act on another chat.
func messageHome(m *gogram.Message) int64 {
	if m.OriginChatID != 0 {
		return m.OriginChatID
	}
	return m.ChatID
}

// Command is Message.Command, except that a command addressed to another
// bot ("/warn@OtherBot") is not ours and returns ok=false.
func (b *Bot) Command(m *gogram.Message) (name, args string, ok bool) {
	name, args, ok = m.Command()
	if !ok {
		return
	}
	if !commandForUs(m.Text, b.Me().Username) {
		return "", "", false
	}
	return
}

// commandForUs reports whether the command in text is meant for the bot with
// this username: no @suffix, or a suffix that names it.
func commandForUs(text, username string) bool {
	first, _, _ := strings.Cut(strings.TrimPrefix(text, "/"), " ")
	_, target, has := strings.Cut(first, "@")
	return !has || strings.EqualFold(target, username)
}

// DisableableList is the set of commands /disable accepts, in the classic order
// lists them.
var DisableableList = []string{
	"adminlist", "antiflood", "antifloodtimer", "approval", "connect", "fedadmins",
	"fedinfo", "fedsubs", "filters", "flood", "floodtimer", "help", "id", "info",
	"kickme", "limits", "locks", "locktypes", "markdownhelp", "notes", "rules",
	"runs", "saved", "warnings", "warns",
}

// Disableable reports whether /disable accepts the command name.
func Disableable(name string) bool {
	for _, n := range DisableableList {
		if n == name {
			return true
		}
	}
	return false
}

// commandDisabled reports whether a disabled command must be ignored for the
// sender, and deletes the message when the chat asked for that.
func (b *Bot) commandDisabled(ctx context.Context, m *gogram.Message, name string) bool {
	if m.ChatID >= 0 || !Disableable(name) {
		return false
	}
	s := b.Store.Settings(m.ChatID)
	if !s.Disabled[name] {
		return false
	}
	if b.IsAdmin(ctx, m.ChatID, m.FromID) {
		return s.DisableAdmin
	}
	if s.DisableDel {
		b.DeleteMessages(ctx, messageHome(m), m.ID)
	}
	return true
}
