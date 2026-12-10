package core

import (
	"context"
	"errors"

	"denelli.in/gogram/gogram"
)

// channelBase turns a channel id into the Bot API style chat id the rest of
// the bot uses: channel 6057693997 becomes -1006057693997.
const channelBase = -1000000000000

// dialogsLimit is how many dialogs one scan asks for. A bot is in far fewer
// chats than this, so a short answer means the list is complete.
const dialogsLimit = 200

// ChannelDialogs lists the broadcast channels the bot is a member of.
// complete reports whether the answer held the whole dialog list, which is
// what a removal check needs.
func (b *Bot) ChannelDialogs(ctx context.Context) (chans []*gogram.Chat, complete bool, err error) {
	v, err := b.Invoke(ctx, gogram.TL("messages.getDialogs", "limit", dialogsLimit,
		"offset_peer", gogram.TL("inputPeerEmpty"), "offset_date", 0, "offset_id", 0, "hash", int64(0)))
	if err != nil {
		return nil, false, err
	}
	o, _ := v.(*gogram.Object)
	if o == nil {
		return nil, false, errors.New("core: no answer from messages.getDialogs")
	}
	for _, x := range o.List("chats") {
		c, _ := x.(*gogram.Object)
		if c == nil || c.Name != "channel" || c.Bool("megagroup") {
			continue // groups and supergroups log their own joins
		}
		chans = append(chans, &gogram.Chat{
			ID:           channelBase - c.Int("id"),
			Title:        c.Str("title"),
			Username:     c.Str("username"),
			MembersCount: int(c.Int("participants_count")),
			Raw:          c,
		})
	}
	return chans, len(o.List("dialogs")) < dialogsLimit, nil
}
