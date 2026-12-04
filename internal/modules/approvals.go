package modules

import (
	"context"
	"fmt"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

func registerApprovals(b *core.Bot) {
	b.OnCommand("approve", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if err := b.Store.Approve(m.ChatID, u.ID); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("%s has been approved in %s! They will now be ignored by automated admin actions like locks, blocklists, and antiflood.",
			mentionUser(u), esc(chatTitle(ctx, b, m.ChatID))), nil)
	}))
	b.OnCommand("unapprove", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		ok, err := b.Store.Unapprove(m.ChatID, u.ID)
		if err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, u.FirstName+" isn't approved yet!")
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("%s is no longer approved in %s.", mentionUser(u), esc(chatTitle(ctx, b, m.ChatID))), nil)
	}))
	b.OnCommand("approval", func(ctx context.Context, m *gogram.Message, args string) {
		var u *gogram.User
		if strings.TrimSpace(args) == "" && m.ReplyToMessageID == 0 {
			u, _ = b.GetUser(ctx, m.FromID)
			if u == nil {
				u = &gogram.User{ID: m.FromID}
			}
		} else {
			var err error
			u, err = targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
		}
		if !b.Store.IsApproved(m.ChatID, u.ID) && b.IsAdmin(ctx, m.ChatID, u.ID) {
			htmlReply(ctx, m, fmt.Sprintf("Looks like %s is approved by default. This is likely because they're admin, or the linked channel.", mentionUser(u)), nil)
			return
		}
		if b.Store.IsApproved(m.ChatID, u.ID) {
			htmlReply(ctx, m, fmt.Sprintf("%s is an approved user. Locks, antiflood, and blocklists won't apply to them.", mentionUser(u)), nil)
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("%s is not an approved user. They are affected by normal commands.", mentionUser(u)), nil)
	})
	b.OnCommand("approved", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		ids := b.Store.ApprovedUsers(m.ChatID)
		if len(ids) == 0 {
			m.Reply(ctx, "No users are approved in "+chatTitle(ctx, b, m.ChatID))
			return
		}
		var sb strings.Builder
		sb.WriteString("The following users are approved:")
		for _, id := range ids {
			name := ""
			if u, err := b.GetUser(ctx, id); err == nil && u != nil {
				name = u.FirstName
			}
			sb.WriteString(fmt.Sprintf("\n- <code>%d</code>: %s", id, esc(name)))
		}
		htmlReply(ctx, m, sb.String(), nil)
	}))
	confirmAll(b, "unapproveall", "Are you sure you would like to unapprove ALL users in %s? This action cannot be undone.",
		"Unapprove all users", "unapproveall",
		"Unapproved all users in chat. All users will now be affected by locks, blocklists, and antiflood.",
		"Unapproval of all approved users has been cancelled",
		func(ctx context.Context, chat int64) { b.Store.UnapproveAll(chat) })
}
