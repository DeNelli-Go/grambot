package modules

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"

	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// runStrings are the /runs replies. NOT CAPTURED: Rose's own list was never
// recorded, so these are Clara's own lines.
var runStrings = []string{
	"You just keep on running...",
	"Run, before it sees you!",
	"Nope, not today. Running.",
	"Gotta go fast!",
	"I'd stay and chat, but the floor is lava.",
	"Why walk when you can run?",
	"Quick, hide behind the nearest keyboard!",
	"*runs away to look busy*",
	"Leaving now. Don't follow me.",
}

func pickRun(n int) string { return runStrings[n%len(runStrings)] }

// topicOf returns the forum topic a message belongs to, or 0 when the chat
// has no topics. The General topic is 1.
func topicOf(m *gogram.Message) int {
	if m.Raw == nil {
		return 0
	}
	rt := m.Raw.Obj("reply_to")
	if rt == nil || !rt.Bool("forum_topic") {
		return 0
	}
	if top := int(rt.Int("reply_to_top_id")); top != 0 {
		return top
	}
	if id := int(rt.Int("reply_to_msg_id")); id != 0 {
		return id
	}
	return 1
}

func registerMiscExtras(b *core.Bot) {
	b.OnCommand("runs", func(ctx context.Context, m *gogram.Message, _ string) {
		m.Reply(ctx, pickRun(rand.Intn(len(runStrings))))
	})
	b.OnCommand("limits", func(ctx context.Context, m *gogram.Message, _ string) {
		// Layout captured from Rose; Clara has no caps, so the maximums are Rose's
		// published defaults shown for format parity.
		c := m.ChatID
		m.Reply(ctx, fmt.Sprintf("Bot limits:\nPer-Group Limits:\nNotes: %d/1000\nRepeated Notes: 0/0\nFilters: %d/200\nBlocklist: %d/200\nAllowlist: %d/50\nApprovals: %d/1000\nLooking to increase these limits? Get your own bot at @%s.",
			len(b.Store.NoteNames(c)), len(b.Store.FilterNames(c)), len(b.Store.Blacklist(c)), len(b.Store.Settings(c).Allowlist), len(b.Store.ApprovedUsers(c)), b.Me().Username))
	})
	b.OnCommand("markdownhelp", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			kb := gogram.NewInlineKeyboard().Row(gogram.URLButton("Formatting help", fmt.Sprintf("https://t.me/%s?start=help", b.Me().Username)))
			htmlReply(ctx, m, "Contact me in PM for help on formatting!", kb)
			return
		}
		htmlReply(ctx, m, helpPages["Formatting"], nil)
	})
	b.OnCommand("admincache", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		b.ClearAdminCache(m.ChatID)
		m.Reply(ctx, "I have refreshed my admin cache.")
	}))
}

func registerTopics(b *core.Bot) {
	forum := func(name string, h func(ctx context.Context, m *gogram.Message, args string, topic int)) {
		b.OnCommand(name, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
			t := topicOf(m)
			if t == 0 && name != "newtopic" {
				m.Reply(ctx, "This chat doesn't have topics enabled, or this isn't used inside a topic.") // NOT CAPTURED
				return
			}
			h(ctx, m, strings.TrimSpace(args), t)
		}))
	}
	fail := func(ctx context.Context, m *gogram.Message, err error) {
		m.Reply(ctx, "Topic action failed: "+err.Error()) // NOT CAPTURED
	}
	forum("newtopic", func(ctx context.Context, m *gogram.Message, args string, _ int) {
		if args == "" {
			m.Reply(ctx, "You need to give the topic a name!") // NOT CAPTURED
			return
		}
		if _, err := b.ForumCall(ctx, m.ChatID, "channels.createForumTopic", "title", args, "random_id", core.RandomID()); err != nil {
			fail(ctx, m, err)
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("Created the topic <b>%s</b>.", esc(args)), nil) // NOT CAPTURED
	})
	forum("renametopic", func(ctx context.Context, m *gogram.Message, args string, t int) {
		if args == "" {
			m.Reply(ctx, "You need to give the topic a new name!") // NOT CAPTURED
			return
		}
		if _, err := b.ForumCall(ctx, m.ChatID, "channels.editForumTopic", "topic_id", t, "title", args); err != nil {
			fail(ctx, m, err)
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("Renamed this topic to <b>%s</b>.", esc(args)), nil) // NOT CAPTURED
	})
	for _, c := range []struct {
		name   string
		closed bool
		text   string
	}{{"closetopic", true, "Closed this topic."}, {"reopentopic", false, "Reopened this topic."}} {
		c := c
		forum(c.name, func(ctx context.Context, m *gogram.Message, _ string, t int) {
			if _, err := b.ForumCall(ctx, m.ChatID, "channels.editForumTopic", "topic_id", t, "closed", c.closed); err != nil {
				fail(ctx, m, err)
				return
			}
			m.Reply(ctx, c.text) // NOT CAPTURED
		})
	}
	forum("deletetopic", func(ctx context.Context, m *gogram.Message, _ string, t int) {
		if _, err := b.ForumCall(ctx, m.ChatID, "channels.deleteTopicHistory", "top_msg_id", t); err != nil {
			fail(ctx, m, err)
		}
	})
	forum("setactiontopic", func(ctx context.Context, m *gogram.Message, _ string, t int) {
		s := b.Store.Settings(m.ChatID)
		s.ActionTopic = t
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "This topic is now the action topic for this forum.") // NOT CAPTURED
	})
	forum("actiontopic", func(ctx context.Context, m *gogram.Message, _ string, _ int) {
		if t := b.Store.Settings(m.ChatID).ActionTopic; t != 0 {
			m.Reply(ctx, fmt.Sprintf("The action topic for this forum is topic %d.", t)) // NOT CAPTURED
			return
		}
		m.Reply(ctx, "No action topic has been set for this forum.") // NOT CAPTURED
	})
}
