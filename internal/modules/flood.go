package modules

// Antiflood, as Rose does it: N consecutive messages from one user, or an
// optional timed rule (N messages within S seconds), with a configurable
// punishment and optional clean-up of every flooding message.

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

type floodMsg struct {
	id int
	at int64
}

// floodTracker watches one chat. It is not safe for concurrent use; the
// caller holds a lock.
type floodTracker struct {
	user   int64
	streak []floodMsg           // consecutive messages of user
	timed  map[int64][]floodMsg // per-user recent messages for the timed rule
}

// add records a message and reports the messages that make up a flood, or
// nil. consecutive is the consecutive limit (0 = off); count/secs the timed
// rule (secs 0 = off).
func (t *floodTracker) add(user int64, id int, now int64, consecutive, count int, secs int64) []floodMsg {
	msg := floodMsg{id, now}
	if t.user != user {
		t.user, t.streak = user, nil
	}
	t.streak = append(t.streak, msg)
	if consecutive > 0 && len(t.streak) >= consecutive {
		out := t.streak
		t.streak = nil
		return out
	}
	if secs > 0 && count > 0 {
		if t.timed == nil {
			t.timed = map[int64][]floodMsg{}
		}
		keep := t.timed[user][:0]
		for _, x := range t.timed[user] {
			if x.at > now-secs {
				keep = append(keep, x)
			}
		}
		keep = append(keep, msg)
		t.timed[user] = keep
		if len(keep) >= count {
			t.timed[user] = nil
			return keep
		}
	}
	return nil
}

func floodModeOf(mode string) string {
	if mode == "" {
		return "ban"
	}
	return mode
}

