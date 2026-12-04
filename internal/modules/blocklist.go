package modules

// Rose's blocklists module: triggers with optional reasons, a reaction mode,
// delete toggle, default reason and an allowlist. Triggers are stored in the
// store's blacklist table (the old /addblacklist names are kept as aliases).

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

const blocklistModes = "nothing/ban/mute/kick/warn/tban/tmute"

// parseTriggers reads /addblocklist arguments: one trigger per line, either
// "quoted trigger" or the first word, with the rest of the line as the reason.
func parseTriggers(args string) (triggers, reasons []string) {
	for _, line := range strings.Split(strings.TrimSpace(args), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var trig, reason string
		if line[0] == '"' || line[0] == '\'' || line[0] == '`' {
			q := line[0]
			if end := strings.IndexByte(line[1:], q); end >= 0 {
				trig = line[1 : 1+end]
				reason = strings.TrimSpace(line[end+2:])
			}
		}
		if trig == "" {
			trig, reason, _ = strings.Cut(line, " ")
			reason = strings.TrimSpace(reason)
		}
		trig = strings.ToLower(strings.TrimSpace(trig))
		if trig != "" {
			triggers = append(triggers, trig)
			reasons = append(reasons, reason)
		}
	}
	return
}

// matchesWord reports whether text contains trigger as a whole word or phrase.
func matchesWord(text, trigger string) bool {
	re, err := regexp.Compile(`(?i)(^|[^\p{L}\p{N}_])` + regexp.QuoteMeta(trigger) + `($|[^\p{L}\p{N}_])`)
	return err == nil && re.MatchString(text)
}

// blocklistModeText is the sentence Rose adds after "Updated blocklist reaction".
func blocklistModeText(mode string, secs int64) string {
	base := "Users who say any blocklisted words will now have their message deleted"
	switch mode {
	case "":
		return base
	case "warn":
		return base + ", and then be warned"
	}
	return base + ", and then be " + modeWord(mode, secs)
}

func codeList(items []string) string {
	var out []string
	for _, it := range items {
		out = append(out, "<code>"+esc(it)+"</code>")
	}
	return strings.Join(out, "\n - ")
}

