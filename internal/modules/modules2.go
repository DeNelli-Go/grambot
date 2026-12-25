package modules

// Stage 2 modules: custom filters, admin promotion, purge, AFK, user info
// and report-to-admins.

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

func registerFilters(b *core.Bot) {
	registerStopAll(b)
	b.OnCommand("filter", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		names, text := parseFilterArgs(args)
		if len(names) == 0 {
			m.Reply(ctx, "You need to give the filter a name!")
			return
		}
		rawName := ""
		if m.Raw != nil {
			rawName = m.Raw.Name
		}
		log.Printf("filter add: chat=%d msg=%d reply=%d media=%q update=%s", scopedChat(b, m), m.ID, m.ReplyToMessageID, m.MediaType, rawName)
		caption, md, err := filterContent(ctx, b, m, text)
		if err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		if caption == "" && md == nil {
			m.Reply(ctx, "You didn't specify what to reply with!")
			return
		}
		chat := scopedChat(b, m)
		// A reply that is nothing but buttons renders to an empty message, so
		// the filter would be saved and then never send anything. Rose refuses
		// it instead, and so do we.
		if md == nil && buttonOnlyReply(caption, fillFor(ctx, b, m.FromID, chat)) {
			m.Reply(ctx, buttonOnlyText)
			return
		}
		for _, word := range names {
			if md != nil {
				err = b.Store.SetFilterMedia(chat, word, caption, *md)
			} else {
				err = b.Store.SetFilter(chat, word, caption)
			}
			if err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
		}
		list := "- " + strings.Join(names, "\n- ")
		m.Reply(ctx, fmt.Sprintf("Saved %d filters in %s:\n%s\n\nHere is how it will reply:", len(names), chatTitle(ctx, b, chat), list))
		// Answer with the reply itself, the way Rose does, so the admin sees
		// at once that the filter works.
		for _, word := range names {
			previewFilter(ctx, b, m, chat, word)
		}
	}))
	b.OnCommand("stop", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		stops, _ := parseFilterArgs(args)
		if len(stops) == 0 {
			m.Reply(ctx, "Not enough arguments provided.")
			return
		}
		name := stops[0]
		ok, err := b.Store.DeleteFilter(scopedChat(b, m), name)
		if err != nil {
			m.Reply(ctx, "Could not remove: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, fmt.Sprintf("Looks like the following filters don't exist in %s:\n- %s", chatTitle(ctx, b, scopedChat(b, m)), name))
			return
		}
		m.Reply(ctx, fmt.Sprintf("Filter '%s' has been stopped!", name))
	}))
	b.OnCommand("filters", func(ctx context.Context, m *gogram.Message, _ string) {
		names := b.Store.FilterNames(scopedChat(b, m))
		if len(names) == 0 {
			m.Reply(ctx, fmt.Sprintf("No filters in %s!", chatTitle(ctx, b, scopedChat(b, m))))
			return
		}
		sort.Strings(names)
		var sb strings.Builder
		sb.WriteString("List of filters in " + chatTitle(ctx, b, scopedChat(b, m)) + ":")
		for _, w := range names {
			sb.WriteString("\n - " + w)
		}
		m.Reply(ctx, sb.String())
	})
	// Answer messages that contain a filter word. This also fires on
	// text that starts with "/", even next to a command the bot handles.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service {
			return
		}
		names := b.Store.FilterNames(m.ChatID)
		if len(names) == 0 {
			return
		}
		w, ok := findFilter(names, m.Text)
		if !ok {
			return
		}
		r, _ := b.Store.Filter(m.ChatID, w)
		// {user} lets only users trigger a filter, {admin} only admins.
		if strings.Contains(r, "{user}") && b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		if strings.Contains(r, "{admin}") && !b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		var mdp *store.Media
		if md, has := b.Store.FilterMedia(m.ChatID, w); has {
			mdp = &md
		}
		fillUser, replyTo := m.FromID, 0
		if strings.Contains(r, "{replytag}") && m.ReplyToMessageID != 0 {
			// {replytag}: answer the user that was replied to, if any.
			if rm, err := b.GetReplyTarget(ctx, m.ChatID, m.ID); err == nil && rm.FromID != 0 {
				fillUser, replyTo = rm.FromID, m.ReplyToMessageID
			}
		}
		if err := replyFmtTo(ctx, b, m, r, mdp, m.ChatID, fillUser, replyTo); err != nil {
			log.Printf("filter %q reply failed: %v", w, err)
		}
	})
}

