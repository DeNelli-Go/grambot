package modules

// Privacy and donate modules. All strings, buttons and callback data are
// Rose's, captured live, with the bot name swapped to Clara. The donation
// links are placeholders until the owner supplies real ones.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

const (
	privacyIntro = "Select one of the below options for more information about how the bot handles your privacy."

	privacyPolicyIntro = "<b>Our contact details</b>\n<b>Name:</b> Clara bot\n<b>Telegram:</b> https://t.me/ClaraSupportChat\n\nThe bot has been made to protect and preserve privacy as best as possible.\nThe proper functioning of the bot is defined as the data required for all the commands in the /help to work as expected.\n\nOur privacy policy may change from time to time. If we make any material changes to our policies, we will place a prominent notice on https://t.me/ClaraSupportChannel."

	privacyDeleteConfirm = "Are you sure you want to delete your data?\n\nNote that this will:\n- delete all notes/filters you have saved to your private chat.\n- delete your federation.\n- remove your admin status in other federations.\n- remove all your approvals from all chats.\n\nThis action CANNOT be undone."

	// The text shown once a deletion has run was not captured (Rose's confirm
	// step was never pressed); this wording is Clara's own.
	privacyDeleted = "All your data has been deleted."

	privacyGenerating = "Generating data log... This may take a while."
	privacyCooldown   = "You can only retrieve your data once every 7 days."

	donateIntro = "Hey, thanks for wanting to donate! Clara is entirely run by volunteers, so this means a lot.\nWe accept the following donation methods:"

	// The owner's own donation addresses (never copied from Rose).
	donateCrypto = "We currently accept the following cryptocurrencies.\nIf you need us to add another one, let us know and we can investigate adding it to the list.\n\nBTC: bc1q2f3yvgcq4nuqf7dlr93dznmy23g62ukqfp58q3\nUSDT (TON): UQCZovBTkyX5K-dQlLvnJJ0MzHDqi8jEErC9uvHbvC7R8sD6\nUSDT (ERC20): 0xC81ECC9cAA50F6b13FBB7217Dfe3f99143C12037\nUSDT (SOL): 6ppDdEPDc6QGwQpwLTYTLMjhWqd9TUZWwgDCRv5fyNt8\nUSDT (TRC20): TVW4B77jsPdwoq6E213xao9T4JKuwWefQZ"

	donateLink = "https://github.com/sponsors/shamilhabeebnelli"

	retrieveCooldown = 7 * 24 * time.Hour
)

// privacyCategories are the policy sub-pages in button order.
var privacyCategories = []struct{ key, label, text string }{
	{"What", "What information we collect", "<b>The type of personal information we collect</b>\n\nWe currently collect and process the following information:\n    • Telegram UserID, firstname, lastname, username, language code (Note: These are your public telegram details. We do not know your \"real\" details.)\n    • Chat memberships (The list of all chats you have been seen interacting in)\n    • Settings or configurations as set through any commands (For example, welcome settings, notes, filters, etc)"},
	{"Why", "Why we collect it", "<b>How we get the personal information and why we have it</b>\n\nMost of the personal information we process is provided to us directly by you for one of the following reasons:\n    • You've messaged the bot directly. This can be to complete a CAPTCHA, read the documentation, etc.\n    • You've opted to save your messages through the bot.\n\nWe also receive personal information indirectly, from the following sources in the following scenarios:\n    • You're part of a group, or channel, which uses this bot."},
	{"Do", "What we do", "<b>What we do with the personal information</b>\n\nWe use the information that you have given us in order to support various bot features. This can include:\n    • User ID/username pairing, which allows the bot to resolve usernames to valid user ids.\n    • Chat memberships, which allows for federations to know where to ban from, and determine which bans are of importance to you.\n    • Storing certain messages that have been explicitly saved. (eg through notes, filters, welcomes, etc)"},
	{"Dont", "What we DO NOT do", "<b>What we DO NOT do with the personal information</b>\n\nWe DO NOT:\n    • store any messages, unless explicitly saved (eg through notes, filters, welcomes etc).\n    • use technologies like beacons or unique device identifiers to identify you or your device.\n    • knowingly contact or collect personal information from children under 13. If you believe we have inadvertently collected such information, please contact us so we can promptly obtain parental consent or remove the information.\n    • share any sensitive information with any other organisations or individuals."},
	{"Rights", "Rights to process", "<b>Rights to process</b>\n\nUnder the General Data Protection Regulation (GDPR), the lawful bases we rely on for processing this information are:\n    • Your consent: You are able to remove your consent at any time. You can do this by using the tools provided to delete your data, which will delete any data that isn't critical to bot functionality.\n    • We need it to perform a public task: Allowing group or channel admins to protect their chats.\n    • We have a legitimate interest: The data collected and retained is essential to the functioning of the bot. Admins add this bot to protect their chats, and certain data is required to guarantee this."},
}

func privacyMainKeyboard() *gogram.InlineKeyboard {
	return gogram.NewInlineKeyboard().
		Row(gogram.CallbackButton("Privacy Policy", "privacyPolicy_")).
		Row(gogram.CallbackButton("Retrieve data", "privacyRetrieve_"), gogram.CallbackButton("Delete data", "privacyDelete_")).
		Row(gogram.CallbackButton("Cancel", "privacyCancel_"))
}