func registerBlacklist(b *core.Bot) {
	set := func(ctx context.Context, m *gogram.Message, mut func(s *store.Settings)) bool {
		s := b.Store.Settings(m.ChatID)
		mut(&s)
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return false
		}
		return true
	}
	both := func(names []string, h func(context.Context, *gogram.Message, string)) {
		for _, n := range names {
			b.OnCommand(n, h)
		}
	}

	both([]string{"addblocklist", "addblacklist"}, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		trigs, reasons := parseTriggers(args)
		if len(trigs) == 0 {
			m.Reply(ctx, "You need to provide a blocklist trigger and reason!\neg: /addblocklist \"the admins suck\" Respect your admins!")
			return
		}
		for _, t := range trigs {
			if err := b.Store.AddBlacklist(m.ChatID, t); err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
		}
		set(ctx, m, func(s *store.Settings) {
			for i, t := range trigs {
				if reasons[i] == "" {
					continue
				}
				if s.BlocklistReasons == nil {
					s.BlocklistReasons = map[string]string{}
				}
				s.BlocklistReasons[t] = reasons[i]
			}
		})
		htmlReply(ctx, m, fmt.Sprintf("Added %d blocklist filters in %s:\n- %s", len(trigs), esc(chatTitle(ctx, b, m.ChatID)),
			strings.ReplaceAll(codeList(trigs), "\n - ", "\n- ")), nil)
	}))

	both([]string{"rmblocklist", "unblocklist", "unblacklist"}, needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		words := strings.Fields(strings.ToLower(args))
		if len(words) == 0 {
			m.Reply(ctx, "You need to specify the blocklist filter to remove.")
			return
		}
		var gone, missing []string
		for _, w := range words {
			ok, err := b.Store.DeleteBlacklist(m.ChatID, w)
			if err != nil {
				m.Reply(ctx, "Could not save: "+err.Error())
				return
			}
			if ok {
				gone = append(gone, w)
			} else {
				missing = append(missing, w)
			}
		}
		set(ctx, m, func(s *store.Settings) {
			for _, w := range gone {
				delete(s.BlocklistReasons, w)
			}
		})
		if len(gone) > 0 {
			// NOT CAPTURED for several at once: one line per trigger.
			var lines []string
			for _, w := range gone {
				lines = append(lines, "I will no longer blocklist '<code>"+esc(w)+"</code>'.")
			}
			htmlReply(ctx, m, strings.Join(lines, "\n"), nil)
		}
		if len(missing) > 0 {
			htmlReply(ctx, m, fmt.Sprintf("Looks like the following blocklist items don't exist in %s:\n- %s",
				esc(chatTitle(ctx, b, m.ChatID)), strings.ReplaceAll(codeList(missing), "\n - ", "\n- ")), nil)
		}
	}))

	both([]string{"blocklist", "blacklist"}, func(ctx context.Context, m *gogram.Message, _ string) {
		words := b.Store.Blacklist(m.ChatID)
		title := esc(chatTitle(ctx, b, m.ChatID))
		if len(words) == 0 {
			m.Reply(ctx, fmt.Sprintf("No blocklist filters active in %s!", chatTitle(ctx, b, m.ChatID)))
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("The following blocklist filters are currently active in %s:\n - %s", title, codeList(words)), nil)
	})

	b.OnCommand("blocklistmode", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		title := chatTitle(ctx, b, m.ChatID)
		s := b.Store.Settings(m.ChatID)
		if strings.TrimSpace(args) == "" {
			if s.BlocklistMode == "" {
				m.Reply(ctx, "Your current blocklist preference is just to delete messages with blocklisted words.\n\nIf you want to change this setting, you will need to specify an action to take on blocklisted words. Possible modes are: "+blocklistModes)
				return
			}
			// NOT CAPTURED: wording when a mode is set.
			m.Reply(ctx, fmt.Sprintf("Your current blocklist preference is to delete messages with blocklisted words, and then %s.\n\nPossible modes are: %s",
				strings.TrimPrefix(modeOrWarn(s.BlocklistMode, s.BlocklistModeTime), "be "), blocklistModes))
			return
		}
		f := strings.Fields(strings.ToLower(args))
		mode, secs := f[0], int64(0)
		switch mode {
		case "nothing":
			mode = ""
		case "warn":
		case "ban", "mute", "kick", "tban", "tmute":
			var errText string
			mode, secs, errText = parseMode(args)
			if errText != "" {
				m.Reply(ctx, errText)
				return
			}
		default:
			m.Reply(ctx, fmt.Sprintf("Unknown type %s. Please use one of: %s", f[0], blocklistModes))
			return
		}
		if !set(ctx, m, func(s *store.Settings) { s.BlocklistMode, s.BlocklistModeTime = mode, secs }) {
			return
		}
		label := mode
		if mode == "" {
			label = "nothing"
		}
		m.Reply(ctx, fmt.Sprintf("Updated blocklist reaction in %s to: %s. %s", title, label, blocklistModeText(mode, secs)))
	}))

	b.OnCommand("blocklistdelete", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		s := b.Store.Settings(m.ChatID)
		if strings.TrimSpace(args) == "" {
			if s.BlocklistNoDelete {
				m.Reply(ctx, "I am currently not deleting blocklisted messages.")
			} else {
				m.Reply(ctx, "I am currently deleting all blocklisted messages.")
			}
			return
		}
		v, ok := onOff(firstWord(args))
		if !ok {
			m.Reply(ctx, "Your input was not recognised as one of: yes/no/on/off")
			return
		}
		if !set(ctx, m, func(s *store.Settings) { s.BlocklistNoDelete = !v }) {
			return
		}
		if v {
			htmlReply(ctx, m, "<b>Blocklist deletes have been enabled. I will now delete all blocklisted messages.</b>", nil)
		} else {
			htmlReply(ctx, m, "<b>Blocklist deletes have been disabled. I will no longer delete any blocklisted messages. However, I will still apply actions; such as warnings, or bans.</b>", nil)
		}
	}))

	b.OnCommand("setblocklistreason", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		r := strings.TrimSpace(args)
		if r == "" {
			m.Reply(ctx, "You need to give me a reason to set as the default blocklist reason!")
			return
		}
		if set(ctx, m, func(s *store.Settings) { s.BlocklistReason = r }) {
			m.Reply(ctx, "The default blocklist reason has been set to:\n"+r)
		}
	}))
	b.OnCommand("resetblocklistreason", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if set(ctx, m, func(s *store.Settings) { s.BlocklistReason = "" }) {
			m.Reply(ctx, "The default blocklist reason has been reset.")
		}
	}))

	confirmAll(b, "unblocklistall", "Are you sure you would like to stop ALL of the blocklist in %s? This action cannot be undone.",
		"Delete blocklist", "rmblocklistall", "Removed all blocklist filters.", "Removing the blocklist has been cancelled.",
		func(ctx context.Context, chat int64) {
			for _, w := range b.Store.Blacklist(chat) {
				b.Store.DeleteBlacklist(chat, w)
			}
			s := b.Store.Settings(chat)
			s.BlocklistReasons = nil
			b.Store.SetSettings(chat, s)
		})

	// Allowlist.
	b.OnCommand("allowlist", func(ctx context.Context, m *gogram.Message, _ string) {
		s := b.Store.Settings(m.ChatID)
		title := chatTitle(ctx, b, m.ChatID)
		if len(s.Allowlist) == 0 {
			m.Reply(ctx, fmt.Sprintf("There are no allowlisted items in %s!", title))
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("The following items are allowlisted in %s:\n - %s", esc(title), codeList(s.Allowlist)), nil)
	})
	b.OnCommand("addallowlist", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		trigs, _ := parseTriggers(args)
		if len(trigs) == 0 {
			m.Reply(ctx, "You haven't given me any items to add to the allowlist!")
			return
		}
		if !set(ctx, m, func(s *store.Settings) { s.Allowlist = addStrings(s.Allowlist, trigs...) }) {
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("Added %d allowlist items in %s:\n- %s", len(trigs), esc(chatTitle(ctx, b, m.ChatID)),
			strings.ReplaceAll(codeList(trigs), "\n - ", "\n- ")), nil)
	}))
	b.OnCommand("rmallowlist", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		trigs, _ := parseTriggers(args)
		if len(trigs) == 0 {
			m.Reply(ctx, "You haven't given me any items to remove from the allowlist!")
			return
		}
		if set(ctx, m, func(s *store.Settings) { s.Allowlist = removeStrings(s.Allowlist, trigs...) }) {
			htmlReply(ctx, m, "I will no longer allowlist '<code>"+esc(strings.Join(trigs, ", "))+"</code>'.", nil)
		}
	}))
	confirmAll(b, "rmallowlistall", "Are you sure you would like to remove ALL of the allowlist in %s? This action cannot be undone.",
		"Delete allowlist", "rmallowlistall_yes", "Removed all allowlist items.", "Removing the allowlist has been cancelled.",
		func(ctx context.Context, chat int64) {
			s := b.Store.Settings(chat)
			s.Allowlist = nil
			b.Store.SetSettings(chat, s)
		})

	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.Text == "" || m.ChatID >= 0 || m.FromID == 5835790624 {
			return
		}
		words := b.Store.Blacklist(m.ChatID)
		if len(words) == 0 {
			return
		}
		if b.Store.IsApproved(m.ChatID, m.FromID) || b.IsAdmin(ctx, m.ChatID, m.FromID) {
			return
		}
		s := b.Store.Settings(m.ChatID)
		for _, a := range s.Allowlist {
			if strings.Contains(strings.ToLower(m.Text), a) {
				return
			}
		}
		for _, w := range words {
			if !matchesWord(m.Text, w) {
				continue
			}
			if !s.BlocklistNoDelete {
				b.DeleteMessages(ctx, m.ChatID, m.ID)
			}
			reason := s.BlocklistReasons[w]
			if reason == "" {
				reason = s.BlocklistReason
			}
			u, err := b.GetUser(ctx, m.FromID)
			if err != nil || u == nil {
				u = &gogram.User{ID: m.FromID}
			}
			switch s.BlocklistMode {
			case "":
			case "warn":
				warnUser(ctx, b, m, m.ChatID, u, reason, false)
			default:
				if err := punish(ctx, b, m.ChatID, m.FromID, s.BlocklistMode, s.BlocklistModeTime); err == nil {
					// NOT CAPTURED: Rose's punish message for blocklist hits.
					htmlReply(ctx, m, fmt.Sprintf("%s has been %s.", mentionUser(u), modeWord(s.BlocklistMode, s.BlocklistModeTime)), nil)
				}
			}
			return
		}
	})
}

func modeOrWarn(mode string, secs int64) string {
	if mode == "warn" {
		return "be warned"
	}
	return "be " + modeWord(mode, secs)
}
