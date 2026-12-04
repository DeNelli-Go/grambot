package modules

import (
	"fmt"
	"strings"
	"testing"
)

func TestLangPicker(t *testing.T) {
	if len(langPicker) != 40 {
		t.Fatalf("want 40 picker entries, got %d", len(langPicker))
	}
	// Every picker language maps to a real translation now.
	for _, o := range langPicker {
		if _, ok := translatedLang(o.code); !ok {
			t.Errorf("picker code %s has no translation", o.code)
		}
	}
	for _, c := range []string{"xx", "EN-XX", ""} {
		if _, ok := translatedLang(c); ok {
			t.Errorf("%s should be unknown", c)
		}
	}
	if l, _ := translatedLang("ML-IN"); l != "ml" {
		t.Errorf("ML-IN maps to %q", l)
	}
	if l, _ := translatedLang("en-gb"); l != "en" {
		t.Errorf("en-gb maps to %q", l)
	}
}

func TestTranslationsComplete(t *testing.T) {
	// Every picker language has every key, with placeholders intact.
	for _, o := range langPicker {
		lang, _ := translatedLang(o.code)
		for key, strs := range trStrings {
			v, ok := strs[lang]
			if !ok {
				t.Errorf("%s missing for %s (%s)", key, o.code, lang)
				continue
			}
			if strings.Count(v, "%s") != strings.Count(strs["en"], "%s") {
				t.Errorf("%s/%s: placeholder count differs from English", key, lang)
			}
		}
	}
	// Unknown language falls back to English.
	if got := langStr("xx", "banned"); got != trStrings["banned"]["en"] {
		t.Errorf("fallback gave %q", got)
	}
	// Spot-check a few translations.
	if got := langStr("ml", "welcome_default"); got != "സ്വാഗതം!" {
		t.Errorf("ml welcome = %q", got)
	}
	if got := langStr("de", "banned"); got != "Gebannt." {
		t.Errorf("de banned = %q", got)
	}
	if got := fmt.Sprintf(langStr("fr", "language_set"), "FR"); got != "Langue définie sur FR." {
		t.Errorf("fr language_set = %q", got)
	}
}
