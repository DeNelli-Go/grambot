package modules

// Rose-style PM help: a button menu of modules, each opening its captured page.

import (
	"context"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// helpMenuText heads the PM help menu. Rose's own menu intro has not been
// captured; this is the functional equivalent.
const helpMenuText = "Here are the things I can help you with:"

// helpPageText resolves a menu entry to its page, tolerating the star prefix.
func helpPageText(name string) (string, bool) {
	if t, ok := helpPages[name]; ok {
		return t, true
	}
	t, ok := helpPages["â­ "+name]
	return t, ok
}

func helpMenuKeyboard() *gogram.InlineKeyboard {
	kb := gogram.NewInlineKeyboard()
	var row []*gogram.Object
	for _, name := range helpMenuOrder {
		if name == "Docs Website" {
			kb.Row(row...)
			row = nil
			kb.Row(gogram.URLButton("Docs Website", "https://missrose.org/docs/"))
			continue
		}
		row = append(row, gogram.CallbackButton(name, "help:"+name))
		if len(row) == 3 {
			kb.Row(row...)
			row = nil
		}
	}
	kb.Row(row...)
	return kb
}

func helpPageKeyboard(name string) *gogram.InlineKeyboard {
	kb := gogram.NewInlineKeyboard()
	var row []*gogram.Object
	for _, link := range helpCrossLinks[name] {
		row = append(row, gogram.CallbackButton(link, "help:"+link))
		if len(row) == 2 {
			kb.Row(row...)
			row = nil
		}
	}
	kb.Row(row...)
	kb.Row(gogram.CallbackButton("Back", "help:main"))
	return kb
}

func registerHelp(b *core.Bot) {
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		name := strings.TrimPrefix(string(q.Data), "help:")
		if name == "main" {
			b.EditMessage(ctx, q.ChatID, q.MessageID, helpMenuText,
				gogram.Markup(helpMenuKeyboard().Object()))
			q.Answer(ctx, "", false)
			return
		}
		text, ok := helpPageText(name)
		if !ok {
			q.Answer(ctx, "That page is not available yet.", false)
			return
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, name+"\n\n"+text,
			gogram.Markup(helpPageKeyboard(name).Object()))
		q.Answer(ctx, "", false)
	}, "help:")
}
