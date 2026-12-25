// Package core wraps a go-gram client with the group-management helpers the
// bot's modules share: identity, admin checks and moderation actions.
package core

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/store"
)

// Config is everything a bot needs to come online.
type Config struct {
	APIID             int
	APIHash           string
	Token             string
	SessionFile       string
	SessionPassphrase string
	Store             *store.Store
	Owners            map[int64]bool
}

// Bot is the management bot.
type Bot struct {
	*gogram.Client
	Store  *store.Store
	Owners map[int64]bool
	me     *gogram.User

	admins  ttlCache[adminKey, bool]
	chats   ttlCache[string, *gogram.Chat]
	users   ttlCache[string, *gogram.User]
	scope   ScopeFunc
	cbScope CallbackScopeFunc
}

// New connects, logs the bot in and fetches its identity.
func New(cfg Config) (*Bot, error) {
	c := gogram.NewClient(gogram.Config{
		APIID:             cfg.APIID,
		APIHash:           cfg.APIHash,
		SessionFile:       cfg.SessionFile,
		SessionPassphrase: cfg.SessionPassphrase,
	})
	ctx := context.Background()
	if err := c.LoginBot(ctx, cfg.Token); err != nil {
		return nil, err
	}
	me, err := c.GetMe(ctx)
	if err != nil {
		return nil, err
	}
	return &Bot{Client: c, Store: cfg.Store, Owners: cfg.Owners, me: me}, nil
}

// Me is the bot's own user record.
func (b *Bot) Me() *gogram.User { return b.me }

// IsOwner reports whether a user is a configured bot owner.
func (b *Bot) IsOwner(id int64) bool { return b.Owners[id] }

// ResolveUser turns a command target into a user id: the sender of the
// replied-to message, or an @username / numeric id given as argument.
func (b *Bot) ResolveUser(ctx context.Context, m *gogram.Message, args string) (int64, error) {
	if m.ReplyToMessageID != 0 {
		if id, err := b.messageSender(ctx, m.ChatID, m.ReplyToMessageID); err == nil && id != 0 {
			return id, nil
		}
	}
	args = strings.TrimSpace(args)
	if i := strings.IndexAny(args, " \n"); i >= 0 {
		args = args[:i]
	}
	if args == "" {
		return 0, errors.New("reply to a message or give an @username or id")
	}
	if id, err := strconv.ParseInt(strings.TrimPrefix(args, "@"), 10, 64); err == nil {
		return id, nil
	}
	u, err := b.GetUser(ctx, args)
	if err != nil {
		return 0, err
	}
	return u.ID, nil
}

// messageSender finds the author of a message in a chat.
func (b *Bot) messageSender(ctx context.Context, chatID int64, msgID int) (int64, error) {
	v, err := b.Invoke(ctx, gogram.TL("messages.getMessages", "id", []any{gogram.TL("inputMessageID", "id", msgID)}))
	if err != nil {
		return 0, err
	}
	if id := senderFromMessages(v, chatID); id != 0 {
		return id, nil
	}
	return 0, errors.New("could not find the replied message's sender")
}

func senderFromMessages(v any, chatID int64) int64 {
	o, ok := v.(*gogram.Object)
	if !ok {
		return 0
	}
	msgs, _ := o.Get("messages").([]any)
	for _, m := range msgs {
		mo, ok := m.(*gogram.Object)
		if !ok {
			continue
		}
		fid := fromID(mo.Get("from_id"))
		if fid != 0 {
			return fid
		}
		if pid := peerID(mo.Get("peer_id")); pid != 0 && pid != chatID {
			return pid
		}
	}
	return 0
}

func fromID(v any) int64 {
	o, ok := v.(*gogram.Object)
	if !ok {
		return 0
	}
	return o.Int("user_id")
}

func peerID(v any) int64 {
	o, ok := v.(*gogram.Object)
	if !ok {
		return 0
	}
	switch o.Name {
	case "peerUser":
		return o.Int("user_id")
	case "peerChat":
		return -o.Int("chat_id")
	case "peerChannel":
		return -1_000_000_000_000 - o.Int("channel_id")
	}
	return 0
}

