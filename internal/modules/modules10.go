package modules

import (
	"context"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// privacyText tells users what the bot stores. The wording is Clara's own:
// Rose's /privacy reply has not been captured.
const privacyText = "<b>Privacy policy</b>\n\nI store only what I need to run your chats: chat settings, notes, filters, warnings, and the ids, names and usernames of users I see, so moderation tools work. I do not store the contents of ordinary messages.\n\nThe bot owner can see when a user first interacts with me, which includes your id, name, username and the chat id.\n\nQuestions? Head to @ClaraSupportChannel."

// donateText answers /donate. Rose's reply has not been captured.
const donateText = "Thanks for wanting to support me! Updates and ways to help are posted in @ClaraSupportChannel."

func registerPrivacy(b *core.Bot) {
	b.OnCommand("privacy", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			m.Reply(ctx, "Contact me in PM to see the privacy policy.")
			return
		}
		htmlReply(ctx, m, privacyText, nil)
	})
	b.OnCommand("donate", func(ctx context.Context, m *gogram.Message, _ string) {
		m.Reply(ctx, donateText)
	})
}
