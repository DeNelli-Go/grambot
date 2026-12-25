package modules

// /setlang shows the language picker. Every language in the picker has
// real strings in trStrings (translations.go), so tapping any button switches
// the chat language. tr() falls back to English for anything missing.

import (
	"context"
	"fmt"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
)

type langOption struct{ flag, code, name string }

// langPicker is the classic list, in the classic order.
var langPicker = []langOption{
	{"🇦🇪", "AR", "العربية"}, {"🇦🇿", "AZ", "azərbaycan"}, {"🇧🇾", "BE", "беларуская"}, {"🇧🇬", "BG", "български"},
	{"🇪🇸", "CA", "català"}, {"🇨🇿", "CS", "čeština"}, {"🇩🇪", "DE", "Deutsch"}, {"🇬🇷", "EL", "Ελληνικά"}, {"🇬🇧", "EN-GB", "British English"},
	{"🏴‍☠️", "EN-PT", "Pirate"}, {"🇪🇸", "ES", "español"}, {"🇦🇷", "ES-AR", "español"}, {"🇨🇴", "ES-CO", "español"},
	{"🇮🇷", "FA", "فارسی"}, {"🇫🇮", "FI", "suomi"}, {"🇵🇭", "FIL", "Filipino"}, {"🇫🇷", "FR", "français"},
	{"🇮🇱", "HE", "עברית"}, {"🇮🇳", "HI", "हिन्दी"}, {"🇭🇺", "HU", "magyar"}, {"🇮🇩", "ID", "Indonesia"},
	{"🇮🇹", "IT", "italiano"}, {"🇰🇷", "KO", "한국어"}, {"🇮🇳", "ML-IN", "മലയാളം"}, {"🇲🇾", "MS", "Melayu"},
	{"🇳🇱", "NL", "Nederlands"}, {"🇵🇱", "PL", "polski"}, {"🇵🇹", "PT", "português europeu"}, {"🇧🇷", "PT-BR", "português"},
	{"🇷🇴", "RO", "română"}, {"🇷🇺", "RU", "русский"}, {"🇷🇸", "SR", "српски"}, {"🇷🇸", "SR-CS", "srpskohrvatski"},
	{"🇮🇳", "TA", "தமிழ்"}, {"🇮🇳", "TE", "తెలుగు"}, {"🇹🇷", "TR", "Türkçe"}, {"🇺🇦", "UK", "українська"},
	{"🇺🇿", "UZ", "o‘zbek"}, {"🇻🇳", "VI", "Tiếng Việt"}, {"🇨🇳", "ZH-CN", "中文"}, {"🇹🇼", "ZH-TW", "繁體中文"},
}

// translatedLang maps a picker code (or a plain argument) to the trStrings
// language key Clara uses for it. ok is false for a code not in the picker.
func translatedLang(code string) (lang string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "en", "en-gb", "en-us":
		return "en", true
	case "en-pt":
		return "en-pt", true
	case "ml", "ml-in":
		return "ml", true
	case "ar", "az", "be", "bg", "ca", "de", "el", "es", "es-ar", "es-co",
		"fa", "fi", "fil", "fr", "he", "hi", "hu", "id", "it", "ko", "ms",
		"nl", "pl", "pt", "pt-br", "ro", "ru", "sr", "sr-cs", "ta", "te",
		"tr", "uk", "uz", "vi", "zh-cn", "zh-tw", "cs":
		l := strings.ToLower(strings.TrimSpace(code))
		return l, true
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

// setChatLang saves lang as the chat's language and reports in that language.
func setChatLang(b *core.Bot, chat int64, lang, code string) string {
	s := b.Store.Settings(chat)
	s.Lang = lang
	if err := b.Store.SetSettings(chat, s); err != nil {
		return "Could not save: " + err.Error()
	}
	return fmt.Sprintf(langStr(lang, "language_set"), strings.ToUpper(code))
}

func registerSetLang(b *core.Bot) {
	b.OnCommand("setlang", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if strings.TrimSpace(args) == "" {
			htmlReply(ctx, m, "The list of available languages:", langPickerKeyboard())
			return
		}
		lang, ok := translatedLang(args)
		if !ok {
			m.Reply(ctx, "I don't know that language. Try /setlang to pick one.") // NOT CAPTURED
			return
		}
		m.Reply(ctx, setChatLang(b, m.ChatID, lang, args))
	}))
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		if !b.IsAdmin(ctx, q.ChatID, q.FromID) {
			q.Answer(ctx, "You need to be an admin to do this.", true)
			return
		}
		code := strings.TrimPrefix(string(q.Data), "setlang:")
		lang, ok := translatedLang(code)
		if !ok {
			q.Answer(ctx, "Unknown language.", true) // NOT CAPTURED
			return
		}
		b.EditMessage(ctx, callbackHome(q), q.MessageID, setChatLang(b, q.ChatID, lang, code))
	}, "setlang:")
}
