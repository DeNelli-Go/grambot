package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/grambot/internal/core"
)

func TestOnOff(t *testing.T) {
	for in, want := range map[string]bool{"on": true, "YES": true, "off": false, "no": false} {
		v, ok := onOff(in)
		if !ok || v != want {
			t.Errorf("onOff(%q) = %v,%v", in, v, ok)
		}
	}
	if _, ok := onOff("maybe"); ok {
		t.Error("maybe should be rejected")
	}
}

func TestDisableable(t *testing.T) {
	if !core.Disableable("id") || core.Disableable("ban") {
		t.Error("disableable set wrong")
	}
	if len(core.DisableableList) != 25 {
		t.Errorf("got %d entries", len(core.DisableableList))
	}
}
