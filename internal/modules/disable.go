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

	// parse splits args into the command names to act on; "all" expands to the
	// whole disableable list. Unknown names are returned separately.
	parse := func(args string) (names, unknown []string, all bool) {
		for _, n := range strings.Fields(strings.ToLower(args)) {
			n = strings.TrimPrefix(n, "/")
			if n == "all" {
				return append([]string{}, core.DisableableList...), nil, true
			}
			if core.Disableable(n) {
				names = append(names, n)
			} else {
				unknown = append(unknown, n)
			}
		}
		return names, unknown, false
	}
	listReply := func(ctx context.Context, m *gogram.Message, verb string, names []string, all bool) {
		if len(names) == 1 && !all {
			htmlReply(ctx, m, verb+" <code>"+esc(names[0])+"</code>.", nil)
			return
		}
		m.Reply(ctx, verb+":\n- "+strings.Join(names, "\n- "))
	}

	b.OnCommand("disable", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You haven't specified a command to disable.")
			return
		}
		names, unknown, all := parse(args)
		if len(unknown) > 0 {
			m.Reply(ctx, "Unknown command to disable:\n- "+strings.Join(unknown, "\n- ")+"\nCheck /disableable!")
			return
		}
		if !save(ctx, m, func(s *store.Settings) {
			if s.Disabled == nil {
				s.Disabled = map[string]bool{}
			}
			for _, n := range names {
				s.Disabled[n] = true
			}
		}) {
			return
		}
		listReply(ctx, m, "Disabled", names, all)
	}))

	b.OnCommand("enable", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			m.Reply(ctx, "You haven't specified a type to reenable.")
			return
		}
		names, unknown, all := parse(args)
		if len(unknown) > 0 {
			m.Reply(ctx, "Unknown command to reenable:\n- "+strings.Join(unknown, "\n- ")+"\nCheck /disableable!")
			return
		}
		if !save(ctx, m, func(s *store.Settings) {
			for _, n := range names {
				delete(s.Disabled, n)
			}
		}) {
			return
		}
		listReply(ctx, m, "Enabled", names, all)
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
				m.Reply(ctx, fmt.Sprintf("Disabled commands in %s cannot be used by admins.", title))
			} else {
				m.Reply(ctx, fmt.Sprintf("Disabled commands in %s can still be used by admins.", title))
			}
			return
		}
		v, ok := onOff(firstWord(args))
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
		v, ok := onOff(firstWord(args))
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

func firstWord(a string) string {
	f := strings.Fields(a)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}
