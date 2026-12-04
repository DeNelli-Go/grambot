package modules

// /setlang shows Rose's language picker. Clara has real translations for
// English, Malayalam and Hindi; every other entry answers with a clear
// fallback to English and leaves the chat language unchanged.

import (
	"context"
	"fmt"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

type langOption struct{ flag, code, name string }

// langPicker is Rose's list, in Rose's order.
var langPicker = []langOption{
	{"🇦🇪", "AR", "العربية"}, {"🇦🇿", "AZ", "azərbaycan"}, {"🇧🇾", "BE", "беларуская"}, {"🇧🇬", "BG", "български"},
	{"🇪🇸", "CA", "català"}, {"🇩🇪", "DE", "Deutsch"}, {"🇬🇷", "EL", "Ελληνικά"}, {"🇬🇧", "EN-GB", "British English"},
	{"🏴‍☠️", "EN-PT", "Pirate"}, {"🇪🇸", "ES", "español"}, {"🇦🇷", "ES-AR", "español"}, {"🇨🇴", "ES-CO", "español"},
	{"🇮🇷", "FA", "فارسی"}, {"🇫🇮", "FI", "suomi"}, {"🇵🇭", "FIL", "Filipino"}, {"🇫🇷", "FR", "français"},
	{"🇮🇱", "HE", "עברית"}, {"🇮🇳", "HI", "हिन्दी"}, {"🇭🇺", "HU", "magyar"}, {"🇮🇩", "ID", "Indonesia"},
	{"🇮🇹", "IT", "italiano"}, {"🇰🇷", "KO", "한국어"}, {"🇮🇳", "ML-IN", "മലയാളം"}, {"🇲🇾", "MS", "Melayu"},
	{"🇳🇱", "NL", "Nederlands"}, {"🇵🇱", "PL", "polski"}, {"🇵🇹", "PT", "português europeu"}, {"🇧🇷", "PT-BR", "português"},
	{"🇷🇴", "RO", "română"}, {"🇷🇺", "RU", "русский"}, {"🇷🇸", "SR", "српски"}, {"🇷🇸", "SR-CS", "srpskohrvatski"},
	{"🇮🇳", "TA", "தமிழ்"}, {"🇮🇳", "TE", "తెలుగు"}, {"🇹🇷", "TR", "Türkçe"}, {"🇺🇦", "UK", "українська"},
	{"🇺🇿", "UZ", "o‘zbek"}, {"🇻🇳", "VI", "Tiếng Việt"}, {"🇨🇳", "ZH-CN", "中文"}, {"🇹🇼", "ZH-TW", "繁體中文"},
}

// translatedLang maps a picker code (or a plain argument) to a language Clara
// has real strings for. ok is false when Clara would fall back to English.
func translatedLang(code string) (lang string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "en", "en-gb", "en-us":
		return "en", true
	case "ml", "ml-in":
		return "ml", true
	case "hi":
		return "hi", true
	}
	return "", false
}

func langPickerKeyboard() *gogram.InlineKeyboard {
	kb := gogram.NewInlineKeyboard()
	for i := 0; i < len(langPicker); i += 2 {
		var row []*gogram.Object
		for _, o := range langPicker[i:min(i+2, len(langPicker))] {
			row = append(row, gogram.CallbackButton(fmt.Sprintf("%s %s (%s)", o.flag, o.code, o.name), "setlang:"+strings.ToLower(o.code)))
		}
		kb.Row(row...)
	}
	return kb
}

func registerSetLang(b *core.Bot) {
	b.OnCommand("setlang", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			htmlReply(ctx, m, "The list of available languages:", langPickerKeyboard())
			return
		}
		lang, ok := translatedLang(args)
		if !ok {
			m.Reply(ctx, "That language isn't translated yet, so I'll keep using English. Translated: en, ml, hi.") // NOT CAPTURED
			return
		}
		s := b.Store.Settings(m.ChatID)
		s.Lang = lang
		if err := b.Store.SetSettings(m.ChatID, s); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, "Language set to "+lang+".") // NOT CAPTURED
	}))
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if !b.IsAdmin(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "You need to be an admin to do this.", true)
			return
		}
		code := strings.TrimPrefix(string(q.Data), "setlang:")
		lang, ok := translatedLang(code)
		if !ok {
			// NOT CAPTURED: Rose switches language; Clara has no strings for it.
			q.Answer(ctx, "This language isn't translated yet. I'll keep using English.", true)
			return
		}
		s := b.Store.Settings(q.ChatID)
		s.Lang = lang
		if err := b.Store.SetSettings(q.ChatID, s); err != nil {
			q.Answer(ctx, "Could not save.", true)
			return
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, "Language set to "+strings.ToUpper(code)+".") // NOT CAPTURED
	}, "setlang:")
}