// privacyPolicyKeyboard lists the five categories; current (a key, or "")
// is shown dotted and inert, and a Back button is added on sub-pages.
func privacyPolicyKeyboard(current string) *gogram.InlineKeyboard {
	kb := gogram.NewInlineKeyboard()
	for _, c := range privacyCategories {
		if c.key == current {
			kb.Row(gogram.CallbackButton("• "+c.label+" •", "privacyCategoryNOOP_"))
			continue
		}
		kb.Row(gogram.CallbackButton(c.label, "privacyCategory"+c.key+"_"))
	}
	if current != "" {
		kb.Row(gogram.CallbackButton("Back", "privacyPolicy_"))
	}
	return kb
}

func privacyDeleteKeyboard() *gogram.InlineKeyboard {
	return gogram.NewInlineKeyboard().
		Row(gogram.CallbackButton("Yes, delete all my data.", "privacyDeleteConfirm_")).
		Row(gogram.CallbackButton("No, I changed my mind!", "privacyCancel_"))
}

func donateKeyboard(withCrypto bool) *gogram.InlineKeyboard {
	kb := gogram.NewInlineKeyboard()
	if withCrypto {
		return kb.Row(gogram.URLButton("Github Sponsors", donateLink), gogram.CallbackButton("Cryptocurrency", "donate_crypto"))
	}
	return kb.Row(gogram.URLButton("Github Sponsors", donateLink))
}

// privacyReport is the JSON document sent by "Retrieve data".
func privacyReport(ud interface{}) ([]byte, error) {
	return json.MarshalIndent(ud, "", "  ")
}

func registerPrivacy(b *core.Bot) {
	b.OnCommand("privacy", func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ChatID < 0 {
			m.Reply(ctx, "Contact me in PM to see the privacy policy.")
			return
		}
		htmlReply(ctx, m, privacyIntro, privacyMainKeyboard())
	})
	b.OnCommand("donate", func(ctx context.Context, m *gogram.Message, _ string) {
		htmlReplyNoPreview(ctx, m, donateIntro, donateKeyboard(true))
	})

	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		edit := func(text string, kb *gogram.InlineKeyboard) {
			opts := []gogram.SendOption{gogram.Parse("html"), gogram.DisablePreview()}
			if kb != nil {
				opts = append(opts, gogram.Markup(kb.Object()))
			}
			b.EditMessage(ctx, q.ChatID, q.MessageID, text, opts...)
		}
		data := string(q.Data)
		switch {
		case data == "donate_crypto":
			edit(donateCrypto, donateKeyboard(false))
		case data == "privacyPolicy_":
			edit(privacyPolicyIntro, privacyPolicyKeyboard(""))
		case data == "privacyCategoryNOOP_":
		case strings.HasPrefix(data, "privacyCategory"):
			key := strings.TrimSuffix(strings.TrimPrefix(data, "privacyCategory"), "_")
			for _, c := range privacyCategories {
				if c.key == key {
					edit(c.text, privacyPolicyKeyboard(key))
				}
			}
		case data == "privacyRetrieve_":
			last := b.Store.LastRetrieved(q.FromID)
			if last != 0 && time.Since(time.Unix(last, 0)) < retrieveCooldown {
				edit(privacyCooldown, nil)
				break
			}
			edit(privacyGenerating, nil)
			report, err := privacyReport(b.Store.UserData(q.FromID))
			if err != nil {
				edit("Something went wrong building your data log.", nil)
				break
			}
			name := fmt.Sprintf("%d.txt", q.FromID)
			caption := fmt.Sprintf("privacy data report for %s (%d), in JSON format.", userDisplayName(ctx, b, q.FromID), q.FromID)
			if _, err := b.SendDocument(ctx, q.ChatID, report, caption,
				[]gogram.DocumentOption{gogram.FileName(name), gogram.MimeType("text/plain")}); err != nil {
				logf("privacy report to %d failed: %v", q.ChatID, err)
				edit("Something went wrong sending your data log.", nil)
				break
			}
			_ = b.Store.SetRetrieved(q.FromID, time.Now().Unix())
			edit(privacyPolicyIntro, privacyPolicyKeyboard(""))
		case data == "privacyDelete_":
			edit(privacyDeleteConfirm, privacyDeleteKeyboard())
		case data == "privacyDeleteConfirm_":
			if err := b.Store.DeleteUserData(q.FromID); err != nil {
				edit("Something went wrong deleting your data.", nil)
				break
			}
			edit(privacyDeleted, nil)
		case data == "privacyCancel_":
			b.DeleteMessages(ctx, q.ChatID, q.MessageID)
		}
		q.Answer(ctx, "", false)
	}, "privacy", "donate_")
}

// userDisplayName is the user's full name, falling back to their id.
func userDisplayName(ctx context.Context, b *core.Bot, id int64) string {
	if u, err := b.GetUser(ctx, id); err == nil && u != nil {
		if n := strings.TrimSpace(u.FirstName + " " + u.LastName); n != "" {
			return n
		}
	}
	return fmt.Sprint(id)
}
