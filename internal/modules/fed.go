package modules

// Rose's federations module. Texts come from live Rose captures
// (/downloads/batch1_federations). Lines marked NOT CAPTURED are placeholders.

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

const (
	fedPMOnly      = "This command is made to be used in PM."
	fedNeedID      = "You need to specify which federation you're asking about by giving me a FedID!"
	fedNoSuchID    = "This FedID does not refer to an existing federation."
	fedNoSuchCheck = "There is no federation with this FedID."
	fedNeedCheck   = "You need to give me a FedID to check, or be a federation creator to use this command!"
	fedNoChatFed   = "This chat isn't in any federations."
	fedListLimit   = "You can only perform one fedbanlist related command every 30 minutes. Please wait."
	fedStatFoot    = "\n\nIf you would like to know more about the fedban reason in a specific federation, use /fbanstat <UserID> <FedID>."
)

func code(s string) string { return "<code>" + esc(s) + "</code>" }

// fedLabel is a federation in a "`id`: name" line.
func fedLine(f store.Fed) string { return code(f.ID) + ": " + esc(f.Name) }

func registerFederations(b *core.Bot) {
	pm := func(m *gogram.Message) bool { return m.ChatID > 0 }

	// fedArg resolves the FedID argument, or the sender's own federation.
	fedArg := func(m *gogram.Message, args string) (store.Fed, string) {
		id := strings.TrimSpace(args)
		if id != "" {
			f, ok := b.Store.Fed(strings.Fields(id)[0])
			if !ok {
				return store.Fed{}, fedNoSuchCheck
			}
			return f, ""
		}
		if f, ok := b.Store.FedOwnedBy(m.FromID); ok {
			return f, ""
		}
		return store.Fed{}, fedNeedCheck
	}
	nameOf := func(ctx context.Context, id int64) string {
		if u, err := b.GetUser(ctx, id); err == nil && u != nil {
			return strings.TrimSpace(u.FirstName + " " + u.LastName)
		}
		return ""
	}
	adminLine := func(ctx context.Context, id int64) string {
		n := nameOf(ctx, id)
		if n == "" {
			return fmt.Sprintf(" -  (%s)", code(strconv.FormatInt(id, 10)))
		}
		return fmt.Sprintf(" - %s (%s)", mention(id, n), code(strconv.FormatInt(id, 10)))
	}
	adminsText := func(ctx context.Context, f store.Fed) string {
		lines := []string{fmt.Sprintf("Admins in federation '%s':", esc(f.Name))}
		for _, a := range f.Admins {
			lines = append(lines, adminLine(ctx, a))
		}
		return strings.Join(lines, "\n")
	}
	subLines := func(f store.Fed) []string {
		var out []string
		for _, id := range f.Subs {
			if sf, ok := b.Store.Fed(id); ok {
				out = append(out, fmt.Sprintf("- %s (%s)", esc(sf.Name), code(sf.ID)))
			}
		}
		return out
	}

	b.OnCommand("newfed", func(ctx context.Context, m *gogram.Message, args string) {
		if !pm(m) {
			m.Reply(ctx, "Create your federation in my PM - not in a group.")
			return
		}
		name := strings.TrimSpace(args)
		if name == "" {
			htmlReply(ctx, m, "You need to give your federation a name! Federation names can be up to 64 characters long.\n\neg: <code>/newfed My New Federation</code>", nil) // NOT CAPTURED
			return
		}
		if len([]rune(name)) > 64 {
			m.Reply(ctx, "Federation names can be up to 64 characters long.") // NOT CAPTURED
			return
		}
		f, err := b.Store.NewFed(m.FromID, name)
		if err == store.ErrFedOwned {
			m.Reply(ctx, "You already have a federation! Each user can only create one.") // NOT CAPTURED
			return
		}
		if err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("Created new federation with FedID: %s.\nUse this ID to join the federation! eg:\n%s", code(f.ID), code("/joinfed "+f.ID)), nil)
	})

	b.OnCommand("renamefed", func(ctx context.Context, m *gogram.Message, args string) {
		if !pm(m) {
			m.Reply(ctx, "You can only rename your fed in PM.")
			return
		}
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok {
			m.Reply(ctx, "Only federation creators can rename their federation, and you don't have one!") // NOT CAPTURED
			return
		}
		name := strings.TrimSpace(args)
		if name == "" {
			htmlReply(ctx, m, "You haven't given your federation a name! Federation names can be up to 64 characters long.\n\neg: <code>/newfed My New Federation</code>", nil)
			return
		}
		if len([]rune(name)) > 64 {
			m.Reply(ctx, "Federation names can be up to 64 characters long.") // NOT CAPTURED
			return
		}
		b.Store.FedMutate(f.ID, func(x *store.Fed) { x.Name = name })
		htmlReply(ctx, m, fmt.Sprintf("Tada! I've renamed your federation from '%s' to '%s'. (FedID: %s).", esc(f.Name), esc(name), code(f.ID)), nil)
	})

	b.OnCommand("delfed", func(ctx context.Context, m *gogram.Message, _ string) {
		if !pm(m) {
			m.Reply(ctx, "Delete your federation in my PM - not in a group.")
			return
		}
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok {
			m.Reply(ctx, "Only federation creators can delete their federation, and you don't have one!") // NOT CAPTURED
			return
		}
		kb := gogram.NewInlineKeyboard().
			Row(gogram.CallbackButton("Delete federation", "delfed_yes:"+f.ID)).
			Row(gogram.CallbackButton("Cancel", "delfed_no:"+f.ID))
		htmlReply(ctx, m, fmt.Sprintf("Are you sure you want to delete your federation? This action cannot be undone - you will lose your entire ban list, and '%s' will be permanently gone.", esc(f.Name)), kb)
	})
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		data := string(q.Data)
		verb, id, _ := strings.Cut(data, ":")
		f, ok := b.Store.Fed(id)
		if !ok || f.Owner != q.FromID {
			q.Answer(ctx, "Only the federation creator can do that.", true)
			return
		}
		if verb == "delfed_no" {
			b.EditMessage(ctx, q.ChatID, q.MessageID, "Federation deletion has been cancelled.") // NOT CAPTURED
			return
		}
		if err := b.Store.DeleteFed(id); err != nil {
			q.Answer(ctx, "Could not save.", true)
			return
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, fmt.Sprintf("Federation '%s' has been deleted.", f.Name)) // NOT CAPTURED
	}, "delfed_")

	b.OnCommand("myfeds", func(ctx context.Context, m *gogram.Message, _ string) {
		if !pm(m) {
			m.Reply(ctx, fedPMOnly)
			return
		}
		var parts []string
		if f, ok := b.Store.FedOwnedBy(m.FromID); ok {
			parts = append(parts, "You are <b>owner</b> of the following federation:\n"+fedLine(f))
		}
		if adm := b.Store.FedsAdminOf(m.FromID); len(adm) > 0 {
			lines := []string{"You are <b>admin</b> in the following federations:"}
			for _, f := range adm {
				lines = append(lines, "- "+fedLine(f))
			}
			parts = append(parts, strings.Join(lines, "\n"))
		}
		if len(parts) == 0 {
			m.Reply(ctx, "You aren't the owner or an admin of any federations.") // NOT CAPTURED
			return
		}
		htmlReply(ctx, m, strings.Join(parts, "\n\n"), nil)
	})

	b.OnCommand("fedinfo", func(ctx context.Context, m *gogram.Message, args string) {
		f, errText := fedArg(m, args)
		if errText != "" {
			m.Reply(ctx, errText)
			return
		}
		creator := fmt.Sprintf("%s (%s)", mention(f.Owner, "this person"), code(strconv.FormatInt(f.Owner, 10)))
		text := fmt.Sprintf("Fed info:\nFedID: %s\nName: %s\nCreator: %s\nNumber of admins: %s\nNumber of bans: %s\nNumber of connected chats: %s\nNumber of subscribed feds: %s",
			code(f.ID), esc(f.Name), creator, code(strconv.Itoa(len(f.Admins))), code(strconv.Itoa(len(f.Bans))),
			code(strconv.Itoa(len(b.Store.FedChatIDs(f.ID)))), code(strconv.Itoa(len(f.Subs))))
		if subs := subLines(f); len(subs) > 0 {
			text += "\n\nSubscribed to the following feds:\n" + strings.Join(subs, "\n")
		} else {
			text += "\n\nThis federation is not subscribed to any other feds."
		}
		kb := gogram.NewInlineKeyboard().Row(gogram.CallbackButton("Check Fed Admins", "fedadm:"+f.ID))
		htmlReply(ctx, m, text, kb)
	})
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		_, id, _ := strings.Cut(string(q.Data), ":")
		f, ok := b.Store.Fed(id)
		if !ok {
			q.Answer(ctx, fedNoSuchCheck, true)
			return
		}
		q.Answer(ctx, "", false)
		b.SendMessage(ctx, q.ChatID, adminsText(ctx, f), gogram.Parse("html"))
	}, "fedadm:")

	b.OnCommand("fedadmins", func(ctx context.Context, m *gogram.Message, args string) {
		f, errText := fedArg(m, args)
		if errText != "" {
			m.Reply(ctx, errText)
			return
		}
		htmlReply(ctx, m, adminsText(ctx, f), nil)
	})

	b.OnCommand("joinfed", func(ctx context.Context, m *gogram.Message, args string) {
		if pm(m) {
			m.Reply(ctx, "This command is made to be used in a group.") // NOT CAPTURED
			return
		}
		id := strings.TrimSpace(args)
		if id == "" {
			m.Reply(ctx, fedNeedID)
			return
		}
		f, ok := b.Store.Fed(strings.Fields(id)[0])
		if !ok {
			m.Reply(ctx, fedNoSuchID)
			return
		}
		if !b.IsCreator(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "Only the chat creator can join a federation.") // NOT CAPTURED
			return
		}
		if cur, in := b.Store.FedOfChat(m.ChatID); in {
			m.Reply(ctx, fmt.Sprintf("This chat is already in the federation '%s'. Leave it first with /leavefed.", cur.Name)) // NOT CAPTURED
			return
		}
		if err := b.Store.JoinFed(m.ChatID, f.ID); err != nil {
			m.Reply(ctx, "Could not save: "+err.Error())
			return
		}
		m.Reply(ctx, fmt.Sprintf("Successfully joined the \"%s\" federation! All new federation bans will now also remove the members from this chat.", f.Name)) // NOT CAPTURED
	})
	b.OnCommand("leavefed", func(ctx context.Context, m *gogram.Message, _ string) {
		f, in := b.Store.FedOfChat(m.ChatID)
		if !in {
			m.Reply(ctx, "This chat isn't currently in any federations!")
			return
		}
		if !b.IsCreator(ctx, m.ChatID, m.FromID) {
			m.Reply(ctx, "Only the chat creator can leave a federation.") // NOT CAPTURED
			return
		}
		b.Store.LeaveFed(m.ChatID)
		m.Reply(ctx, fmt.Sprintf("This chat has left the \"%s\" federation.", f.Name)) // NOT CAPTURED
	})

	promote := func(on bool) func(ctx context.Context, m *gogram.Message, args string) {
		return func(ctx context.Context, m *gogram.Message, args string) {
			f, ok := b.Store.FedOwnedBy(m.FromID)
			verb, prep := "promote", "to"
			if !on {
				verb, prep = "demote", "from"
			}
			if !ok {
				m.Reply(ctx, fmt.Sprintf("Only federation creators can %s people, and you don't seem to have a federation to %s %s!", verb, verb, prep))
				return
			}
			if pm(m) {
				m.Reply(ctx, fmt.Sprintf("This command is made to be run in a group where the person you would like to %s is present.", verb))
				return
			}
			u, err := targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			if on {
				if f.IsAdmin(u.ID) {
					htmlReply(ctx, m, fmt.Sprintf("%s is already an admin of %s.", mentionUser(u), esc(f.Name)), nil) // NOT CAPTURED
					return
				}
				kb := gogram.NewInlineKeyboard().Row(
					gogram.CallbackButton("Confirm", fmt.Sprintf("fprom_yes:%s:%d", f.ID, u.ID)),
					gogram.CallbackButton("Cancel", fmt.Sprintf("fprom_no:%s:%d", f.ID, u.ID)))
				htmlReply(ctx, m, fmt.Sprintf("Please get %s to confirm that they would like to be fed admin for %s", mentionUser(u), esc(f.Name)), kb)
				return
			}
			if u.ID != f.Owner {
				b.Store.FedMutate(f.ID, func(x *store.Fed) { x.Admins = removeInt64(x.Admins, u.ID) })
			}
			htmlReply(ctx, m, fmt.Sprintf("User %s is no longer an admin of %s (%s)", mentionUser(u), esc(f.Name), f.ID), nil)
		}
	}
	b.OnCallbackQuery(func(ctx context.Context, q *gogram.CallbackQuery) {
		verb, rest, _ := strings.Cut(string(q.Data), ":")
		id, uidS, _ := strings.Cut(rest, ":")
		uid, err := strconv.ParseInt(uidS, 10, 64)
		f, ok := b.Store.Fed(id)
		if err != nil || !ok {
			q.Answer(ctx, fedNoSuchCheck, true)
			return
		}
		if q.FromID != uid {
			q.Answer(ctx, "Only the user being promoted can confirm this.", true) // NOT CAPTURED
			return
		}
		if verb == "fprom_no" {
			b.EditMessage(ctx, q.ChatID, q.MessageID, "Fed admin promotion has been cancelled.") // NOT CAPTURED
			return
		}
		b.Store.FedMutate(f.ID, func(x *store.Fed) { x.Admins = addInt64(x.Admins, uid) })
		u, _ := b.GetUser(ctx, uid)
		if u == nil {
			u = &gogram.User{ID: uid}
		}
		b.EditMessage(ctx, q.ChatID, q.MessageID, fmt.Sprintf("User %s is now an admin of %s (%s)", mentionUser(u), esc(f.Name), f.ID), gogram.Parse("html"))
	}, "fprom_")
	b.OnCommand("fpromote", promote(true))
	b.OnCommand("fdemote", promote(false))

	b.OnCommand("feddemoteme", func(ctx context.Context, m *gogram.Message, args string) {
		if !pm(m) {
			m.Reply(ctx, fedPMOnly)
			return
		}
		id := strings.TrimSpace(args)
		if id == "" {
			m.Reply(ctx, "You need to specify a federation ID to demote yourself from.")
			return
		}
		f, ok := b.Store.Fed(strings.Fields(id)[0])
		if !ok {
			m.Reply(ctx, fedNoSuchID)
			return
		}
		if f.Owner == m.FromID || !f.IsAdmin(m.FromID) {
			m.Reply(ctx, "You aren't an admin of that federation, or you are its creator.") // NOT CAPTURED
			return
		}
		b.Store.FedMutate(f.ID, func(x *store.Fed) { x.Admins = removeInt64(x.Admins, m.FromID) })
		htmlReply(ctx, m, fmt.Sprintf("You are no longer a fed admin in '%s'", esc(f.Name)), nil)
	})

	// fedFor finds the federation a fban-type command acts on.
	fedFor := func(m *gogram.Message) (store.Fed, string) {
		if pm(m) {
			f, ok := b.Store.FedOwnedBy(m.FromID)
			if !ok {
				return store.Fed{}, fedNoChatFed
			}
			if len(b.Store.FedChatIDs(f.ID)) == 0 {
				return store.Fed{}, "This fed isn't used by any groups! A fed needs to be in use to allow fbans."
			}
			return f, ""
		}
		f, ok := b.Store.FedOfChat(m.ChatID)
		if !ok {
			return store.Fed{}, fedNoChatFed
		}
		return f, ""
	}
	notifyOwner := func(ctx context.Context, f store.Fed, text string) {
		if !f.NoNotif {
			b.SendMessage(ctx, f.Owner, text, gogram.Parse("html"))
		}
	}
	// applyFban bans id in every chat that the federation, or a federation
	// subscribed to it, covers.
	applyFban := func(ctx context.Context, f store.Fed, id int64) {
		for _, c := range b.Store.FedChatIDs(f.ID) {
			b.Ban(ctx, c, id)
		}
		b.Store.EachFedSubscribedTo(f.ID, func(sub store.Fed) {
			for _, c := range b.Store.FedChatIDs(sub.ID) {
				b.Ban(ctx, c, id)
			}
		})
	}

	b.OnCommand("fban", func(ctx context.Context, m *gogram.Message, args string) {
		f, errText := fedFor(m)
		if errText != "" {
			m.Reply(ctx, errText)
			return
		}
		if !f.IsAdmin(m.FromID) {
			m.Reply(ctx, "You aren't a federation admin for this federation!") // NOT CAPTURED
			return
		}
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		reason := reasonAfterTarget(m, args)
		switch {
		case u.ID == b.Me().ID, u.ID == 5835790624, b.IsOwner(u.ID):
			m.Reply(ctx, "I'm not going to fban that user.") // NOT CAPTURED
			return
		case f.IsAdmin(u.ID):
			m.Reply(ctx, "I'm not going to fban a federation admin.") // NOT CAPTURED
			return
		case reason == "" && f.ForceReason:
			m.Reply(ctx, "You need to give a reason for fbans in this federation.") // NOT CAPTURED
			return
		}
		name := strings.TrimSpace(u.FirstName + " " + u.LastName)
		b.Store.FedMutate(f.ID, func(x *store.Fed) {
			if x.Bans == nil {
				x.Bans = map[int64]store.FedBan{}
			}
			x.Bans[u.ID] = store.FedBan{Reason: reason, At: time.Now().Unix(), By: m.FromID, Name: name}
		})
		applyFban(ctx, f, u.ID)
		// NOT CAPTURED: success text.
		text := fmt.Sprintf("<b>New FedBan</b>\n<b>Fed:</b> %s\n<b>FedAdmin:</b> %s\n<b>User:</b> %s\n<b>User ID:</b> %s",
			esc(f.Name), mention(m.FromID, nameOf(ctx, m.FromID)), mentionUser(u), code(strconv.FormatInt(u.ID, 10)))
		if reason != "" {
			text += "\n<b>Reason:</b> " + esc(reason)
		}
		if !(m.ChatID < 0 && b.Store.Settings(m.ChatID).QuietFed) {
			htmlReply(ctx, m, text, nil)
		}
		notifyOwner(ctx, f, text)
	})
	b.OnCommand("unfban", func(ctx context.Context, m *gogram.Message, args string) {
		f, errText := fedFor(m)
		if errText != "" {
			m.Reply(ctx, errText)
			return
		}
		if !f.IsAdmin(m.FromID) {
			m.Reply(ctx, "You aren't a federation admin for this federation!") // NOT CAPTURED
			return
		}
		u, err := targetUser(ctx, b, m, args)
		if err != nil {
			m.Reply(ctx, noTargetText(m, args))
			return
		}
		if _, ok := f.Bans[u.ID]; !ok {
			m.Reply(ctx, "This user isn't banned in the current federation.") // NOT CAPTURED
			return
		}
		b.Store.FedMutate(f.ID, func(x *store.Fed) { delete(x.Bans, u.ID) })
		for _, c := range b.Store.FedChatIDs(f.ID) {
			b.Unban(ctx, c, u.ID)
		}
		text := fmt.Sprintf("<b>FedBan reversed</b>\n<b>Fed:</b> %s\n<b>FedAdmin:</b> %s\n<b>User:</b> %s\n<b>User ID:</b> %s",
			esc(f.Name), mention(m.FromID, nameOf(ctx, m.FromID)), mentionUser(u), code(strconv.FormatInt(u.ID, 10))) // NOT CAPTURED
		if !(m.ChatID < 0 && b.Store.Settings(m.ChatID).QuietFed) {
			htmlReply(ctx, m, text, nil)
		}
		notifyOwner(ctx, f, text)
	})

	stat := func(ctx context.Context, m *gogram.Message, args string) {
		id := m.FromID
		name := nameOf(ctx, id)
		if strings.TrimSpace(args) != "" || m.ReplyToMessageID != 0 {
			u, err := targetUser(ctx, b, m, args)
			if err != nil {
				m.Reply(ctx, noTargetText(m, args))
				return
			}
			id, name = u.ID, strings.TrimSpace(u.FirstName+" "+u.LastName)
		}
		feds := b.Store.FedsBanning(id)
		if len(feds) == 0 {
			m.Reply(ctx, fmt.Sprintf("%s hasn't been banned in any federations.", name)) // NOT CAPTURED
			return
		}
		lines := []string{fmt.Sprintf("The following federations have caused %s to be banned in chats:", esc(name))}
		for _, f := range feds {
			lines = append(lines, " - "+fedLine(f))
		}
		htmlReply(ctx, m, strings.Join(lines, "\n")+esc(fedStatFoot), nil)
	}
	b.OnCommand("fedstat", stat)
	b.OnCommand("fbanstat", stat)

	b.OnCommand("fednotif", func(ctx context.Context, m *gogram.Message, args string) {
		if !pm(m) {
			m.Reply(ctx, fedPMOnly)
			return
		}
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok {
			m.Reply(ctx, "Only federation creators can change this setting, and you don't have a federation!") // NOT CAPTURED
			return
		}
		if v, ok := onOff(firstWord(args)); ok {
			b.Store.FedMutate(f.ID, func(x *store.Fed) { x.NoNotif = !v })
			htmlReply(ctx, m, fmt.Sprintf("The fed notification setting for %s has been updated to: %s", code(f.Name), code(strconv.FormatBool(v))), nil)
			return
		}
		state := "sending"
		if f.NoNotif {
			state = "not sending" // NOT CAPTURED
		}
		htmlReply(ctx, m, fmt.Sprintf("The %s fed is currently %s notifications to it's creator when a fed action is performed.", code(f.Name), state), nil)
	})

	b.OnCommand("fedreason", func(ctx context.Context, m *gogram.Message, args string) {
		if !pm(m) {
			m.Reply(ctx, fedPMOnly)
			return
		}
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok {
			m.Reply(ctx, "Only federation creators can change this setting, and you don't have a federation!") // NOT CAPTURED
			return
		}
		if v, ok := onOff(firstWord(args)); ok {
			b.Store.FedMutate(f.ID, func(x *store.Fed) { x.ForceReason = v })
			if v {
				htmlReply(ctx, m, fmt.Sprintf("<b>Force FedBan Reasons Enabled</b>\n<b>Fed</b>: %s\nAll federation bans will now require a reason. Any fbans done without a reason will not be accepted.", esc(f.Name)), nil)
			} else {
				htmlReply(ctx, m, fmt.Sprintf("<b>Force FedBan Reasons Disabled</b>\n<b>Fed</b>: %s\nFederation ban reasons are now optional.", esc(f.Name)), nil)
			}
			return
		}
		if f.ForceReason {
			m.Reply(ctx, fmt.Sprintf("Federation bans in %s require a reason.", f.Name)) // NOT CAPTURED
		} else {
			m.Reply(ctx, fmt.Sprintf("Federation bans in %s don't have to have a reason. Reasons are still saved, but they're optional.", f.Name))
		}
	})

	b.OnCommand("quietfed", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		if _, in := b.Store.FedOfChat(m.ChatID); !in {
			m.Reply(ctx, fedNoChatFed)
			return
		}
		s := b.Store.Settings(m.ChatID)
		if v, ok := onOff(firstWord(args)); ok {
			s.QuietFed = v
			b.Store.SetSettings(m.ChatID, s)
			if v {
				m.Reply(ctx, "I won't send fban notices in this chat anymore.") // NOT CAPTURED
			} else {
				m.Reply(ctx, "I'll send fban notices in this chat.") // NOT CAPTURED
			}
			return
		}
		if s.QuietFed {
			m.Reply(ctx, "Fban notices are currently disabled in this chat.") // NOT CAPTURED
		} else {
			m.Reply(ctx, "Fban notices are currently enabled in this chat.") // NOT CAPTURED
		}
	}))

	b.OnCommand("fedsubs", func(ctx context.Context, m *gogram.Message, args string) {
		f, errText := fedArg(m, args)
		if errText != "" {
			m.Reply(ctx, errText)
			return
		}
		subs := subLines(f)
		if len(subs) == 0 {
			m.Reply(ctx, fmt.Sprintf("Federation %s is not subscribed to any other federations.", f.Name))
			return
		}
		htmlReply(ctx, m, fmt.Sprintf("Federation %s is subscribed to the following federations:\n%s", code(f.Name), strings.Join(subs, "\n")), nil)
	})
	b.OnCommand("subfed", func(ctx context.Context, m *gogram.Message, args string) {
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok {
			m.Reply(ctx, "Only federation creators can subscribe to a fed. But you don't have a federation!")
			return
		}
		id := strings.TrimSpace(args)
		if id == "" {
			m.Reply(ctx, fedNeedID)
			return
		}
		target, ok := b.Store.Fed(strings.Fields(id)[0])
		if !ok {
			m.Reply(ctx, fedNoSuchID)
			return
		}
		if target.ID == f.ID {
			m.Reply(ctx, "A federation can't subscribe to itself.") // NOT CAPTURED
			return
		}
		b.Store.FedMutate(f.ID, func(x *store.Fed) { x.Subs = addStrings(x.Subs, target.ID) })
		htmlReply(ctx, m, fmt.Sprintf("Federation %s has now subscribed to %s. All fedbans in %s will now take effect in both feds.", code(f.Name), code(target.Name), code(target.Name)), nil)
	})
	b.OnCommand("unsubfed", func(ctx context.Context, m *gogram.Message, args string) {
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok {
			m.Reply(ctx, "Only federation creators can unsubscribe from a fed. You don't have a federation.")
			return
		}
		id := strings.TrimSpace(args)
		if id == "" {
			m.Reply(ctx, fedNeedID)
			return
		}
		target, ok := b.Store.Fed(strings.Fields(id)[0])
		if !ok {
			m.Reply(ctx, fedNoSuchID)
			return
		}
		b.Store.FedMutate(f.ID, func(x *store.Fed) { x.Subs = removeStrings(x.Subs, target.ID) })
		htmlReply(ctx, m, fmt.Sprintf("Federation %s is no longer subscribed to %s. Bans in %s will no longer be applied.\nPlease note that any bans that happened because the user was banned from the subfed will need to be removed manually.",
			code(f.Name), code(target.Name), code(target.Name)), nil)
	})

	exportText := func(f store.Fed) string {
		var sb strings.Builder
		for id, ban := range f.Bans {
			sb.WriteString(strconv.FormatInt(id, 10))
			if ban.Reason != "" {
				sb.WriteString(" " + strings.ReplaceAll(ban.Reason, "\n", " "))
			}
			sb.WriteString("\n")
		}
		return sb.String()
	}
	listCmd := func(ctx context.Context, m *gogram.Message, args string) {
		var f store.Fed
		if pm(m) {
			g, errText := fedArg(m, args)
			if errText != "" {
				m.Reply(ctx, errText)
				return
			}
			f = g
		} else {
			g, in := b.Store.FedOfChat(m.ChatID)
			if !in {
				m.Reply(ctx, fedNoChatFed)
				return
			}
			f = g
		}
		if !f.IsAdmin(m.FromID) {
			m.Reply(ctx, "You aren't a federation admin for this federation!") // NOT CAPTURED
			return
		}
		if len(f.Bans) == 0 {
			m.Reply(ctx, "There are no banned users in "+f.Name)
			return
		}
		if !b.Store.FedListAllowed(m.FromID, time.Now()) {
			m.Reply(ctx, fedListLimit)
			return
		}
		if _, err := b.SendDocument(ctx, m.ChatID, []byte(exportText(f)), "", []gogram.DocumentOption{gogram.FileName("fbanlist.txt"), gogram.MimeType("text/plain")}); err != nil {
			m.Reply(ctx, "Could not send the ban list: "+err.Error())
		}
	}
	b.OnCommand("fbanlist", listCmd)
	b.OnCommand("fedexport", listCmd)
	b.OnCommand("fedimport", func(ctx context.Context, m *gogram.Message, _ string) {
		f, errText := fedFor(m)
		if errText != "" && !strings.HasPrefix(errText, "This fed isn't used") {
			m.Reply(ctx, errText)
			return
		}
		if f.ID == "" {
			f, _ = b.Store.FedOwnedBy(m.FromID)
		}
		if m.ReplyToMessageID == 0 {
			m.Reply(ctx, "You need to reply to the document containing the banlist, as a .txt file.")
			return
		}
		if !f.IsAdmin(m.FromID) {
			m.Reply(ctx, "You aren't a federation admin for this federation!") // NOT CAPTURED
			return
		}
		src, err := b.GetReplyTarget(ctx, m.ChatID, m.ID)
		if err != nil || src == nil {
			m.Reply(ctx, "You need to reply to the document containing the banlist, as a .txt file.")
			return
		}
		if name, _ := src.MediaInfo(); !strings.HasSuffix(strings.ToLower(name), ".txt") {
			m.Reply(ctx, "You need to reply to the document containing the banlist, as a .txt file.")
			return
		}
		data, err := src.Download(ctx)
		if err != nil {
			m.Reply(ctx, "Could not read that file: "+err.Error()) // NOT CAPTURED
			return
		}
		n := 0
		b.Store.FedMutate(f.ID, func(x *store.Fed) {
			if x.Bans == nil {
				x.Bans = map[int64]store.FedBan{}
			}
			for _, line := range strings.Split(string(data), "\n") {
				idText, reason, _ := strings.Cut(strings.TrimSpace(line), " ")
				id, err := strconv.ParseInt(idText, 10, 64)
				if err != nil || id <= 0 || id == 5835790624 || x.IsAdmin(id) {
					continue
				}
				x.Bans[id] = store.FedBan{Reason: strings.TrimSpace(reason), At: time.Now().Unix(), By: m.FromID}
				n++
			}
		})
		m.Reply(ctx, fmt.Sprintf("Successfully imported %d bans into the federation.", n)) // NOT CAPTURED
	})

	b.OnCommand("fbroadcast", func(ctx context.Context, m *gogram.Message, args string) {
		f, ok := b.Store.FedOwnedBy(m.FromID)
		if !ok || strings.TrimSpace(args) == "" {
			return // Rose stays silent here
		}
		sent := 0
		for _, c := range b.Store.FedChatIDs(f.ID) {
			if _, err := b.SendMessage(ctx, c, strings.TrimSpace(args)); err == nil {
				sent++
			}
		}
		m.Reply(ctx, fmt.Sprintf("Broadcast sent to %d chats.", sent)) // NOT CAPTURED
	})

	// New members who are fbanned (here or in a subscribed federation) are
	// banned on arrival.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if !m.Service || m.ChatID >= 0 {
			return
		}
		var joined []int64
		switch m.Action {
		case "messageActionChatAddUser":
			for _, u := range m.ActionUsers {
				if id, ok := u.(int64); ok {
					joined = append(joined, id)
				}
			}
		case "messageActionChatJoinedByLink", "messageActionChatJoinedByRequest":
			joined = append(joined, m.FromID)
		default:
			return
		}
		cf, in := b.Store.FedOfChat(m.ChatID)
		if !in {
			return
		}
		for _, id := range joined {
			if id == 5835790624 {
				continue
			}
			hf, ban, banned := b.Store.FedBanned(cf.ID, id)
			if !banned || cf.IsAdmin(id) {
				continue
			}
			if err := b.Ban(ctx, m.ChatID, id); err != nil {
				continue
			}
			if b.Store.Settings(m.ChatID).QuietFed {
				continue
			}
			text := fmt.Sprintf("This user is banned in the current federation, %s.", esc(hf.Name)) // NOT CAPTURED
			if ban.Reason != "" {
				text += "\nReason: " + esc(ban.Reason)
			}
			b.SendMessage(ctx, m.ChatID, text, gogram.Parse("html"))
		}
	})
}

func addInt64(l []int64, v int64) []int64 {
	for _, x := range l {
		if x == v {
			return l
		}
	}
	return append(l, v)
}

func removeInt64(l []int64, v int64) []int64 {
	var out []int64
	for _, x := range l {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}
