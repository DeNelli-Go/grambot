package core

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

// dropIf deletes every entry whose key matches.
func (c *ttlCache[K, V]) dropIf(f func(K) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.m {
		if f(k) {
			delete(c.m, k)
		}
	}
}

// ClearAdminCache drops the cached admin answers of one chat.
func (b *Bot) ClearAdminCache(chatID int64) {
	b.admins.dropIf(func(k adminKey) bool { return k.chat == chatID })
}

// ForumCall invokes a channels.* forum method against a supergroup, adding
// the channel argument. method is the TL name, for example
// "channels.editForumTopic"; args are alternating key, value pairs.
func (b *Bot) ForumCall(ctx context.Context, chatID int64, method string, args ...any) (any, error) {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch == nil || ch.Raw == nil {
		return nil, errors.New("cannot resolve chat")
	}
	if ch.Raw.Name != "channel" {
		return nil, errors.New("this chat is not a supergroup")
	}
	return b.Invoke(ctx, gogram.TL(method, append([]any{"channel", inputChannel(ch.Raw)}, args...)...))
}

// RandomID returns a random 64-bit id for requests that need one.
func RandomID() int64 {
	var buf [8]byte
	rand.Read(buf[:])
	return int64(binary.LittleEndian.Uint64(buf[:]))
}
