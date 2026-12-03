package core

import (
	"context"
	"strings"
	"sync"

	"github.com/shamilhabeebnelli/go-gram/gogram"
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

// OnCommand registers a "/name" handler that runs at most once per message.
func (b *Bot) OnCommand(name string, h func(ctx context.Context, m *gogram.Message, args string)) {
	name = strings.ToLower(strings.TrimPrefix(name, "/"))
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if n, a, ok := b.Command(m); ok && n == name {
			h(ctx, m, a)
		}
	})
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
