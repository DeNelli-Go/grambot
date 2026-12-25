package modules

// Silent and delete variants of ban, kick and mute:
// /dban /dkick /dmute act on the replied-to user and delete that message;
// /sban /skick /smute do the same job and delete the command, saying nothing.

import (
	"context"
	"fmt"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
)

type silentKind struct {
	name, verb string
	do         func(ctx context.Context, b *core.Bot, chat, user int64) error
	self       string
	admin      string
	fail       string
	ok         string // fmt with the user's first name
	extra      string // sent before ok, if any
}

func silentKinds() []silentKind {
	return []silentKind{
		{"ban", "ban", func(ctx context.Context, b *core.Bot, c, u int64) error { return b.Ban(ctx, c, u) },
			"I'm not gonna BAN myself, are you crazy?", "I really wish I could ban admins...",
			"Well damn, I can't ban that user.", "Another one bites the dust...!\nBanned %s.", ""},
		{"kick", "kick", func(ctx context.Context, b *core.Bot, c, u int64) error { return b.Kick(ctx, c, u) },
			"Yeahhh I'm not gonna do that", "I really wish I could kick admins...",
			"Well damn, I can't kick that user.", "I've kicked %s.", "Nice knowing you!"},
		{"mute", "mute", func(ctx context.Context, b *core.Bot, c, u int64) error { return b.Mute(ctx, c, u) },
			"I'm not muting myself!", "Afraid I can't stop an admin from talking!",
			"Well damn, I can't mute that user.", "Shhh... quiet now.\nMuted %s.", ""},
	}
}

func registerSilent(b *core.Bot) {
	for _, k := range silentKinds() {
		k := k
		b.OnCommand("d"+k.name, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			msgID, rest, ok := messageActionTarget(ctx, b, m, args)
			if !ok {
				m.Reply(ctx, fmt.Sprintf("Reply to a message, or give me the id of one, to delete it and %s the user.", k.verb))
				return
			}
			u, err := actionUser(ctx, b, m, msgID, rest)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			if u.ID == b.Me().ID {
				m.Reply(ctx, k.self)
				return
			}
			if b.IsAdmin(ctx, m.ChatID, u.ID) {
				m.Reply(ctx, k.admin)
				return
			}
			b.DeleteMessages(ctx, m.ChatID, msgID)
			if err := k.do(ctx, b, m.ChatID, u.ID); err != nil {
				m.Reply(ctx, k.fail)
				return
			}
			if k.extra != "" {
				m.Reply(ctx, k.extra)
			}
			m.Reply(ctx, fmt.Sprintf(k.ok, firstOf(u)))
		}))
		b.OnCommand("s"+k.name, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			u, err := targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			b.DeleteMessages(ctx, sayChat(m), m.ID)
			if u.ID == b.Me().ID || b.IsAdmin(ctx, m.ChatID, u.ID) {
				return
			}
			k.do(ctx, b, m.ChatID, u.ID)
		}))
	}
}
