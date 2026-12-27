package modules

// Owner activity log: every user who interacts with the bot, and every chat
// the bot is added to, is recorded as one entry in a private channel only the
// bot owner controls. Only an owner can point the log at a channel, and only
// from a private chat, because channel posts carry no authenticated sender.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
)

// ownerLogEntry formats one log entry. Message text is never included. link is
// the chat's link line, empty when the entry has none.
func ownerLogEntry(event string, u *gogram.User, userID, chatID int64, chat *gogram.Chat, link string) string {
	name, uname := "unknown", "none"
	if u != nil {
		name = strings.TrimSpace(u.FirstName + " " + u.LastName)
		if name == "" {
			name = "unknown"
		}
		if u.Username != "" {
			uname = "@" + u.Username
		}
	}
	var sb strings.Builder
	sb.WriteString(event + "\n")
	fmt.Fprintf(&sb, "User ID: %d\nName: %s\nUsername: %s\nChat ID: %d", userID, name, uname, chatID)
	if chat != nil {
		if chat.Title != "" {
			fmt.Fprintf(&sb, "\nChat: %s", chat.Title)
		}
		if chat.Username != "" {
			fmt.Fprintf(&sb, "\nChat username: @%s", chat.Username)
		}
		if chat.MembersCount > 0 {
			fmt.Fprintf(&sb, "\nMembers: %d", chat.MembersCount)
		}
	}
	if link != "" {
		sb.WriteString("\n" + link)
	}
	return sb.String()
}

// parseOwnerLogTarget reads the channel id given to /setownerlog.
func parseOwnerLogTarget(args string) (int64, bool) {
	f := strings.Fields(args)
	if len(f) != 1 {
		return 0, false
	}
	id, err := strconv.ParseInt(f[0], 10, 64)
	if err != nil || id >= 0 {
		return 0, false
	}
	return id, true
}

func ownerLogFirstSeenEvent(chatID int64) (string, bool) {
	// The owner log records bot starts in PM, not the people who join groups
	// the bot is in. Chat and supergroup IDs are negative.
	if chatID <= 0 {
		return "", false
	}
	return "New user in private chat", true
}

