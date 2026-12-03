package core

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

// Every Telegram round trip from a hosted server costs a few hundred
// milliseconds, and a single command used to make several (admin check, chat
// title, user lookup). These short-lived caches keep repeat lookups local.
const (
	adminTTL = 30 * time.Second
	chatTTL  = 5 * time.Minute
	userTTL  = 10 * time.Minute
)

type ttlEntry[V any] struct {
	v   V
	exp time.Time
}

// ttlCache is a small mutex-guarded map whose entries expire.
type ttlCache[K comparable, V any] struct {
	mu  sync.Mutex
	m   map[K]ttlEntry[V]
	now func() time.Time
}

func (c *ttlCache[K, V]) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *ttlCache[K, V]) get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[k]
	if !ok || !c.clock().Before(e.exp) {
		delete(c.m, k)
		var zero V
		return zero, false
	}
	return e.v, true
}

func (c *ttlCache[K, V]) put(k K, v V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[K]ttlEntry[V]{}
	}
	if len(c.m) > 4096 { // never grow without bound
		c.m = map[K]ttlEntry[V]{}
	}
	c.m[k] = ttlEntry[V]{v: v, exp: c.clock().Add(ttl)}
}

func (c *ttlCache[K, V]) drop(k K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, k)
}

type adminKey struct{ chat, user int64 }

// IsAdmin reports whether a user is an admin (or creator) of a chat. Answers
// are cached for a short time so a command does not repeat the lookup.
func (b *Bot) IsAdmin(ctx context.Context, chatID, userID int64) bool {
	if b.IsOwner(userID) {
		return true
	}
	k := adminKey{chatID, userID}
	if v, ok := b.admins.get(k); ok {
		return v
	}
	v := b.isAdminLive(ctx, chatID, userID)
	b.admins.put(k, v, adminTTL)
	return v
}

// GetChat is gogram's GetChat with a short cache for repeat lookups.
func (b *Bot) GetChat(ctx context.Context, peer any) (*gogram.Chat, error) {
	k := fmt.Sprint(peer)
	if v, ok := b.chats.get(k); ok {
		return v, nil
	}
	ch, err := b.Client.GetChat(ctx, peer)
	if err == nil && ch != nil {
		b.chats.put(k, ch, chatTTL)
	}
	return ch, err
}

// GetUser is gogram's GetUser with a short cache for repeat lookups.
func (b *Bot) GetUser(ctx context.Context, peer any) (*gogram.User, error) {
	k := fmt.Sprint(peer)
	if v, ok := b.users.get(k); ok {
		return v, nil
	}
	u, err := b.Client.GetUser(ctx, peer)
	if err == nil && u != nil {
		b.users.put(k, u, userTTL)
	}
	return u, err
}