func registerAdmin(b *core.Bot) {
	b.OnCommand("promote", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if err := b.Promote(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Promote failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Promoted %d.", id))
	}))
	b.OnCommand("demote", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		id, err := b.ResolveUser(ctx, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if err := b.Demote(ctx, m.ChatID, id); err != nil {
			m.Reply(ctx, "Demote failed: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Demoted %d.", id))
	}))
	b.OnCommand("adminlist", func(ctx context.Context, m *gogram.Message, _ string) {
		admins, err := b.AdminListDetailed(ctx, m.ChatID)
		if err != nil {
			m.Reply(ctx, "Could not list admins: "+err.Error())
			return
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "Admins in %s:\n", chatTitle(ctx, b, m.ChatID))
		for _, a := range admins {
			sb.WriteString("- @" + a.Name)
			if a.Owner {
				sb.WriteString(", owner")
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\nNote: These are up-to-date values")
		m.Reply(ctx, sb.String())
	})
}

func registerAFK(b *core.Bot) {
	b.OnCommand("afk", func(ctx context.Context, m *gogram.Message, args string) {
		reason := strings.TrimSpace(args)
		if err := b.Store.SetAFK(m.ChatID, m.FromID, reason, time.Now().Unix()); err != nil {
			m.Reply(ctx, "Could not set AFK: "+err.Error())
			return
		}
		name := firstName(ctx, b, m.FromID)
		if name == "" {
			name = "You"
		}
		m.Reply(ctx, fmt.Sprintf("%s is now AFK!", name))
	})
	// Clear AFK when a marked user speaks; "brb" sets AFK; answer mentions of AFK users.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service {
			return
		}
		if cmd, _, ok := m.Command(); ok && cmd == "afk" {
			return // the /afk command handler sets the status
		}
		lower := strings.ToLower(m.Text)
		if lower == "brb" || strings.HasPrefix(lower, "brb ") {
			reason := strings.TrimSpace(m.Text[3:])
			if err := b.Store.SetAFK(m.ChatID, m.FromID, reason, time.Now().Unix()); err == nil {
				name := firstName(ctx, b, m.FromID)
				if name == "" {
					name = "You"
				}
				m.Reply(ctx, fmt.Sprintf("%s is now AFK!", name))
			}
			return
		}
		if _, ok := b.Store.AFK(m.ChatID, m.FromID); ok {
			b.Store.ClearAFK(m.ChatID, m.FromID)
			name := firstName(ctx, b, m.FromID)
			if name == "" {
				name = "You"
			}
			m.Reply(ctx, fmt.Sprintf("%s is no longer AFK!", name), gogram.Silent())
			return
		}
		for _, e := range m.Entities {
			if e.Type != "mention" {
				continue
			}
			un := mentionText(m, e)
			if id, err := b.ResolveUser(ctx, m, "@"+un); err == nil {
				if a, ok := b.Store.AFK(m.ChatID, id); ok {
					name := firstName(ctx, b, id)
					if name == "" {
						name = un
					}
					if a.Reason == "" {
						m.Reply(ctx, fmt.Sprintf("%s is AFK!", name), gogram.Silent())
					} else {
						m.Reply(ctx, fmt.Sprintf("%s is AFK! says its because of:\n%s", name, a.Reason), gogram.Silent())
					}
				}
			}
		}
	})
}

func mentionText(m *gogram.Message, e gogram.MessageEntity) string {
	r := []rune(m.Text)
	if e.Offset+e.Length > len(r) {
		return ""
	}
	return strings.TrimPrefix(string(r[e.Offset:e.Offset+e.Length]), "@")
}

func since(ts int64) string {
	d := time.Since(time.Unix(ts, 0)).Round(time.Minute)
	if d < time.Hour {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	}
	return fmt.Sprintf("%d hours", int(d.Hours()))
}

// userInfoText is the "User info" block.
func userInfoText(ctx context.Context, b *core.Bot, m *gogram.Message, u *gogram.User) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "<b>User info</b>:\n<b>ID</b>: <code>%d</code>\n<b>First Name</b>: %s", u.ID, esc(u.FirstName))
	if u.LastName != "" {
		fmt.Fprintf(&sb, "\n<b>Last Name</b>: %s", esc(u.LastName))
	}
	if u.Username != "" {
		fmt.Fprintf(&sb, "\n<b>Username</b>: <a href=\"https://t.me/%s\">@%s</a>", esc(u.Username), esc(u.Username))
	}
	fmt.Fprintf(&sb, "\n<b>User link</b>: <a href=\"tg://user?id=%d\">link</a>", u.ID)
	if m.ChatID < 0 {
		status := "member"
		if b.IsCreator(ctx, m.ChatID, u.ID) {
			status = "creator" // NOT CAPTURED
		} else if b.IsAdmin(ctx, m.ChatID, u.ID) {
			status = "admin"
		}
		fmt.Fprintf(&sb, "\n<b>Status</b>: <code>%s</code>", status)
	}
	return sb.String()
}

const noSuchUserText = "Could not find a user by this name; are you sure I have seen them before?"

