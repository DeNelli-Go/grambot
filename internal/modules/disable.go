package modules

// Rose's disabling module: /disable /enable /disabled /disableable
// /disableadmin /disabledel. The block itself lives in core.OnCommand.

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

// onOff reads yes/no/on/off style arguments.
func onOff(arg string) (val, ok bool) {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "on", "yes", "true":
		return true, true
	case "off", "no", "false":
		return false, true
	}
	return false, false
}

func registerDisable(b *core.Bot) {
	save := func(ctx context.Context, m *gogram.Message, mut func(s *store.Settings)) bool {
		s := b.Store.Settings(m.ChatID)
		mut(&s)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return false
		}
		return true
	}
	cleanName := func(a string) string {
		return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(strings.Fields(a + " x")[0]), "/"))
	}

	b.OnCommand("disable", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You haven't specified a command to disable.")
			return
		}
		names := strings.Fields(strings.ToLower(args))
		var done []string
		for _, n := range names {
			n = strings.TrimPrefix(n, "/")
			if n == "all" {
				done = append(done[:0], core.DisableableList...)
				break
			}
			if !core.Disableable(n) {
				m.Reply(ctx, fmt.Sprintf("Unknown command '%s'. Use /disableable to see which commands can be disabled.", n))
				return
			}
			done = append(done, n)
		}
		if !save(ctx, m, func(s *store.Settings) {
			if s.Disabled == nil {
				s.Disabled = map[string]bool{}
			}
			for _, n := range done {
				s.Disabled[n] = true
			}
		}) {
			return
		}
		if len(names) == 1 && names[0] == "all" {
			m.Reply(ctx, "Disabled all commands.")
			return
		}
		var shown []string
		for _, n := range done {
			shown = append(shown, "<code>"+esc(n)+"</code>")
		}
		htmlReply(ctx, m, "Disabled "+strings.Join(shown, ", ")+".", nil)
	}))

	b.OnCommand("enable", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You haven't specified a type to reenable.")
			return
		}
		names := strings.Fields(strings.ToLower(args))
		var done []string
		all := false
		for _, n := range names {
			n = strings.TrimPrefix(n, "/")
			if n == "all" {
				all = true
				break
			}
			done = append(done, n)
		}
		if !save(ctx, m, func(s *store.Settings) {
			if all {
				s.Disabled = nil
				return
			}
			for _, n := range done {
				delete(s.Disabled, n)
			}
		}) {
			return
		}
		if all {
			m.Reply(ctx, "Enabled all commands.")
			return
		}
		var shown []string
		for _, n := range done {
			shown = append(shown, "<code>"+esc(n)+"</code>")
		}
		htmlReply(ctx, m, "Enabled "+strings.Join(shown, ", ")+".", nil)
	}))

	b.OnCommand("disableable", func(ctx context.Context, m *gogram.Message, _ string) {
		var lines []string
		for _, n := range core.DisableableList {
			lines = append(lines, "- "+n)
		}
		m.Reply(ctx, "The following commands can be disabled:\n"+strings.Join(lines, "\n"))
	})

	b.OnCommand("disabled", func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		var out []string
		for k, v := range s.Disabled {
			if v {
				out = append(out, k)
			}
		}
		if len(out) == 0 {
			m.Reply(ctx, "There are no disabled commands in this chat.")
			return
		}
		sort.Strings(out)
		m.Reply(ctx, "The following commands are disabled in this chat:\n- "+strings.Join(out, "\n- "))
	})

	b.OnCommand("disableadmin", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		title := chatTitle(ctx, b, m.ChatID)
		if strings.TrimSpace(args) == "" {
			if b.Store.Settings(m.ChatID).DisableAdmin {
				m.Reply(ctx, fmt.Sprintf("Disabled commands in %s will no longer work for admins.", title))
			} else {
				m.Reply(ctx, fmt.Sprintf("Disabled commands in %s can still be used by admins.", title))
			}
			return
		}
		v, ok := onOff(cleanName(args))
		if !ok {
			m.Reply(ctx, "You need to give me a setting; yes/no/on/off")
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.DisableAdmin = v }) {
			return
		}
		if v {
			m.Reply(ctx, fmt.Sprintf("Disabled commands in %s will no longer work for admins.", title))
		} else {
			m.Reply(ctx, fmt.Sprintf("Disabled commands in %s can now be used by admins.", title))
		}
	}))

	b.OnCommand("disabledel", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		v, ok := onOff(cleanName(args))
		if !ok {
			m.Reply(ctx, "You need to give me a setting; yes/no/on/off")
			return
		}
		if !save(ctx, m, func(s *store.Settings) { s.DisableDel = v }) {
			return
		}
		if v {
			m.Reply(ctx, "Disabled messages will now be deleted.")
		} else {
			m.Reply(ctx, "Disabled messages will no longer be deleted.")
		}
	}))
}
