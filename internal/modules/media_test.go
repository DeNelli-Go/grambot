package modules

import (
	"testing"

	"denelli.in/gogram/gogram"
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

// A /filter sent as a reply to a photo that carries its own caption, with a
// body that is only a button, must answer with that photo, that caption and
// the button. Reading the reply back as an empty copy lost both the photo and
// the caption, so the command looked like buttons with no message and Clara
// refused it with "There is no note message".
func TestFilterAnswerReplyToCaptionedPhotoWithButtons(t *testing.T) {
	btn := "[📥 DOWNLOAD 📥](buttonurl://https://t.me/Emily_in_Paris_Series_all)"
	cmd := &gogram.Message{Text: "/filter \"Emily in Paris\" " + btn}
	photo := &gogram.Message{MediaType: "photo", Text: "Hyh hyy"}

	caption, src, ok := filterAnswer(cmd, btn, true, photo)
	if !ok {
		t.Fatal("a reply to a captioned photo must be saved, not refused")
	}
	if src != photo {
		t.Fatal("the photo the command replied to must be the file the filter sends")
	}
	if want := "Hyh hyy\n" + btn; caption != want {
		t.Fatalf("caption = %q, want %q", caption, want)
	}
	// What the filter then sends: the photo, carrying its caption, the button
	// under it, and no button label repeated as the caption.
	r := renderFmt(caption, fillInfo{})
	if r.Keyboard == nil {
		t.Fatal("the button must survive the photo caption")
	}
	if got, want := r.HTML, "Hyh hyy"; got != want {
		t.Fatalf("photo caption = %q, want %q", got, want)
	}
}

// The same reply with a photo that has no caption of its own: the photo and the
// button go out, with no caption text.
func TestFilterAnswerReplyToBarePhotoWithButtons(t *testing.T) {
	btn := "[📥 DOWNLOAD 📥](buttonurl://https://t.me/Emily_in_Paris_Series_all)"
	cmd := &gogram.Message{Text: "/filter \"Emily in Paris\" " + btn}
	photo := &gogram.Message{MediaType: "photo"}

	caption, src, ok := filterAnswer(cmd, btn, true, photo)
	if !ok || src != photo {
		t.Fatalf("a reply to a photo must keep the photo, got ok=%v src=%v", ok, src)
	}
	if caption != btn {
		t.Fatalf("caption = %q, want the command body %q", caption, btn)
	}
	if r := renderFmt(caption, fillInfo{}); r.Keyboard == nil || r.HTML != "" {
		t.Fatalf("want the button and no caption, got html=%q kb=%v", r.HTML, r.Keyboard)
	}
}

// A reply that cannot be read at all: buttons alone have nothing to go with, so
// the command is refused instead of saving a filter that answers with nothing.
func TestFilterAnswerUnreadableReply(t *testing.T) {
	btn := "[📥 DOWNLOAD 📥](buttonurl://https://t.me/Emily_in_Paris_Series_all)"
	cmd := &gogram.Message{Text: "/filter \"Emily in Paris\" " + btn}

	caption, src, ok := filterAnswer(cmd, btn, true, nil)
	if !ok {
		t.Fatal("the command still has its own text, so it is not refused here")
	}
	if hasMedia(src) {
		t.Fatal("an unreadable reply must not produce a file")
	}
	if !buttonOnlyReply(caption, fillInfo{}) {
		t.Fatalf("caption %q must still read as buttons only, so the command is refused", caption)
	}
	// With text of its own the command saves, as a text filter.
	caption, src, ok = filterAnswer(cmd, "Watch it here", true, nil)
	if !ok || src != cmd || caption != "Watch it here" {
		t.Fatalf("text filter = (%q, %v, %v), want the typed text on the command", caption, src, ok)
	}
	// Nothing typed and nothing replied to is the caller's "you didn't specify".
	if caption, _, ok := filterAnswer(cmd, "", false, nil); !ok || caption != "" {
		t.Fatalf("no reply and no text = (%q, %v), want the caller's own answer", caption, ok)
	}
	// A reply that was there but could not be read is the read error instead.
	if _, _, ok := filterAnswer(cmd, "", true, nil); ok {
		t.Fatal("an unreadable reply with nothing typed must be the read error")
	}
}

// A /filter whose body is the photo's own caption keeps the photo.
func TestFilterAnswerCaptionOnThePhoto(t *testing.T) {
	btn := "[📥 DOWNLOAD 📥](buttonurl://https://t.me/Emily_in_Paris_Series_all)"
	photo := &gogram.Message{MediaType: "photo", Text: "/filter \"Emily in Paris\" " + btn}

	caption, src, ok := filterAnswer(photo, btn, false, nil)
	if !ok || src != photo || caption != btn {
		t.Fatalf("caption path = (%q, %v, %v), want the photo with the command body", caption, src, ok)
	}
}

// A reply to a text message with no text of its own answers with that message.
func TestFilterAnswerReplyToText(t *testing.T) {
	cmd := &gogram.Message{Text: "/filter greeting"}
	text := &gogram.Message{Text: "Hello there"}

	caption, src, ok := filterAnswer(cmd, "", true, text)
	if !ok || src != text || caption != "Hello there" {
		t.Fatalf("text reply = (%q, %v, %v), want the replied message", caption, src, ok)
	}
}

// Telegram's reply resolution can answer with a message that has neither a file
// nor text; such a copy must not be taken as the reply.
func TestUsableReply(t *testing.T) {
	cases := []struct {
		name string
		msg  *gogram.Message
		want bool
	}{
		{"nothing", nil, false},
		{"empty copy", &gogram.Message{}, false},
		{"photo", &gogram.Message{MediaType: "photo"}, true},
		{"caption only", &gogram.Message{MediaType: "photo", Text: "Hyh hyy"}, true},
		{"text", &gogram.Message{Text: "Hello"}, true},
		{"web page preview", &gogram.Message{MediaType: "web_page"}, false},
	}
	for _, c := range cases {
		if got := usableReply(c.msg); got != c.want {
			t.Errorf("%s: usableReply = %v, want %v", c.name, got, c.want)
		}
	}
}
