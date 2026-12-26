package modules

import (
	"context"
	"errors"
	"fmt"
	"log"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

// mediaKinds are the message media types a filter can answer with.
var mediaKinds = map[string]bool{
	"photo": true, "video": true, "audio": true, "voice": true,
	"document": true, "animation": true, "sticker": true,
}

// hasMedia reports whether a message carries a file we can store.
func hasMedia(m *gogram.Message) bool { return mediaKinds[m.MediaType] }

// saveMessageMedia downloads a message's file into the store.
func saveMessageMedia(ctx context.Context, b *core.Bot, m *gogram.Message) (store.Media, error) {
	data, err := m.Download(ctx)
	if err != nil {
		return store.Media{}, err
	}
	if len(data) > store.MaxMediaSize {
		return store.Media{}, fmt.Errorf("that file is too big (limit %d MB)", store.MaxMediaSize>>20)
	}
	file, err := b.Store.SaveMedia(data)
	if err != nil {
		return store.Media{}, err
	}
	name, mime := m.MediaInfo()
	return store.Media{Kind: m.MediaType, File: file, Name: name, Mime: mime}, nil
}

// sendStoredMedia replies to m with a stored file and a caption.
func sendStoredMedia(ctx context.Context, b *core.Bot, m *gogram.Message, md store.Media, caption string, extra ...gogram.SendOption) error {
	data, err := b.Store.ReadMedia(md.File)
	if err != nil {
		return err
	}
	opts := append([]gogram.SendOption{gogram.ReplyTo(replyMsgID(m))}, extra...)
	chat := sayChat(m)
	switch md.Kind {
	case "photo":
		_, err = b.SendPhoto(ctx, chat, data, caption, opts...)
	case "video":
		_, err = b.SendVideo(ctx, chat, data, caption, docOptions(md), opts...)
	case "audio":
		_, err = b.SendAudio(ctx, chat, data, caption, docOptions(md), opts...)
	case "voice":
		_, err = b.SendVoice(ctx, chat, data, docOptions(md), opts...)
	default:
		_, err = b.SendDocument(ctx, chat, data, caption, docOptions(md), opts...)
	}
	return err
}

func docOptions(md store.Media) []gogram.DocumentOption {
	var o []gogram.DocumentOption
	if md.Name != "" {
		o = append(o, gogram.FileName(md.Name))
	}
	if md.Mime != "" {
		o = append(o, gogram.MimeType(md.Mime))
	}
	return o
}

// filterContent works out what a /filter command should answer with: the media
// on the command message (a /filter caption on a photo), else the replied-to
// message's text and media.
func filterContent(ctx context.Context, b *core.Bot, m *gogram.Message, text string) (caption string, md *store.Media, err error) {
	var reply *gogram.Message
	wantReply := false
	if !hasMedia(m) {
		if replyID := replyIDOf(ctx, b, m, text); replyID != 0 {
			wantReply = true
			reply = replyTarget(ctx, b, m, replyID)
		} else if text == "" || buttonOnlyReply(text, fillInfo{}) {
			// No reply header on the message itself. Telegram still knows what
			// the command replies to, and resolves it from the command's own
			// id without the header.
			wantReply = true
			reply = resolveReply(ctx, b, m)
		}
	}
	caption, src, ok := filterAnswer(m, text, wantReply, reply)
	if !ok {
		return "", nil, errors.New("I couldn't read the message you replied to")
	}
	if hasMedia(src) {
		saved, serr := saveMessageMedia(ctx, b, src)
		if serr != nil {
			return "", nil, serr
		}
		md = &saved
	}
	return caption, md, nil
}

// filterAnswer works out what a /filter command answers with: the caption to
// send and the message whose file goes with it. A reply that could not be read
// is ok=false when the command has nothing of its own to send, so the command
// is refused rather than saved as a filter that would answer with nothing.
func filterAnswer(cmd *gogram.Message, text string, wantReply bool, reply *gogram.Message) (caption string, src *gogram.Message, ok bool) {
	switch {
	case hasMedia(cmd):
		// The command itself carries the file (a /filter caption on a photo).
		return text, cmd, true
	case reply == nil:
		if text == "" && wantReply {
			return "", nil, false
		}
		return text, cmd, true
	case hasMedia(reply):
		// The replied message carries the file the filter answers with, and
		// its own caption stays in front of buttons typed on their own.
		return filterCaption(text, reply.Text), reply, true
	case text == "":
		// "/filter name" as a reply to a text message: answer with it.
		return reply.Text, reply, true
	}
	return text, cmd, true
}

// usableReply reports whether a fetched message can be the reply a command
// answers with: it has to carry a file or text. Telegram's reply resolution can
// answer with a message that has neither, and taking that copy would lose the
// photo and its caption.
func usableReply(r *gogram.Message) bool { return r != nil && (hasMedia(r) || r.Text != "") }

// replyIDOf is the message a /filter command replies to. The reply header can
// be missing from the update the bot received, so a command that cannot stand
// on its own (no text, or buttons only) asks the server for its own copy, which
// still carries the reply.
func replyIDOf(ctx context.Context, b *core.Bot, m *gogram.Message, text string) int {
	if m.ReplyToMessageID != 0 {
		return m.ReplyToMessageID
	}
	if text != "" && !buttonOnlyReply(text, fillInfo{}) {
		return 0
	}
	full, err := b.GetMessage(ctx, m.ChatID, m.ID)
	if err != nil || full == nil {
		return 0
	}
	return full.ReplyToMessageID
}

// replyTarget fetches the message a command replies to. Telegram's own reply
// resolution and the plain id lookup can answer with different copies, and
// either one can come back with no media and no text, which would lose the
// photo the filter has to send.
func replyTarget(ctx context.Context, b *core.Bot, m *gogram.Message, replyID int) *gogram.Message {
	r, err := b.GetReplyTarget(ctx, m.ChatID, m.ID)
	log.Printf("filter reply: command=%d header=%d chat=%d inputMessageReplyTo -> %s err=%v", m.ID, m.ReplyToMessageID, m.ChatID, describeMessage(r), err)
	if err == nil && usableReply(r) {
		return r
	}
	r2, err2 := b.GetMessage(ctx, m.ChatID, replyID)
	log.Printf("filter reply: command=%d chat=%d inputMessageID %d -> %s err=%v", m.ID, m.ChatID, replyID, describeMessage(r2), err2)
	if err2 == nil && usableReply(r2) {
		return r2
	}
	return nil
}

// describeMessage is one line about a fetched message for the deploy log, so a
// reply that comes back without its photo can be seen instead of guessed at.
func describeMessage(r *gogram.Message) string {
	if r == nil {
		return "<nil>"
	}
	return fmt.Sprintf("{id=%d chat=%d media=%q text=%d}", r.ID, r.ChatID, r.MediaType, len(r.Text))
}

// resolveReply asks Telegram to resolve the reply of the command itself. Some
// messages arrive with no reply header at all and the server's own copy of them
// has none either, so the id lookup cannot be used; this resolution is keyed on
// the command's id and does not need the header. One line says how it went, so
// an empty answer is visible in the deploy log instead of being guessed at.
func resolveReply(ctx context.Context, b *core.Bot, m *gogram.Message) *gogram.Message {
	r, err := b.GetReplyTarget(ctx, m.ChatID, m.ID)
	if err != nil || !usableReply(r) {
		log.Printf("filter content: server reply resolution for %d in %d found nothing: %v", m.ID, m.ChatID, err)
		return nil
	}
	log.Printf("filter content: server reply resolution for %d in %d: reply=%d media=%q", m.ID, m.ChatID, r.ID, r.MediaType)
	return r
}
