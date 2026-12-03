package modules

import (
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func TestHasMedia(t *testing.T) {
	for _, k := range []string{"photo", "video", "document", "sticker", "voice"} {
		if !hasMedia(&gogram.Message{MediaType: k}) {
			t.Errorf("%s should count as media", k)
		}
	}
	for _, k := range []string{"", "webpage", "geo"} {
		if hasMedia(&gogram.Message{MediaType: k}) {
			t.Errorf("%q should not count as media", k)
		}
	}
}
