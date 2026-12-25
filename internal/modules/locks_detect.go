package modules

// Message-type detection for the locks module. lockKinds reports which of
// Lock types a message belongs to, using only what the MTProto message
// carries (text, entities, media constructor and a few header fields).

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"denelli.in/gogram/gogram"
)

func lockProtectedSender(ctx context.Context, m *gogram.Message, getChat func(context.Context, any) (*gogram.Chat, error)) bool {
	if m.Post {
		return true
	}
	if m.Raw == nil {
		return false
	}
	sender := m.Raw.Obj("from_id")
	if sender == nil || sender.Name != "peerChannel" {
		if m.FromID != 777000 || !isLinkedPost(m) {
			return false
		}
		sender = m.Raw.Obj("fwd_from").Obj("from_id")
		if sender == nil || sender.Name != "peerChannel" {
			return false
		}
	}
	const channelBase = -1_000_000_000_000
	id := sender.Int("channel_id")
	if id <= 0 {
		return false
	}
	senderID := channelBase - id
	if senderID == m.ChatID {
		return true
	}
	chat, err := getChat(ctx, m.ChatID)
	if err != nil || chat == nil {
		return false
	}
	return chat.ID == m.ChatID && chat.LinkedChatID == senderID
}

var (
	inviteRe  = regexp.MustCompile(`(?i)(t\.me|telegram\.me|telegram\.dog)/(\+|joinchat/)`)
	botLinkRe = regexp.MustCompile(`(?i)(t\.me|telegram\.me)/[a-z0-9_]*bot\b`)
)

// lockKindsUndetectable lists lock types that Telegram does not expose on an
// ordinary message (or that need a lookup the bot does not do), so /lock
// accepts them but nothing is ever matched.
var lockKindsUndetectable = map[string]bool{
	"bot": true, "collage": true, "comment": true, "forwardbot": true,
	"guestbot": true, "outsidereaction": true, "reaction": true,
	"richmessage": true, "slideshow": true, "stickerpremium": true, "widget": true,
}

func isEmojiRune(r rune) bool {
	switch {
	case r >= 0x1F300 && r <= 0x1FAFF, r >= 0x2600 && r <= 0x27BF, r >= 0x1F000 && r <= 0x1F2FF,
		r == 0x200D, r == 0xFE0F, r >= 0x2190 && r <= 0x21FF, r >= 0x2B00 && r <= 0x2BFF:
		return true
	}
	return false
}

// zalgoText reports text with stacked combining marks.
func zalgoText(s string) bool {
	run := 0
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			run++
			if run >= 3 {
				return true
			}
		} else {
			run = 0
		}
	}
	return false
}

// lockKinds returns the set of lock types matching a message.
func lockKinds(text string, ents []gogram.MessageEntity, media string, raw *gogram.Object, viaBot int64) map[string]bool {
	k := map[string]bool{"all": true}
	switch media {
	case "photo":
		k["photo"] = true
	case "video":
		k["video"] = true
	case "video_note":
		k["videonote"] = true
	case "audio":
		k["audio"] = true
	case "voice":
		k["voice"] = true
	case "animation":
		k["gif"] = true
		k["document"] = true
	case "sticker":
		k["sticker"] = true
	case "document":
		k["document"] = true
	case "Game":
		k["game"] = true
	case "Geo", "GeoLive", "Venue":
		k["location"] = true
	case "Contact":
		k["contact"] = true
	case "Poll":
		k["poll"] = true
	case "Dice":
		k["emojigame"] = true
	case "Story":
		k["forwardstory"] = true
	case "ToDo":
		k["checklist"] = true
	}
	if raw != nil {
		if md := raw.Obj("media"); md != nil && media == "sticker" {
			if doc := md.Obj("document"); doc != nil && strings.Contains(doc.Str("mime_type"), "tgsticker") {
				k["stickeranimated"] = true
			}
		}
		if raw.Int("grouped_id") != 0 {
			k["album"] = true
		}
		if raw.Obj("reply_markup") != nil {
			k["button"] = true
		}
		if f := raw.Obj("from_id"); f != nil && f.Name == "peerChannel" && !raw.Bool("post") {
			k["anonchannel"] = true
		}
		if fw := raw.Obj("fwd_from"); fw != nil {
			k["forward"] = true
			if id := fw.Obj("from_id"); id != nil {
				switch id.Name {
				case "peerChannel":
					k["forwardchannel"] = true
				case "peerUser":
					k["forwarduser"] = true
				}
			}
		}
		if rt := raw.Obj("reply_to"); rt != nil && rt.Obj("reply_to_peer_id") != nil {
			k["externalreply"] = true
		}
	}
	if viaBot != 0 {
		k["inline"] = true
	}
	if text != "" {
		k["text"] = true
		for _, e := range ents {
			switch e.Type {
			case "url", "text_url":
				k["url"] = true
				if inviteRe.MatchString(e.URL) {
					k["invitelink"] = true
				}
			case "cashtag":
				k["cashtag"] = true
			case "bot_command":
				k["command"] = true
			case "email":
				k["email"] = true
			case "phone":
				k["phone"] = true
			case "spoiler":
				k["spoiler"] = true
			case "custom_emoji":
				k["emojicustom"] = true
			}
		}
		if strings.Contains(text, "://") || regexp.MustCompile(`(?i)\b[a-z0-9-]+\.(com|net|org|in|io|me|co|ru|xyz|info)\b`).MatchString(text) {
			k["url"] = true
		}
		if inviteRe.MatchString(text) {
			k["invitelink"] = true
		}
		if botLinkRe.MatchString(text) {
			k["botlink"] = true
		}
		allEmoji, anyEmoji := true, false
		for _, r := range text {
			switch {
			case unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r):
				k["cjk"] = true
			case unicode.Is(unicode.Cyrillic, r):
				k["cyrillic"] = true
			case unicode.Is(unicode.Arabic, r) || unicode.Is(unicode.Hebrew, r):
				k["rtl"] = true
			}
			if isEmojiRune(r) {
				anyEmoji = true
			} else if !unicode.IsSpace(r) {
				allEmoji = false
			}
		}
		if anyEmoji {
			k["emoji"] = true
			if allEmoji {
				k["emojionly"] = true
			}
		}
		if zalgoText(text) {
			k["zalgo"] = true
		}
	}
	return k
}
