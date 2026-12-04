package modules

import (
	"strings"
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestMsgLink(t *testing.T) {
	if got := msgLink(-1006052462355, 2984); got != "https://t.me/c/6052462355/2984" {
		t.Fatal(got)
	}
	if msgLink(-12345, 1) != "" {
		t.Fatal("basic groups have no links")
	}
	if got := linkedThis(-1006052462355, 5); !strings.Contains(got, `href="https://t.me/c/6052462355/5"`) {
		t.Fatal(got)
	}
	if linkedThis(-5, 5) != "this message" {
		t.Fatal("plain text for basic groups")
	}
}

func TestStrictBool(t *testing.T) {
	for in, want := range map[string]bool{"yes": true, "ON": true, "no": false, "Off": false} {
		if v, ok := strictBool(in); !ok || v != want {
			t.Fatalf("%q", in)
		}
	}
	if _, ok := strictBool("foo"); ok {
		t.Fatal("foo is not a bool")
	}
}

func TestIsLinkedPost(t *testing.T) {
	if isLinkedPost(&gogram.Message{}) {
		t.Fatal("no raw object")
	}
	raw := gogram.TL("message", "fwd_from", gogram.TL("messageFwdHeader", "channel_post", 7))
	if !isLinkedPost(&gogram.Message{Raw: raw, FromID: 777000}) {
		t.Fatal("automatic forward should match")
	}
	if isLinkedPost(&gogram.Message{Raw: raw, FromID: 42}) {
		t.Fatal("a user's manual forward must not match")
	}
}

func TestRulesHeader(t *testing.T) {
	if got := rulesHeader("A & B"); got != "<b>The rules for </b><code>A &amp; B</code><b> are:</b>" {
		t.Fatal(got)
	}
}
