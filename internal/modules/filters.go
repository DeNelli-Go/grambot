package modules

import (
	"context"
	"log"
	"regexp"
	"sort"
	"strings"
	"sync"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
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
// a confirmation with stacked buttons.
func registerStopAll(b *core.Bot) {
	confirmAll(b, "stopall", "Are you sure you would like to stop ALL filters in %s? This action cannot be undone.",
		"Delete all filters", "stopall", "Deleted all chat filters.", "Stopping of all filters has been cancelled.",
		func(ctx context.Context, chat int64) { b.Store.DeleteAllFilters(chat) })
}

// buttonOnlyText is Rose's answer when a filter is only buttons: the reply
// would render to an empty message, so the filter could never send anything.
const buttonOnlyText = "There is no note message - You can't JUST have buttons, you need a message to go with it!"

// buttonOnlyReply reports whether a reply renders to nothing but buttons, with
// no text of its own to send.
func buttonOnlyReply(raw string, f fillInfo) bool {
	r := renderFmt(raw, f)
	return r.HTML == "" && r.Keyboard != nil
}

// filterRefusesText reports whether a new filter has nothing to send: the reply
// renders to buttons only and there is no media to carry them.
func filterRefusesText(caption string, media bool, f fillInfo) bool {
	return !media && buttonOnlyReply(caption, f)
}

// filterCaption is the reply stored for a filter that answers with media. With
// nothing typed the media's own caption is the text. Buttons typed on their own
// keep the media's caption in front of them, so a photo with a caption still
// sends that caption with its button, and a photo without one sends the button
// label as the text.
func filterCaption(typed, mediaCaption string) string {
	switch {
	case typed == "":
		return mediaCaption
	case mediaCaption != "" && buttonOnlyReply(typed, fillInfo{}):
		return mediaCaption + "\n" + typed
	}
	return typed
}

// previewFilter answers with the reply a saved filter gives, so the admin sees
// straight away how it will look and that it works.
func previewFilter(ctx context.Context, b *core.Bot, m *gogram.Message, chat int64, word string) {
	reply, ok := b.Store.Filter(chat, word)
	if !ok {
		return
	}
	var mdp *store.Media
	if md, has := b.Store.FilterMedia(chat, word); has {
		mdp = &md
	}
	if err := replyFmtTo(ctx, b, m, reply, mdp, chat, m.FromID, 0); err != nil {
		log.Printf("filter %q preview failed: %v", word, err)
	}
}
