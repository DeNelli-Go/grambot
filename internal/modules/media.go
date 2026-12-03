package modules

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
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
	opts := append([]gogram.SendOption{gogram.ReplyTo(m.ID)}, extra...)
	switch md.Kind {
	case "photo":
		_, err = b.SendPhoto(ctx, m.ChatID, data, caption, opts...)
	case "video":
		_, err = b.SendVideo(ctx, m.ChatID, data, caption, docOptions(md), opts...)
	case "audio":
		_, err = b.SendAudio(ctx, m.ChatID, data, caption, docOptions(md), opts...)
	case "voice":
		_, err = b.SendVoice(ctx, m.ChatID, data, docOptions(md), opts...)
	default:
		_, err = b.SendDocument(ctx, m.ChatID, data, caption, docOptions(md), opts...)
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
// on the command message, else the replied-to message's text and media.
func filterContent(ctx context.Context, b *core.Bot, m *gogram.Message, text string) (caption string, md *store.Media, err error) {
	caption = text
	src := m
	if !hasMedia(m) && m.ReplyToMessageID != 0 {
		r, gerr := b.GetReplyTarget(ctx, m.ChatID, m.ID)
		if gerr != nil {
			log.Printf("reply target of %d in %d via reply lookup failed: %v", m.ID, m.ChatID, gerr)
			r, gerr = b.GetMessage(ctx, m.ChatID, m.ReplyToMessageID)
		}
		if gerr != nil {
			log.Printf("replied message %d in %d fetch failed: %v", m.ReplyToMessageID, m.ChatID, gerr)
			if text == "" {
				return "", nil, errors.New("I couldn't read the message you replied to")
			}
		} else if text == "" {
			// "/filter name" as a reply: answer with the replied message.
			src = r
			caption = r.Text
		} else if hasMedia(r) {
			// "/filter name text" as a reply to media: the media is kept and
			// the typed text becomes its caption, as Rose does.
			src = r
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
