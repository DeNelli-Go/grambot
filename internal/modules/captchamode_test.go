package modules

import (
	"strings"
	"testing"
)

func TestCaptchaModeSetReplyMatchesRose(t *testing.T) {
	got := captchaModeSetReply("math")
	want := "CAPTCHA set to math.\nMath CAPTCHAs require the user to solve a basic maths question. Please note that this may discriminate against users with little maths knowledge."
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestCaptchaModeEveryModeHasDescription(t *testing.T) {
	for _, m := range []string{"button", "math", "text", "text2"} {
		if captchaModeDesc(m) == "" {
			t.Fatalf("mode %s has no description", m)
		}
	}
	if !strings.HasPrefix(captchaModeDesc("text2"), "Text2 CAPTCHAs") {
		t.Fatal("text2 must have its own description")
	}
}