// isAdminLive asks Telegram whether a user is an admin (or creator) of a chat.
func (b *Bot) isAdminLive(ctx context.Context, chatID, userID int64) bool {
	if b.IsOwner(userID) {
		return true
	}
	admin, _ := b.roleLive(ctx, chatID, userID)
	return admin
}

// IsCreator reports whether a user created the chat (bot owners count).
func (b *Bot) IsCreator(ctx context.Context, chatID, userID int64) bool {
	if b.IsOwner(userID) {
		return true
	}
	_, creator := b.roleLive(ctx, chatID, userID)
	return creator
}

// roleLive asks Telegram for a user's role: admin (includes creator) and creator.
func (b *Bot) roleLive(ctx context.Context, chatID, userID int64) (admin, creator bool) {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return false, false
	}
	if ch.Raw.Name == "channel" {
		v, err := b.Invoke(ctx, gogram.TL("channels.getParticipant",
			"channel", inputChannel(ch.Raw), "participant", gogram.TL("inputPeerUser", "user_id", userID, "access_hash", 0)))
		if err != nil {
			// access hash may be required; resolve the user properly
			u, uerr := b.GetUser(ctx, userID)
			if uerr != nil || u.Raw == nil {
				return false, false
			}
			v, err = b.Invoke(ctx, gogram.TL("channels.getParticipant",
				"channel", inputChannel(ch.Raw),
				"participant", gogram.TL("inputPeerUser", "user_id", userID, "access_hash", u.Raw.Int("access_hash"))))
			if err != nil {
				return false, false
			}
		}
		p, ok := v.(*gogram.Object)
		if !ok {
			return false, false
		}
		part, _ := p.Get("participant").(*gogram.Object)
		if part == nil {
			return false, false
		}
		return strings.HasPrefix(part.Name, "channelParticipantAdmin") || part.Name == "channelParticipantCreator", part.Name == "channelParticipantCreator"
	}
	// basic group
	v, err := b.Invoke(ctx, gogram.TL("messages.getFullChat", "chat_id", -chatID))
	if err != nil {
		return false, false
	}
	full, ok := v.(*gogram.Object)
	if !ok {
		return false, false
	}
	fc, _ := full.Get("full_chat").(*gogram.Object)
	if fc == nil {
		return false, false
	}
	parts, _ := fc.Get("participants").(*gogram.Object)
	if parts == nil {
		return false, false
	}
	list, _ := parts.Get("participants").([]any)
	for _, p := range list {
		po, _ := p.(*gogram.Object)
		if po == nil {
			continue
		}
		if po.Int("user_id") == userID {
			return po.Name == "chatParticipantAdmin" || po.Name == "chatParticipantCreator", po.Name == "chatParticipantCreator"
		}
	}
	return false, false
}

// LatestMessageID returns the id of the newest message in a chat.
func (b *Bot) LatestMessageID(ctx context.Context, chatID int64) (int, error) {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch == nil || ch.Raw == nil {
		return 0, fmt.Errorf("cannot resolve chat %d", chatID)
	}
	peer := gogram.TL("inputPeerChat", "chat_id", -chatID)
	if ch.Raw.Name == "channel" {
		peer = inputChannel(ch.Raw)
	}
	v, err := b.Invoke(ctx, gogram.TL("messages.getHistory", "peer", peer,
		"offset_id", 0, "offset_date", 0, "add_offset", 0, "limit", 1,
		"max_id", 0, "min_id", 0, "hash", int64(0)))
	if err != nil {
		return 0, err
	}
	o, ok := v.(*gogram.Object)
	if !ok {
		return 0, fmt.Errorf("unexpected history reply")
	}
	for _, it := range o.List("messages") {
		if msg, ok := it.(*gogram.Object); ok && msg.Name == "message" {
			return int(msg.Int("id")), nil
		}
	}
	return 0, fmt.Errorf("chat %d has no messages", chatID)
}

func inputChannel(raw *gogram.Object) *gogram.Object {
	return gogram.TL("inputChannel", "channel_id", raw.Int("id"), "access_hash", raw.Int("access_hash"))
}

// Ban removes a user from a chat and deletes their recent messages.
func (b *Bot) Ban(ctx context.Context, chatID, userID int64) error {
	return b.editBanned(ctx, chatID, userID, true)
}

