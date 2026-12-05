package i18n

import (
	"strings"
	"testing"

	"github.com/DeNelli-Go/grambot/internal/captchagen"
)

func TestPictureCaptchaWordingTranslated(t *testing.T) {
	var texts []string
	for _, kind := range []string{"math", "text2"} {
		texts = append(texts, captchagen.Prompt(kind, 3, false), captchagen.Prompt(kind, 2, true))
	}
	texts = append(texts, captchagen.Passed, captchagen.OutOfTries, "Complete", "Clear")
	for _, lang := range Languages() {
		if lang == "en" || lang == "en-pt" {
			continue
		}
		for _, text := range texts {
			got := Translate(lang, text)
			for _, line := range strings.Split(text, "\n") {
				if line != "" && strings.Contains(got, line) {
					t.Errorf("%s: line left in English: %q", lang, line)
				}
			}
			if strings.Contains(text, "3/3") && !strings.Contains(got, "3/3") && !strings.Contains(got, "2/3") {
				t.Errorf("%s: count lost in %q", lang, got)
			}
		}
	}
}
