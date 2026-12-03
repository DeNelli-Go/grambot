package modules

// Rose-style PM help: a button menu of modules, each opening its captured page.

import (
	"context"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// helpMenuText is the PM help intro, in Rose's own wording with the bot name
// swapped. It is sent as HTML.
const helpMenuText = "<b>Help</b>\n\nHey! My name is Clara. I am a group management bot, here to help you get around and keep the order in your groups!\nI have lots of handy features, such as flood control, a warning system, a note keeping system, and even predetermined replies on certain keywords.\n\n<b>Helpful commands:</b>\n- /start: Starts me! You've probably already used this.\n- /help: Sends this message; I'll tell you more about myself!\n- /donate: Gives you info on how to support me and my creator.\n\nIf you have any bugs or questions on how to use me, have a look at my <a href=\"https://goclara.denelli.in\">website</a>, or head to @ClaraSupportChannel.\n\nAll commands can be used with the following: / !"

// helpPageText resolves a menu entry to its page, tolerating the star prefix.
func helpPageText(name string) (string, bool) {
	if t, ok := helpPages[name]; ok {
		return t, true
	}
	t, ok := helpPages["⭐ "+name]
	return t, ok
}

func helpMenuKeyboard() *gogram.InlineKeyboard {
	kb := gogram.NewInlineKeyboard()
	var row []*gogram.Object
	for _, name := range helpMenuOrder {
		if name == "Docs Website" {
			kb.Row(row...)
			row = nil
			kb.Row(gogram.URLButton("🔍 Docs Website", "https://goclara.denelli.in/docs"))
			continue
		}
		label := name
		if name == "Custom Instances" {
			label = "⭐ " + name
		}
		row = append(row, gogram.CallbackButton(label, "help:"+name))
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
				gogram.Parse("html"), gogram.DisablePreview(), gogram.Markup(helpMenuKeyboard().Object()))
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