// Unban lifts a ban so the user can rejoin.
func (b *Bot) Unban(ctx context.Context, chatID, userID int64) error {
	return b.editBanned(ctx, chatID, userID, false)
}

// Kick removes a user but lets them rejoin.
func (b *Bot) Kick(ctx context.Context, chatID, userID int64) error {
	if err := b.editBanned(ctx, chatID, userID, true); err != nil {
		return err
	}
	return b.editBanned(ctx, chatID, userID, false)
}

// Mute stops a user from sending messages.
func (b *Bot) Mute(ctx context.Context, chatID, userID int64) error {
	return b.editBannedSend(ctx, chatID, userID, true)
}

// Unmute lets a muted user speak again.
func (b *Bot) Unmute(ctx context.Context, chatID, userID int64) error {
	return b.editBannedSend(ctx, chatID, userID, false)
}

func (b *Bot) editBanned(ctx context.Context, chatID, userID int64, banned bool) error {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return fmt.Errorf("cannot resolve chat: %w", err)
	}
	u, err := b.GetUser(ctx, userID)
	if err != nil || u.Raw == nil {
		return fmt.Errorf("cannot resolve user: %w", err)
	}
	rights := gogram.TL("chatBannedRights", "until_date", int32(0))
	if banned {
		rights = gogram.TL("chatBannedRights", "until_date", int32(0x7fffffff),
			"view_messages", true, "send_messages", true)
	}
	_, err = b.Invoke(ctx, gogram.TL("channels.editBanned",
		"channel", inputChannel(ch.Raw),
		"participant", gogram.TL("inputPeerUser", "user_id", userID, "access_hash", u.Raw.Int("access_hash")),
		"banned_rights", rights))
	return err
}

func (b *Bot) editBannedSend(ctx context.Context, chatID, userID int64, muted bool) error {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return fmt.Errorf("cannot resolve chat: %w", err)
	}
	u, err := b.GetUser(ctx, userID)
	if err != nil || u.Raw == nil {
		return fmt.Errorf("cannot resolve user: %w", err)
	}
	rights := gogram.TL("chatBannedRights", "until_date", int32(0))
	if muted {
		rights = gogram.TL("chatBannedRights", "until_date", int32(0x7fffffff), "send_messages", true)
	}
	_, err = b.Invoke(ctx, gogram.TL("channels.editBanned",
		"channel", inputChannel(ch.Raw),
		"participant", gogram.TL("inputPeerUser", "user_id", userID, "access_hash", u.Raw.Int("access_hash")),
		"banned_rights", rights))
	return err
}

// Promote makes a user an admin with the usual rights.
func (b *Bot) Promote(ctx context.Context, chatID, userID int64) error {
	return b.editAdmin(ctx, chatID, userID, true)
}

// Demote strips a user's admin rights.
func (b *Bot) Demote(ctx context.Context, chatID, userID int64) error {
	return b.editAdmin(ctx, chatID, userID, false)
}

func (b *Bot) editAdmin(ctx context.Context, chatID, userID int64, admin bool) error {
	b.admins.drop(adminKey{chatID, userID})
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return fmt.Errorf("cannot resolve chat: %w", err)
	}
	u, err := b.GetUser(ctx, userID)
	if err != nil || u.Raw == nil {
		return fmt.Errorf("cannot resolve user: %w", err)
	}
	rights := gogram.TL("chatAdminRights")
	if admin {
		rights = gogram.TL("chatAdminRights",
			"change_info", true, "delete_messages", true, "ban_users", true,
			"invite_users", true, "pin_messages", true, "manage_call", true)
	}
	_, err = b.Invoke(ctx, gogram.TL("channels.editAdmin",
		"channel", inputChannel(ch.Raw),
		"user_id", gogram.TL("inputUser", "user_id", userID, "access_hash", u.Raw.Int("access_hash")),
		"admin_rights", rights, "rank", ""))
	return err
}