func registerAntiflood(b *core.Bot) {
	var mu sync.Mutex
	chats := map[int64]*floodTracker{}

	status := func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		title := chatTitle(ctx, b, m.ChatID)
		if s.FloodLimit <= 0 && s.FloodTimerSecs <= 0 {
			m.Reply(ctx, "This chat is not currently enforcing flood control.")
			return
		}
		text := fmt.Sprintf("Flood control is currently enabled in %s.", title)
		if s.FloodLimit > 0 {
			text += fmt.Sprintf("\nConsecutive antiflood will apply to users sending %d consecutive messages or more.", s.FloodLimit)
		}
		if s.FloodTimerSecs > 0 {
			text += fmt.Sprintf("\nTimed antiflood will apply to users sending %d messages or more in less than %s.", s.FloodTimerCount, humanDuration(s.FloodTimerSecs))
		}
		text += fmt.Sprintf("\nUsers that flood will be %s.", modeWord(floodModeOf(s.FloodMode), s.FloodModeTime))
		m.Reply(ctx, text)
	}
	b.OnCommand("flood", status)
	b.OnCommand("antiflood", status)

	b.OnCommand("setflood", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		arg := strings.ToLower(strings.TrimSpace(args))
		if arg == "" {
			m.Reply(ctx, "I expected some arguments! Either off, or an integer. eg: /setflood 5, or /setflood off")
			return
		}
		s := b.Store.Settings(m.ChatID)
		title := chatTitle(ctx, b, m.ChatID)
		if arg == "off" || arg == "no" || arg == "0" {
			s.FloodLimit = 0
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, "Antiflood has been disabled.")
			return
		}
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 {
			m.Reply(ctx, fmt.Sprintf("%s is not a valid integer.", strings.TrimSpace(args)))
			return
		}
		s.FloodLimit = n
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Antiflood settings for %s have been updated to %d", title, n))
	}))

	b.OnCommand("setfloodtimer", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		f := strings.Fields(strings.ToLower(args))
		s := b.Store.Settings(m.ChatID)
		title := chatTitle(ctx, b, m.ChatID)
		switch {
		case len(f) == 1 && (f[0] == "off" || f[0] == "no" || f[0] == "0"):
			s.FloodTimerCount, s.FloodTimerSecs = 0, 0
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, "Antiflood timer has been disabled in "+title)
		case len(f) >= 2:
			n, err := strconv.Atoi(f[0])
			if err != nil {
				m.Reply(ctx, floodTimerUsage)
				return
			}
			if n < 1 || n > 100 {
				m.Reply(ctx, "Timed antiflood limits must be between 1 and 100")
				return
			}
			secs, bad := parseFloodTime(f[1])
			if bad != "" {
				m.Reply(ctx, bad)
				return
			}
			if secs < 3 || secs > 3600 {
				m.Reply(ctx, "Timed antiflood has to be set to a value between 3 seconds and 1 hour.")
				return
			}
			s.FloodTimerCount, s.FloodTimerSecs = n, secs
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, fmt.Sprintf("The timed antiflood setting for %s has been updated to %d messages every %s.", title, n, humanDuration(secs)))
		default:
			m.Reply(ctx, floodTimerUsage)
		}
	}))

	for _, cmdName := range []string{"floodmode", "setfloodmode"} {
		b.OnCommand(cmdName, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			if strings.TrimSpace(args) == "" {
				m.Reply(ctx, "You need to specify an action to take upon flooding. Current modes are: "+punishModes)
				return
			}
			mode, secs, errText := parseMode(args)
			if errText != "" {
				m.Reply(ctx, errText)
				return
			}
			s := b.Store.Settings(m.ChatID)
			s.FloodMode, s.FloodModeTime = mode, secs
			if err := b.Store.SetSettings(m.ChatID, s); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			m.Reply(ctx, fmt.Sprintf("Updated antiflood reaction in %s to: %s", chatTitle(ctx, b, m.ChatID), modeWord(mode, secs)))
		}))
	}

	b.OnCommand("clearflood", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		title := chatTitle(ctx, b, m.ChatID)
		arg := strings.ToLower(strings.TrimSpace(args))
		if arg == "" {
			if s.ClearFlood {
				m.Reply(ctx, fmt.Sprintf("Antiflood clearing is currently enabled in %s.\nWhen someone floods, all their flood messages will be deleted.", title))
			} else {
				m.Reply(ctx, fmt.Sprintf("Antiflood clearing is currently disabled in %s.\nWhen someone floods, only the messages above the limit will be deleted.", title))
			}
			return
		}
		switch arg {
		case "on", "yes", "true":
			s.ClearFlood = true
		case "off", "no", "false":
			s.ClearFlood = false
		default:
			m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
			return
		}
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("The antiflood clearing setting for %s has been updated to %t.", title, s.ClearFlood))
	}))

	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.ChatID >= 0 {
			return
		}
		s := b.Store.Settings(m.ChatID)
		if s.FloodLimit <= 0 && s.FloodTimerSecs <= 0 {
			return
		}
		if b.IsAdmin(ctx, m.ChatID, m.FromID) || b.Store.IsApproved(m.ChatID, m.FromID) {
			return
		}
		mu.Lock()
		t := chats[m.ChatID]
		if t == nil {
			t = &floodTracker{}
			chats[m.ChatID] = t
		}
		hit := t.add(m.FromID, m.ID, time.Now().Unix(), s.FloodLimit, s.FloodTimerCount, s.FloodTimerSecs)
		mu.Unlock()
		if hit == nil {
			return
		}
		mode := floodModeOf(s.FloodMode)
		if err := punish(ctx, b, m.ChatID, m.FromID, mode, s.FloodModeTime); err != nil {
			return
		}
		ids := []int{m.ID}
		if s.ClearFlood {
			ids = ids[:0]
			for _, x := range hit {
				ids = append(ids, x.id)
			}
		}
		b.DeleteMessages(ctx, m.ChatID, ids...)
		name := strconv.FormatInt(m.FromID, 10)
		if u, err := b.GetUser(ctx, m.FromID); err == nil && u != nil {
			name = mentionUser(u)
		}
		htmlReply(ctx, m, fmt.Sprintf("Yeah, I don't like your flooding. %s has been %s.", name, modeWord(mode, s.FloodModeTime)), nil)
	})
}

const floodTimerUsage = "I expected some arguments! Please provide a time, and a count of messages after which to trigger flood. eg: /setfloodtimer 10 30s. To disable, simply use /setfloodtimer off"

// parseFloodTime reads "<number><unit>" and returns seconds, or Rose's error
// text. The number is checked before the unit, as Rose does.
func parseFloodTime(s string) (int64, string) {
	if len(s) < 2 {
		return 0, fmt.Sprintf("'%s' isn't a valid time - %s is not a valid time char; expected one of w/d/h/m (weeks, days, hours, minutes)", s, s)
	}
	num, unit := s[:len(s)-1], s[len(s)-1:]
	n, err := strconv.ParseInt(num, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Sprintf("'%s' isn't a valid time - %s is not a valid number", s, num)
	}
	mult := map[string]int64{"s": 1, "m": 60, "h": 3600, "d": 86400, "w": 604800}[unit]
	if mult == 0 {
		return 0, fmt.Sprintf("'%s' isn't a valid time - %s is not a valid time char; expected one of w/d/h/m (weeks, days, hours, minutes)", s, unit)
	}
	return n * mult, ""
}
