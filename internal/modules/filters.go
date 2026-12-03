package modules

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// parseFilterArgs splits "/filter" arguments into triggers and the reply
// text. Triggers can be a single word, a "quoted phrase", or a parenthesised
// comma list such as (hi, hello, "hi there").
func parseFilterArgs(args string) (triggers []string, rest string) {
	args = strings.TrimSpace(args)
	if args == "" {
		return nil, ""
	}
	add := func(t string) {
		if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
			triggers = append(triggers, t)
		}
	}
	switch args[0] {
	case '(':
		end := closingParen(args)
		if end < 0 {
			break // not a list: treat the whole thing as a word below
		}
		for _, part := range splitQuoted(args[1:end]) {
			add(part)
		}
		return triggers, strings.TrimSpace(args[end+1:])
	case '"':
		if end := strings.IndexByte(args[1:], '"'); end >= 0 {
			add(args[1 : 1+end])
			return triggers, strings.TrimSpace(args[end+2:])
		}
	}
	word, text, _ := strings.Cut(args, " ")
	add(word)
	return triggers, strings.TrimSpace(text)
}

// closingParen finds the ")" that closes the "(" at s[0], ignoring quotes.
func closingParen(s string) int {
	inQuote := false
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '"':
			inQuote = !inQuote
		case ')':
			if !inQuote {
				return i
			}
		}
	}
	return -1
}

// splitQuoted splits on commas outside double quotes and strips the quotes.
func splitQuoted(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
		case r == ',' && !inQuote:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	return append(out, cur.String())
}

var (
	wordReMu sync.Mutex
	wordRe   = map[string]*regexp.Regexp{}
)

// triggerRegexp matches a trigger as a whole word or phrase anywhere in text.
func triggerRegexp(trigger string) *regexp.Regexp {
	wordReMu.Lock()
	defer wordReMu.Unlock()
	if re, ok := wordRe[trigger]; ok {
		return re
	}
	re := regexp.MustCompile(`(?i)(?:^|[^\pL\pN_])` + regexp.QuoteMeta(trigger) + `(?:[^\pL\pN_]|$)`)
	if len(wordRe) > 4096 {
		wordRe = map[string]*regexp.Regexp{}
	}
	wordRe[trigger] = re
	return re
}

// filterMatches reports whether a stored trigger fires on text: "prefix:x"
// needs the text to start with x, "exact:x" needs the whole text to equal x,
// anything else matches as a word or phrase inside the text.
func filterMatches(trigger, text string) bool {
	lower := strings.ToLower(text)
	switch {
	case strings.HasPrefix(trigger, "prefix:"):
		p := strings.TrimPrefix(trigger, "prefix:")
		return p != "" && strings.HasPrefix(lower, p)
	case strings.HasPrefix(trigger, "exact:"):
		e := strings.TrimPrefix(trigger, "exact:")
		return e != "" && strings.TrimSpace(lower) == e
	}
	return strings.Contains(lower, trigger) && triggerRegexp(trigger).MatchString(text)
}

// findFilter returns the first (longest) stored trigger that fires on text.
func findFilter(names []string, text string) (string, bool) {
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) > len(names[j])
		}
		return names[i] < names[j]
	})
	for _, n := range names {
		if filterMatches(n, text) {
			return n, true
		}
	}
	return "", false
}

// registerStopAll adds /stopall: the chat creator removes every filter, after
// a confirmation with buttons.
func registerStopAll(b *core.Bot) {
	b.OnCommand("stopall", func(ctx context.Context, m *gogram.Message, _ string) {
		chatID := scopedChat(b, m)
		if chatID > 0 {
			m.Reply(ctx, "This command works in groups, or in PM while connected to a chat.")
			return
		}
		if !b.IsCreator(ctx, chatID, m.FromID) {
			m.Reply(ctx, "Only the chat creator can do that.")
			return
		}
		if len(b.Store.FilterNames(chatID)) == 0 {
			m.Reply(ctx, fmt.Sprintf("No filters in %s!", chatTitle(ctx, b, chatID)))
			return
		}
		kb := gogram.NewInlineKeyboard().Row(
			gogram.CallbackButton("Delete all filters", "stopall_yes"),
			gogram.CallbackButton("Cancel", "stopall_no"))
		m.Reply(ctx, fmt.Sprintf("Are you sure you would like to stop ALL filters in %s? This action cannot be undone.", chatTitle(ctx, b, chatID)), gogram.Markup(kb.Object()))
	})
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if !b.IsCreator(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "Only the chat creator can do that.", true)
			return
		}
		switch string(q.Data) {
		case "stopall_yes":
			if _, err := b.Store.DeleteAllFilters(q.ChatID); err != nil {
				q.Answer(ctx, "Could not save.", true)
				return
			}
			b.EditMessage(ctx, q.ChatID, q.MessageID, "Deleted all chat filters.")
		case "stopall_no":
			b.EditMessage(ctx, q.ChatID, q.MessageID, "Cancelled")
		}
	}, "stopall_")
}