func registerOwnerLog(b *core.Bot) {
	promo := newPromotionWatcher()
	post := func(ctx context.Context, event string, userID, chatID int64, withLink bool) {
		ch := b.Store.OwnerLog()
		if ch == 0 {
			return
		}
		u, _ := b.GetUser(ctx, userID)
		var chat *gogram.Chat
		if chatID < 0 {
			chat, _ = b.GetChat(ctx, chatID)
		}
		link := ""
		if withLink {
			link = chatLinkLine(ctx, chatID, chat)
			if needsPromotionWatch(link) {
				title := ""
				if chat != nil {
					title = chat.Title
				}
				promo.watch(chatID, title, time.Now())
			}
		}
		sendOwnerLog(ctx, b, ch, ownerLogEntry(event, u, userID, chatID, chat, link))
	}

	ownerOnly := func(h func(ctx context.Context, m *gogram.Message, args string)) func(ctx context.Context, m *gogram.Message, args string) {
		return func(ctx context.Context, m *gogram.Message, args string) {
			// Silent for everyone else, and only in private chat.
			if m.ChatID <= 0 || m.FromID == 0 || !b.IsOwner(m.FromID) || m.ChatID != m.FromID {
				return
			}
			h(ctx, m, args)
		}
	}

	b.OnCommand("setownerlog", ownerOnly(func(ctx context.Context, m *gogram.Message, args string) {
		ch, ok := parseOwnerLogTarget(args)
		if !ok {
			m.Reply(ctx, "Usage: /setownerlog <channel id>. The id looks like -100123456789; add me to the channel as an admin with permission to post first.")
			return
		}
		if _, err := b.SendMessage(ctx, ch, "This channel is now the owner activity log. New users and chats will be logged here.", gogram.Silent()); err != nil {
			m.Reply(ctx, "I couldn't post in that channel. Make sure I'm an admin there with permission to post messages.")
			return
		}
		if err := b.Store.SetOwnerLog(ch); err != nil {
			m.Reply(ctx, "Couldn't save that: "+err.Error())
			return
		}
		m.Reply(ctx, "Done. The owner activity log is now "+strconv.FormatInt(ch, 10)+".")
	}))
	b.OnCommand("unsetownerlog", ownerOnly(func(ctx context.Context, m *gogram.Message, _ string) {
		_ = b.Store.SetOwnerLog(0)
		m.Reply(ctx, "Owner activity log unset.")
	}))
	b.OnCommand("ownerlog", ownerOnly(func(ctx context.Context, m *gogram.Message, _ string) {
		if ch := b.Store.OwnerLog(); ch != 0 {
			m.Reply(ctx, "The owner activity log is "+strconv.FormatInt(ch, 10)+".")
			return
		}
		m.Reply(ctx, "No owner activity log is set.")
	}))
	b.OnCommand("ownerstats", ownerOnly(func(ctx context.Context, m *gogram.Message, _ string) {
		users, chats, today, top := b.Store.OwnerUsage()
		var sb strings.Builder
		fmt.Fprintf(&sb, "Users: %d\nChats: %d\nCommands today: %d", users, chats, today)
		if len(top) > 0 {
			sb.WriteString("\nTop chats:")
			for i, t := range top {
				title := ""
				if ch, err := b.GetChat(ctx, t.Chat); err == nil && ch != nil {
					title = ch.Title
				}
				if title == "" {
					title = strconv.FormatInt(t.Chat, 10)
				}
				fmt.Fprintf(&sb, "\n%d. %s: %d", i+1, title, t.Count)
			}
		}
		m.Reply(ctx, sb.String())
	}))

	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Post || m.FromID == 0 || b.Store.OwnerLog() == 0 {
			return
		}
		me := strconv.FormatInt(b.Me().ID, 10)
		if m.Service {
			for _, id := range m.ActionUsers {
				if fmt.Sprint(id) == me {
					if m.Action == "messageActionChatDeleteUser" {
						post(ctx, "Bot removed from a chat", m.FromID, m.ChatID, false)
					} else {
						post(ctx, "Bot added to a chat", m.FromID, m.ChatID, true)
						b.Store.FirstSeen(m.FromID, m.ChatID)
					}
					return
				}
			}
			return
		}
		if m.FromID == b.Me().ID || b.IsOwner(m.FromID) {
			return
		}
		event, ok := ownerLogFirstSeenEvent(m.ChatID)
		if !ok {
			return
		}
		if b.Store.FirstSeen(m.FromID, m.ChatID) {
			post(ctx, event, m.FromID, m.ChatID, false)
		}
	})

	go watchOwnerChannels(b)
	go promo.run(b)
}

// sendOwnerLog posts one owner-log entry. It goes through the Bot API because
// the log lives in a private channel: a fresh MTProto session has no access
// hash for that channel yet, and the MTProto send fails with "no access hash
// for channel ... yet" until something arrives from it. The Bot API needs only
// the chat id. MTProto is the fallback when the Bot API cannot be reached.
// botAPIBase is the Bot API root. A test points it at its own server.
var botAPIBase = "https://api.telegram.org"

func sendOwnerLog(ctx context.Context, b *core.Bot, chatID int64, text string) error {
	if err := botAPISend(ctx, chatID, text); err != nil {
		logf("owner log: bot api send %d: %v", chatID, err)
		if _, mErr := b.SendMessage(ctx, chatID, text, gogram.Silent()); mErr != nil {
			logf("owner log: mtproto send %d: %v", chatID, mErr)
			return mErr
		}
		logf("owner log: entry posted via mtproto: %s", entryHeadline(text))
		return nil
	}
	logf("owner log: entry posted: %s", entryHeadline(text))
	return nil
}

// entryHeadline is the first line of an owner-log entry, which is the event
// itself, so the bot log says what was posted.
func entryHeadline(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		return text[:i]
	}
	return text
}