// AdminList returns the usernames (or ids) of a chat's admins.
func (b *Bot) AdminList(ctx context.Context, chatID int64) ([]string, error) {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return nil, fmt.Errorf("cannot resolve chat: %w", err)
	}
	if ch.Raw.Name != "channel" {
		return nil, fmt.Errorf("admin list works in supergroups")
	}
	v, err := b.Invoke(ctx, gogram.TL("channels.getParticipants",
		"channel", inputChannel(ch.Raw),
		"filter", gogram.TL("channelParticipantsAdmins"),
		"offset", 0, "limit", 100, "hash", 0))
	if err != nil {
		return nil, err
	}
	o, ok := v.(*gogram.Object)
	if !ok {
		return nil, fmt.Errorf("unexpected answer")
	}
	users := map[int64]string{}
	for _, uo := range o.List("users") {
		if u, ok := uo.(*gogram.Object); ok {
			if u.Bool("bot") {
				continue // /adminlist lists people only
			}
			name := u.Str("username")
			if name == "" {
				name = fmt.Sprintf("%d", u.Int("id"))
			}
			users[u.Int("id")] = name
		}
	}
	var out []string
	for _, n := range users {
		out = append(out, n)
	}
	return out, nil
}

// AdminEntry is one chat admin: username (or id string) plus creator flag.
type AdminEntry struct {
	Name  string
	Owner bool
}

// AdminListDetailed lists the chat's admins with the owner marked.
func (b *Bot) AdminListDetailed(ctx context.Context, chatID int64) ([]AdminEntry, error) {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return nil, fmt.Errorf("cannot resolve chat: %w", err)
	}
	if ch.Raw.Name != "channel" {
		return nil, fmt.Errorf("admin list works in supergroups")
	}
	v, err := b.Invoke(ctx, gogram.TL("channels.getParticipants",
		"channel", inputChannel(ch.Raw),
		"filter", gogram.TL("channelParticipantsAdmins"),
		"offset", 0, "limit", 100, "hash", 0))
	if err != nil {
		return nil, err
	}
	o, ok := v.(*gogram.Object)
	if !ok {
		return nil, fmt.Errorf("unexpected answer")
	}
	names := map[int64]string{}
	for _, uo := range o.List("users") {
		if u, ok := uo.(*gogram.Object); ok {
			name := u.Str("username")
			if name == "" {
				name = fmt.Sprintf("%d", u.Int("id"))
			}
			if u.Bool("bot") {
				continue // list human admins only
			}
			names[u.Int("id")] = name
		}
	}
	seen := map[int64]bool{}
	var out []AdminEntry
	for _, po := range o.List("participants") {
		p, ok := po.(*gogram.Object)
		if !ok {
			continue
		}
		id := p.Int("user_id")
		name, ok := names[id]
		if !ok {
			continue
		}
		seen[id] = true
		out = append(out, AdminEntry{Name: name, Owner: p.Name == "channelParticipantCreator"})
	}
	for id, name := range names {
		if !seen[id] {
			out = append(out, AdminEntry{Name: name})
		}
	}
	return out, nil
}

// BanFor bans a user until a time (0 means forever).
func (b *Bot) BanFor(ctx context.Context, chatID, userID, until int64) error {
	return b.editBannedUntil(ctx, chatID, userID, until, true, true)
}

// MuteFor mutes a user until a time (0 means forever).
func (b *Bot) MuteFor(ctx context.Context, chatID, userID, until int64) error {
	return b.editBannedUntil(ctx, chatID, userID, until, false, true)
}

func (b *Bot) editBannedUntil(ctx context.Context, chatID, userID, until int64, view, send bool) error {
	ch, err := b.GetChat(ctx, chatID)
	if err != nil || ch.Raw == nil {
		return fmt.Errorf("cannot resolve chat: %w", err)
	}
	u, err := b.GetUser(ctx, userID)
	if err != nil || u.Raw == nil {
		return fmt.Errorf("cannot resolve user: %w", err)
	}
	if until == 0 {
		until = 0x7fffffff
	}
	rights := gogram.TL("chatBannedRights", "until_date", int32(until),
		"view_messages", view, "send_messages", send)
	_, err = b.Invoke(ctx, gogram.TL("channels.editBanned",
		"channel", inputChannel(ch.Raw),
		"participant", gogram.TL("inputPeerUser", "user_id", userID, "access_hash", u.Raw.Int("access_hash")),
		"banned_rights", rights))
	return err
}
