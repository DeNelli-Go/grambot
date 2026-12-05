package i18n

import "testing"

// Rose's own flood reply for mute mode, captured per language.
func TestFloodMuteLineMatchesRose(t *testing.T) {
	cases := map[string]string{
		"de": "Ich mag es nicht, wenn Du zu viele Nachrichten auf einmal sendest. Anna wurde Stummgeschaltet.",
		"es": "No me gusta que hagan flooding. Anna ha sido silenciado.",
		"fr": "Bon, je n'aime pas ton flood. Anna a été en sourdine.",
	}
	for lang, want := range cases {
		got := Translate(lang, "Yeah, I don't like your flooding. Anna has been muted.")
		if got != want {
			t.Errorf("%s: got %q want %q", lang, got, want)
		}
	}
}
