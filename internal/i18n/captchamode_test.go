package i18n

import "testing"

func TestCaptchaModeLinesTranslated(t *testing.T) {
	keys := []string{
		"CAPTCHAs have been enabled. I will now mute people when they join.",
		"CAPTCHAs have been disabled. Users can join normally.",
		"Text2 CAPTCHAs are similar to regular text CAPTCHAs, but instead of providing a list of answers, they display a list of characters that the user must select one by one, in the correct order.",
	}
	for _, lang := range Languages() {
		if lang == "en" || lang == "en-pt" {
			continue
		}
		for _, k := range keys {
			if got := Translate(lang, k); got == k || got == "" {
				t.Errorf("%s: not translated: %q", lang, k)
			}
		}
	}
}
