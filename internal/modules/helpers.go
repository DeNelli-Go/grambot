package modules

import (
	"context"
	"fmt"
	"html"
	"log"
	"strconv"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// logf logs a bot event.
func logf(format string, args ...any) { log.Printf(format, args...) }

// esc escapes text for HTML parse mode.
func esc(s string) string { return html.EscapeString(s) }

// mention builds a tg:// mention link, like Rose's mention_html.
func mention(id int64, name string) string {
	if name == "" {
		name = strconv.FormatInt(id, 10)
	}
	return `<a href="tg://user?id=` + strconv.FormatInt(id, 10) + `">` + esc(name) + `</a>`
}

// mentionUser mentions a resolved user record.
func mentionUser(u *gogram.User) string { return mention(u.ID, u.FirstName) }

// targetUser resolves a command target (reply / @username / id) to a user
// record. When the full record cannot be fetched the bare id is returned.
func targetUser(ctx context.Context, b *core.Bot, m *gogram.Message, args string) (*gogram.User, error) {
	id, err := b.ResolveUser(ctx, m, args)
	if err != nil {
		return nil, err
	}
	u, err := b.GetUser(ctx, id)
	if err != nil || u == nil {
		return &gogram.User{ID: id}, nil
	}
	return u, nil
}

// fillPlaceholders expands Rose-style {first} {last} {fullname} {username}
// {id} {mention} {chatname} tags in a greeting text.
func fillPlaceholders(text string, u *gogram.User, chatName string) string {
	full := strings.TrimSpace(u.FirstName + " " + u.LastName)
	r := strings.NewReplacer(
		"{first}", u.FirstName,
		"{last}", u.LastName,
		"{fullname}", full,
		"{username}", u.Username,
		"{id}", strconv.FormatInt(u.ID, 10),
		"{mention}", "tg://user?id="+strconv.FormatInt(u.ID, 10),
		"{chatname}", chatName,
	)
	return r.Replace(text)
}

// firstName fetches a user's first name; empty when the lookup fails.
func firstName(ctx context.Context, b *core.Bot, id int64) string {
	u, err := b.GetUser(ctx, id)
	if err != nil || u == nil {
		return ""
	}
	return u.FirstName
}

// firstOf returns a user's first name, falling back to the numeric id.
func firstOf(u *gogram.User) string {
	if u.FirstName != "" {
		return u.FirstName
	}
	return strconv.FormatInt(u.ID, 10)
}

// chatTitle fetches a chat's title; empty in PM or on failure.
func chatTitle(ctx context.Context, b *core.Bot, chatID int64) string {
	if chatID > 0 {
		return ""
	}
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch == nil {
		return ""
	}
	return ch.Title
}

// noTargetText picks between Rose's two "can't find the user" replies:
// nothing given at all, or a target that could not be resolved.
func noTargetText(m *gogram.Message, args string) string {
	if strings.TrimSpace(args) == "" && m.ReplyToMessageID == 0 {
		return "I don't know who you're talking about, you're going to need to specify a user...!"
	}
	return "Looks like I don't have control over that user, or the ID isn't a valid one. If you reply to one of their messages, I'll be able to interact with them."
}

// htmlReply sends an HTML-formatted reply, optionally with an inline keyboard.
func htmlReply(ctx context.Context, m *gogram.Message, text string, kb *gogram.InlineKeyboard) {
	opts := []gogram.SendOption{gogram.Parse("html")}
	if kb != nil {
		opts = append(opts, gogram.Markup(kb.Object()))
	}
	if _, err := m.Reply(ctx, text, opts...); err != nil {
		logf("reply to %d failed: %v", m.ChatID, err)
	}
}

// scopedChat resolves which chat a data command acts on: in PM, the user's
// connected chat when one exists; otherwise the chat the command ran in.
func scopedChat(b *core.Bot, m *gogram.Message) int64 {
	if m.ChatID > 0 {
		if c, ok := b.Store.Connection(m.FromID); ok {
			return c
		}
	}
	return m.ChatID
}

// needScopedAdmin runs h only when the sender is an admin of the scoped chat
// (the connected chat when the command runs in PM).
func needScopedAdmin(b *core.Bot, h func(ctx context.Context, m *gogram.Message, args string)) func(context.Context, *gogram.Message, string) {
	return func(ctx context.Context, m *gogram.Message, args string) {
		chatID := scopedChat(b, m)
		if chatID > 0 {
			m.Reply(ctx, "This command works in groups, or in PM while connected to a chat.")
			return
		}
		if !b.IsAdmin(ctx, chatID, m.FromID) {
			if !b.Store.Settings(chatID).AdminErrorOff {
				m.Reply(ctx, "You need to be an admin to do that.")
			}
			return
		}
		h(ctx, m, args)
	}
}

// parseConnPayload extracts the chat id from a "connect_<id>" deep-link payload.
func parseConnPayload(args string) (int64, bool) {
	p, ok := strings.CutPrefix(strings.TrimSpace(args), "connect_")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(p, 10, 64)
	if err != nil || id >= 0 {
		return 0, false
	}
	return id, true
}

// parseChatRef parses a chat id given to /connect. Group ids are negative.
func parseChatRef(s string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0, err
	}
	if id >= 0 {
		return 0, fmt.Errorf("not a group id")
	}
	return id, nil
}

// htmlReplyNoPreview is htmlReply without a link preview card.
func htmlReplyNoPreview(ctx context.Context, m *gogram.Message, text string, kb *gogram.InlineKeyboard) {
	opts := []gogram.SendOption{gogram.Parse("html"), gogram.DisablePreview()}
	if kb != nil {
		opts = append(opts, gogram.Markup(kb.Object()))
	}
	if _, err := m.Reply(ctx, text, opts...); err != nil {
		logf("reply to %d failed: %v", m.ChatID, err)
	}
}