// botAPISend posts a message with the Bot API sendMessage method.
func botAPISend(ctx context.Context, chatID int64, text string) error {
	token := os.Getenv("GRAMBOT_BOT_TOKEN")
	if token == "" {
		return errors.New("no bot token in the environment")
	}
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	form.Set("text", text)
	form.Set("disable_notification", "true")
	req, err := http.NewRequestWithContext(ctx, "POST",
		botAPIBase+"/bot"+token+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bot api %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

// botAPISendHTML posts HTML text with the Bot API sendMessage method, for the
// cases where an MTProto send needs an access hash the bot does not have yet.
func botAPISendHTML(ctx context.Context, chatID int64, html string) error {
	token := os.Getenv("GRAMBOT_BOT_TOKEN")
	if token == "" {
		return errors.New("no bot token in the environment")
	}
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	form.Set("text", html)
	form.Set("parse_mode", "HTML")
	form.Set("disable_notification", "true")
	req, err := http.NewRequestWithContext(ctx, "POST",
		botAPIBase+"/bot"+token+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bot api %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

// chatLinkLine is the link line of an owner-log entry about a chat. A chat
// with a public username gets its t.me link. A private chat gets a new invite
// link, which needs Clara to be an admin there; without that right the line
// says so instead of the entry failing. Existing invite links are never
// revoked or replaced: createChatInviteLink adds a link and leaves the others
// alone.
func chatLinkLine(ctx context.Context, chatID int64, chat *gogram.Chat) string {
	if chat != nil && chat.Username != "" {
		return "Link: https://t.me/" + chat.Username
	}
	if chat != nil && chat.Type == gogram.ChatGroup {
		return "Link: none - this is a basic group, not a supergroup"
	}
	// Clara is often promoted to admin a moment after she joins, so a rights
	// refusal is retried for a short while before the entry gives up on a
	// link. Nothing is created by a failed attempt, so retrying is safe.
	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), inviteLinkWindow)
	defer cancel()
	var err error
	for try := 0; try < inviteLinkTries; try++ {
		if try > 0 {
			select {
			case <-lctx.Done():
				return "Link: none - " + inviteLinkProblem(err)
			case <-time.After(inviteLinkWait):
			}
		}
		var link string
		link, err = botAPICreateInviteLink(lctx, chatID)
		if err == nil {
			return "Invite link: " + link
		}
		if !notAdminError(err) {
			return "Link: none - " + inviteLinkProblem(err)
		}
	}
	return "Link: none - " + inviteLinkProblem(err)
}

// inviteLinkTries and inviteLinkWait bound the wait for a promotion that
// lands just after the bot joins. inviteLinkWindow caps the whole wait.
var (
	inviteLinkTries = 4
	inviteLinkWait  = 5 * time.Second
)

const inviteLinkWindow = 40 * time.Second

// notAdminError reports whether a Bot API failure is the missing admin right
// that a promotion may still fix.
func notAdminError(err error) bool {
	s := err.Error()
	return strings.Contains(s, "not enough rights") ||
		strings.Contains(s, "CHAT_ADMIN_REQUIRED") ||
		strings.Contains(s, "administrator")
}

// inviteLinkProblem says, in plain words, why a chat got no invite link.
// Raw Telegram errors are never shown in the log.
func inviteLinkProblem(err error) string {
	s := err.Error()
	switch {
	case notAdminError(err):
		return "Clara is not an admin here, so she cannot make an invite link"
	case strings.Contains(s, "not a member"),
		strings.Contains(s, "chat not found"),
		strings.Contains(s, "PEER_ID_INVALID"):
		return "Clara is not a member here"
	case strings.Contains(s, "supergroup"):
		return "this is a basic group, not a supergroup"
	}
	return "Telegram did not give an invite link"
}

// botAPICreateInviteLink makes one new invite link for a chat through the Bot
// API. The links that already exist are left as they are.
func botAPICreateInviteLink(ctx context.Context, chatID int64) (string, error) {
	token := os.Getenv("GRAMBOT_BOT_TOKEN")
	if token == "" {
		return "", errors.New("no bot token in the environment")
	}
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	req, err := http.NewRequestWithContext(ctx, "POST",
		botAPIBase+"/bot"+token+"/createChatInviteLink", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			InviteLink string `json:"invite_link"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", errors.New("bot api: unreadable answer")
	}
	if !out.OK {
		if out.Description == "" {
			out.Description = resp.Status
		}
		return "", errors.New(out.Description)
	}
	if out.Result.InviteLink == "" {
		return "", errors.New("bot api: no invite link in the answer")
	}
	return out.Result.InviteLink, nil
}

// ownerScanEvery is how often the bot re-reads its own channel list. Telegram
// sends no update when a bot is added to a channel, so this is the only way to
// learn about it.
const ownerScanEvery = 2 * time.Minute

// ownerChannelEntry formats a channel add or removal for the owner log.
// Message text is never included.
func ownerChannelEntry(event string, chatID int64, chat *gogram.Chat, link string) string {
	var sb strings.Builder
	sb.WriteString(event)
	fmt.Fprintf(&sb, "\nChat ID: %d", chatID)
	if chat != nil {
		if chat.Title != "" {
			fmt.Fprintf(&sb, "\nChat: %s", chat.Title)
		}
		if chat.Username != "" {
			fmt.Fprintf(&sb, "\nChat username: @%s", chat.Username)
		}
		if chat.MembersCount > 0 {
			fmt.Fprintf(&sb, "\nMembers: %d", chat.MembersCount)
		}
	}
	if link != "" {
		sb.WriteString("\n" + link)
	}
	return sb.String()
}

// ownerChannelChanges reports the channels that appeared since the last scan
// and the ones that are gone. Added keeps the order of chats.
func ownerChannelChanges(chats []*gogram.Chat, known map[int64]bool) (added []*gogram.Chat, removed []int64) {
	cur := make(map[int64]bool, len(chats))
	for _, c := range chats {
		cur[c.ID] = true
		if !known[c.ID] {
			added = append(added, c)
		}
	}
	for id := range known {
		if !cur[id] {
			removed = append(removed, id)
		}
	}
	sort.Slice(removed, func(i, j int) bool { return removed[i] < removed[j] })
	return added, removed
}

// watchOwnerChannels logs the channels Clara is added to or removed from.
func watchOwnerChannels(b *core.Bot) {
	t := time.NewTicker(ownerScanEvery)
	defer t.Stop()
	for range t.C {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		stop := scanOwnerChannels(ctx, b)
		cancel()
		if stop {
			return
		}
	}
}

// scanOwnerChannels compares the channels the bot is in with the ones the log
// already knows, and posts one entry per change.
func scanOwnerChannels(ctx context.Context, b *core.Bot) (stop bool) {
	ch := b.Store.OwnerLog()
	if ch == 0 {
		return false
	}
	chats, complete, err := b.ChannelDialogs(ctx)
	if err != nil {
		// Telegram does not let a bot account list its own chats, so the scan
		// can never work here. Say so once and stop asking.
		if strings.Contains(err.Error(), "BOT_METHOD_INVALID") {
			logf("owner log: channel adds cannot be watched: a bot account cannot list its chats")
			return true
		}
		logf("owner log: channel scan: %v", err)
		return false
	}
	if !complete {
		// A complete list is what a removal check needs; a paged answer would
		// report every channel past the first page as removed.
		logf("owner log: channel scan: dialog list not complete, skipping")
		return false
	}
	cur := make(map[int64]bool, len(chats))
	for _, c := range chats {
		cur[c.ID] = true
	}
	known := b.Store.OwnerChans()
	if len(known) == 0 {
		// First scan only records what is already there, so channels Clara was
		// in before this existed are not reported as new.
		if err := b.Store.SetOwnerChans(cur); err != nil {
			logf("owner log: save channels: %v", err)
		}
		logf("owner log: watching %d channels", len(cur))
		return false
	}
	added, removed := ownerChannelChanges(chats, known)
	for _, c := range added {
		if err := sendOwnerLog(ctx, b, ch, ownerChannelEntry("Bot added to a channel", c.ID, c, chatLinkLine(ctx, c.ID, c))); err != nil {
			continue
		}
		logf("owner log: bot added to channel %d", c.ID)
	}
	for _, id := range removed {
		if err := sendOwnerLog(ctx, b, ch, ownerChannelEntry("Bot removed from a channel", id, nil, "")); err != nil {
			continue
		}
		logf("owner log: bot removed from channel %d", id)
	}
	if len(added) > 0 || len(removed) > 0 {
		if err := b.Store.SetOwnerChans(cur); err != nil {
			logf("owner log: save channels: %v", err)
		}
	}
	return false
}