func registerUserInfo(b *core.Bot) {
	b.OnCommand("info", func(ctx context.Context, m *gogram.Message, args string) {
		id := m.FromID
		if strings.TrimSpace(args) != "" || m.ReplyToMessageID != 0 {
			rid, err := b.ResolveUser(ctx, m, args)
			if err != nil {
				m.Reply(ctx, noSuchUserText)
				return
			}
			id = rid
		}
		u, err := b.GetUser(ctx, id)
		if err != nil || u == nil {
			m.Reply(ctx, noSuchUserText)
			return
		}
		htmlReply(ctx, m, userInfoText(ctx, b, m, u), nil)
	})
	b.OnCommand("id", func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) != "" || m.ReplyToMessageID != 0 {
			rid, err := b.ResolveUser(ctx, m, args)
			if err != nil {
				m.Reply(ctx, noSuchUserText)
				return
			}
			if u, uerr := b.GetUser(ctx, rid); uerr == nil && u != nil {
				htmlReply(ctx, m, fmt.Sprintf("User %s's ID is <code>%d</code>.", esc(firstName(ctx, b, rid)), rid), nil)
				return
			}
			m.Reply(ctx, noSuchUserText)
			return
		}
		if m.ChatID > 0 {
			htmlReply(ctx, m, fmt.Sprintf("Your id is <code>%d</code>.", m.FromID), nil)
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("This chat's ID is: <code>%d</code>", m.ChatID), nil)
	})
}

func registerReports(b *core.Bot) {
	b.OnCommand("report", func(ctx context.Context, m *gogram.Message, args string) {
		if b.Store.Settings(m.ChatID).ReportsOff {
			return
		}
		_, reason, ok := messageActionTarget(ctx, b, m, args)
		if !ok {
			if scoped(m) {
				m.Reply(ctx, "Reply to a message, or give me the id of one, to report it.")
			}
			return
		}
		admins, err := b.AdminList(ctx, m.ChatID)
		if err != nil || len(admins) == 0 {
			m.Reply(ctx, "Could not reach the admins.")
			return
		}
		text := fmt.Sprintf("Report from %d", m.FromID)
		if reason != "" {
			text += ": " + reason
		}
		m.Reply(ctx, "Reported to admins: @"+strings.Join(admins, " @"), gogram.Silent())
		_ = text
	})
}

// parseDuration reads "30m", "2h", "7d" into seconds.
func parseDuration(s string) (int64, bool) {
	if len(s) < 2 {
		return 0, false
	}
	var n int64
	for _, c := range s[:len(s)-1] {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	var mult int64
	switch s[len(s)-1] {
	case 's':
		mult = 1
	case 'm':
		mult = 60
	case 'h':
		mult = 3600
	case 'd':
		mult = 86400
	case 'w':
		mult = 604800
	default:
		return 0, false
	}
	return n * mult, true
}

func registerTimed(b *core.Bot) {
	b.OnCommand("tban", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		dur, id, timeVal, err := timedArgs(b, ctx, m, args, "ban")
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.BanFor(ctx, m.ChatID, id, time.Now().Unix()+dur); err != nil {
			m.Reply(ctx, "Well damn, I can't ban that user.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Banned! User will be banned for %s.", timeVal))
		tu, _ := b.GetUser(ctx, id)
		if tu == nil {
			tu = &gogram.User{ID: id}
		}
		logAction(ctx, b, m, m.ChatID, "admin", "TBAN", tu, "<b>Time</b>: "+esc(timeVal)) // tag NOT CAPTURED
	}))
	b.OnCommand("tmute", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		dur, id, timeVal, err := timedArgs(b, ctx, m, args, "mute")
		if err != nil {
			m.Reply(ctx, err.Error())
			return
		}
		if err := b.MuteFor(ctx, m.ChatID, id, time.Now().Unix()+dur); err != nil {
			m.Reply(ctx, "Well damn, I can't mute that user.")
			return
		}
		m.Reply(ctx, fmt.Sprintf("Muted for %s!", timeVal))
		tu, _ := b.GetUser(ctx, id)
		if tu == nil {
			tu = &gogram.User{ID: id}
		}
		logAction(ctx, b, m, m.ChatID, "admin", "TMUTE", tu, "<b>Time</b>: "+esc(timeVal)) // tag NOT CAPTURED
	}))
}

// timedArgs reads "<duration> [@user]" (or a reply plus "<duration>").
func timedArgs(b *core.Bot, ctx context.Context, m *gogram.Message, args, action string) (int64, int64, string, error) {
	f := strings.Fields(args)
	if len(f) == 0 && m.ReplyToMessageID == 0 {
		return 0, 0, "", fmt.Errorf("%s", noTargetText(m, args))
	}
	if len(f) == 0 {
		return 0, 0, "", fmt.Errorf("You haven't specified a time to %s this user for!", action)
	}
	timeVal := strings.ToLower(f[0])
	dur, ok := parseDuration(timeVal)
	if !ok {
		last := timeVal[len(timeVal)-1]
		if last != 'm' && last != 'h' && last != 'd' {
			return 0, 0, "", fmt.Errorf("Invalid time type specified. Expected m,h, or d, got: %c", last)
		}
		return 0, 0, "", fmt.Errorf("Invalid time amount specified.")
	}
	rest := ""
	if len(f) > 1 {
		rest = f[1]
	}
	id, err := b.ResolveUser(ctx, m, rest)
	if err != nil {
		return 0, 0, "", err
	}
	return dur, id, timeVal, nil
}
