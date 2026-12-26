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
	caption = text
	src := m
	if hasMedia(m) {
		// The command itself carries the file (a /filter caption on a photo).
	} else if replyID := replyIDOf(ctx, b, m, text); replyID != 0 {
		r := replyTarget(ctx, b, m, replyID)
		switch {
		case r == nil:
			if text == "" {
				return "", nil, errors.New("I couldn't read the message you replied to")
			}
		case hasMedia(r):
			// The replied message carries the file the filter answers with.
			src = r
			caption = filterCaption(text, r.Text)
		case text == "":
			// "/filter name" as a reply to a text message: answer with it.
			src = r
			caption = r.Text
		}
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
	if r, err := b.GetReplyTarget(ctx, m.ChatID, m.ID); err == nil && r != nil && (hasMedia(r) || r.Text != "") {
		return r
	}
	if r, err := b.GetMessage(ctx, m.ChatID, replyID); err == nil && r != nil && (hasMedia(r) || r.Text != "") {
		return r
	}
	log.Printf("filter content: no reply target for %d in %d (reply %d)", m.ID, m.ChatID, replyID)
	return nil
}
