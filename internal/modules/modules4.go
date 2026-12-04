package modules

// Stage 4 modules: disable, RSS feeds, translations, users, misc.

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

type rssFeed struct {
	Channel struct {
		Title string `xml:"title"`
		Items []struct {
			Title string `xml:"title"`
			Link  string `xml:"link"`
			GUID  string `xml:"guid"`
		} `xml:"item"`
	} `xml:"channel"`
}

func registerRSS(b *core.Bot) {
	b.OnCommand("addrss", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		url := strings.TrimSpace(args)
		if url == "" {
			m.Reply(ctx, "Usage: /addrss <feed url>")
			return
		}
		if err := b.Store.AddRSS(m.ChatID, url); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Feed added. New posts land here.")
	}))
	b.OnCommand("delrss", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		ok, err := b.Store.DeleteRSS(m.ChatID, strings.TrimSpace(args))
		if err != nil {
			m.Reply(ctx, "Could not remove: "+err.Error())
			return
		}
		if !ok {
			m.Reply(ctx, "No such feed.")
			return
		}
		m.Reply(ctx, "Feed removed.")
	}))
	b.OnCommand("rss", func(ctx context.Context, m *gogram.Message, _ string) {
		feeds := b.Store.RSSFeeds(m.ChatID)
		if len(feeds) == 0 {
			m.Reply(ctx, "No feeds here.")
			return
		}
		m.Reply(ctx, "Feeds:\n- "+strings.Join(feeds, "\n- "))
	})
	// Poll every 5 minutes; post new items.
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for range t.C {
			for chat, feeds := range b.Store.AllRSS() {
				for _, url := range feeds {
					checkFeed(b, chat, url)
				}
			}
		}
	}()
}

func checkFeed(b *core.Bot, chat int64, url string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return
	}
	var f rssFeed
	if xml.Unmarshal(body, &f) != nil || len(f.Channel.Items) == 0 {
		return
	}
	item := f.Channel.Items[0]
	guid := item.GUID
	if guid == "" {
		guid = item.Link
	}
	if !b.Store.RSSSeen(chat, url, guid) {
		b.Store.MarkRSS(chat, url, guid)
		b.SendMessage(context.Background(), chat,
			fmt.Sprintf("%s\n%s", item.Title, item.Link), gogram.Silent())
	}
}

var trStrings = map[string]map[string]string{
	"welcome_default": {"en": "Welcome!", "ml": "സ്വാഗതം!", "hi": "स्वागत है!"},
	"now_afk":         {"en": "You are now AFK.", "ml": "നിങ്ങൾ ഇപ്പോൾ AFK ആണ്.", "hi": "आप अब AFK हैं."},
	"banned":          {"en": "Banned.", "ml": "ബാൻ ചെയ്തു.", "hi": "बैन किया."},
}

func registerTranslations(b *core.Bot) {
	b.OnCommand("setlang", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		lang := strings.ToLower(strings.TrimSpace(args))
		if _, ok := trStrings["welcome_default"][lang]; !ok {
			m.Reply(ctx, "Available: en, ml, hi")
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.Lang = lang
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Language set to "+lang+".")
	}))
}

// tr picks a chat's language string.
func tr(b *core.Bot, chat int64, key string) string {
	lang := b.Store.Settings(chat).Lang
	if v, ok := trStrings[key][lang]; ok {
		return v
	}
	return trStrings[key]["en"]
}

func registerUsers(b *core.Bot) {
	// Track users per chat for /chatlist and stats.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.FromID != 0 {
			b.Store.TouchUser(m.ChatID, m.FromID)
		}
	})
	b.OnCommand("users", func(ctx context.Context, m *gogram.Message, _ string) {
		m.Reply(ctx, fmt.Sprintf("Seen %d users in this chat.", b.Store.UserCount(m.ChatID)))
	})
}

func registerExtras(b *core.Bot) {
	b.OnCommand("echo", func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "Say something after /echo.")
			return
		}
		b.SendMessage(ctx, m.ChatID, args)
	})
	b.OnCommand("ping", func(ctx context.Context, m *gogram.Message, _ string) {
		start := time.Now()
		sent, err := m.Reply(ctx, "pong")
		if err == nil && sent != nil {
			b.EditMessage(ctx, m.ChatID, sent.ID, fmt.Sprintf("pong (%dms)", time.Since(start).Milliseconds()))
		}
	})
}
