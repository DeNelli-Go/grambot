package modules

// Cleaning (Rose clean_command + clean_service) and chat data export/reset.
// Status strings captured verbatim from live @MissRose_bot; the enable/disable
// acknowledgements were not captured and are marked "NOT CAPTURED".

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

// cleanCommandTypes are the /cleancommand categories.
var cleanCommandTypes = []string{"all", "admin", "user", "other"}

// cleanServiceTypes maps /cleanservice categories to a short explanation, in
// the order of Rose's Clean Service help page.
var cleanServiceTypes = []struct{ name, desc string }{
	{"all", "All service messages."},
	{"join", "When a new user joins, or is added. eg: 'X joined the chat'"},
	{"leave", "When a user leaves, or is removed. eg: 'X left the chat'"},
	{"other", "Miscellaneous items; such as chat boosts, successful telegram payments, proximity alerts, webapp messages, message auto deletion changes, or checklist updates."},
	{"photo", "When chat photos or chat backgrounds are changed."},
	{"pin", "When a new message is pinned. eg: 'X pinned a message'"},
	{"title", "When chat or topic titles are changed."},
	{"videochat", "When a video chat action occurs - eg starting, ending, scheduling, or adding members to the call."},
}

// adminCommands is the set cleaned by the "admin" category.
var adminCommands = map[string]bool{
	"ban": true, "unban": true, "kick": true, "tban": true,
	"mute": true, "tmute": true, "unmute": true, "warn": true, "resetwarns": true,
	"save": true, "clear": true, "filter": true, "stop": true,
	"lock": true, "unlock": true, "setwelcome": true, "welcome": true,
	"setrules": true, "clearrules": true, "setflood": true, "antiflood": true,
	"antiraid": true, "raidtime": true, "raidactiontime": true, "autoantiraid": true,
	"captcha": true, "captchas": true, "captchamode": true, "captchakick": true,
	"captchakicktime": true, "captchamutetime": true, "captcharules": true,
	"setcaptchatext": true, "resetcaptchatext": true,
	"addblacklist": true, "unblacklist": true, "disable": true, "enable": true,
	"setlang": true, "setlog": true, "unsetlog": true,
	"purge": true, "del": true, "promote": true, "demote": true,
	"connect": true, "addrss": true, "delrss": true, "gban": true, "ungban": true,
	"export": true, "import": true, "reset": true,
	"cleancommand": true, "keepcommand": true, "cleanservice": true,
	"keepservice": true, "nocleanservice": true,
}

// userCommands is the set cleaned by the "user" category. Anything registered
// that is in neither map falls under "other" only when it is not a known
// command at all; known-but-unclassified commands are treated as user ones.
var userCommands = map[string]bool{
	"id": true, "info": true, "get": true, "notes": true, "filters": true,
	"rules": true, "warns": true, "afk": true, "report": true, "ping": true,
	"users": true, "locks": true, "blacklist": true, "disabled": true,
	"rss": true, "adminlist": true, "gbanlist": true, "kickme": true,
	"echo": true, "help": true, "start": true,
	"connection": true, "disconnect": true, "reconnect": true,
	"cleancommandtypes": true, "cleanservicetypes": true, "locktypes": true,
}

func addStrings(cur []string, adds ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range append(append([]string{}, cur...), adds...) {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func removeStrings(cur []string, rem ...string) []string {
	drop := map[string]bool{}
	for _, v := range rem {
		drop[v] = true
	}
	var out []string
	for _, v := range cur {
		if !drop[v] {
			out = append(out, v)
		}
	}
	return out
}

func validTypes(args string, valid []string) ([]string, bool) {
	var out []string
	for _, t := range strings.Fields(strings.ToLower(args)) {
		ok := false
		for _, v := range valid {
			if t == v {
				ok = true
			}
		}
		if !ok {
			return nil, false
		}
		out = append(out, t)
	}
	return out, len(out) > 0
}

func registerCleaning(b *core.Bot) {
	b.OnCommand("cleancommand", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		st := b.Store.Settings(m.ChatID)
		types, ok := validTypes(args, cleanCommandTypes)
		if !ok {
			if len(st.CleanCommands) == 0 {
				m.Reply(ctx, fmt.Sprintf("Command cleaning is disabled in %s.", chatTitle(ctx, b, m.ChatID)))
				return
			}
			// NOT CAPTURED: enabled-types listing.
			m.Reply(ctx, fmt.Sprintf("Command cleaning is enabled for: %s in %s.", strings.Join(st.CleanCommands, ", "), chatTitle(ctx, b, m.ChatID)))
			return
		}
		st.CleanCommands = addStrings(st.CleanCommands, types...)
		if err := b.Store.SetSettings(m.ChatID, st); err != nil {
			logf("cleancommand save failed: %v", err)
		}
		// NOT CAPTURED: enable acknowledgement.
		m.Reply(ctx, fmt.Sprintf("I'll now be deleting %s commands in %s.", strings.Join(types, ", "), chatTitle(ctx, b, m.ChatID)))
	}))

	b.OnCommand("keepcommand", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		types, ok := validTypes(args, cleanCommandTypes)
		if !ok {
			if strings.TrimSpace(args) == "" {
				m.Reply(ctx, "Please specify which command types to clean")
				return
			}
			m.Reply(ctx, "Usage: /keepcommand <type> - one of: "+strings.Join(cleanCommandTypes, ", "))
			return
		}
		st := b.Store.Settings(m.ChatID)
		st.CleanCommands = removeStrings(st.CleanCommands, types...)
		if err := b.Store.SetSettings(m.ChatID, st); err != nil {
			logf("keepcommand save failed: %v", err)
		}
		// NOT CAPTURED: disable acknowledgement.
		m.Reply(ctx, fmt.Sprintf("I'll stop deleting %s commands in %s.", strings.Join(types, ", "), chatTitle(ctx, b, m.ChatID)))
	}))

	b.OnCommand("cleancommandtypes", func(ctx context.Context, m *gogram.Message, _ string) {
		m.Reply(ctx, "The following command types can be cleaned:\n"+
			"- all: Delete ALL commands sent to the group.\n"+
			"- admin: Delete any admin-only commands sent to the group (eg /ban, /mute, or any settings changes).\n"+
			"- user: Delete any user commands sent to the group (eg /id, /info, or /get). These commands will also be cleaned when admins use them.\n"+
			"- other: Delete any commands which aren't recognised as being valid Clara commands.")
	})

	b.OnCommand("cleanservice", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		st := b.Store.Settings(m.ChatID)
		a := strings.ToLower(strings.TrimSpace(args))
		if a == "" {
			if len(st.CleanServices) == 0 {
				m.Reply(ctx, fmt.Sprintf("Service messages are not being deleted in %s.", chatTitle(ctx, b, m.ChatID)))
				return
			}
			// NOT CAPTURED: enabled-types listing.
			m.Reply(ctx, fmt.Sprintf("Service messages being deleted in %s: %s.", chatTitle(ctx, b, m.ChatID), strings.Join(st.CleanServices, ", ")))
			return
		}
		if a == "no" || a == "off" {
			st.CleanServices = nil
			if err := b.Store.SetSettings(m.ChatID, st); err != nil {
				logf("cleanservice save failed: %v", err)
			}
			m.Reply(ctx, fmt.Sprintf("Service messages are not being deleted in %s.", chatTitle(ctx, b, m.ChatID)))
			return
		}
		if a == "yes" || a == "on" {
			a = "all"
		}
		types, ok := validTypes(a, serviceTypeNames())
		if !ok {
			m.Reply(ctx, "Usage: /cleanservice <type/yes/no/on/off> - see /cleanservicetypes for the available types.")
			return
		}
		st.CleanServices = addStrings(st.CleanServices, types...)
		if err := b.Store.SetSettings(m.ChatID, st); err != nil {
			logf("cleanservice save failed: %v", err)
		}
		// NOT CAPTURED: enable acknowledgement.
		m.Reply(ctx, fmt.Sprintf("I'll now be deleting %s service messages in %s.", strings.Join(types, ", "), chatTitle(ctx, b, m.ChatID)))
	}))

	keepService := func(ctx context.Context, m *gogram.Message, args string) {
		types, ok := validTypes(args, serviceTypeNames())
		if !ok && strings.TrimSpace(args) == "" {
			m.Reply(ctx, fmt.Sprintf("Service messages are not being deleted in %s.", chatTitle(ctx, b, m.ChatID)))
			return
		}
		if !ok {
			m.Reply(ctx, "Usage: /keepservice <type> - see /cleanservicetypes for the available types.")
			return
		}
		st := b.Store.Settings(m.ChatID)
		st.CleanServices = removeStrings(st.CleanServices, types...)
		if err := b.Store.SetSettings(m.ChatID, st); err != nil {
			logf("keepservice save failed: %v", err)
		}
		// NOT CAPTURED: disable acknowledgement.
		m.Reply(ctx, fmt.Sprintf("I'll stop deleting %s service messages in %s.", strings.Join(types, ", "), chatTitle(ctx, b, m.ChatID)))
	}
	b.OnCommand("keepservice", needAdmin(b, keepService))
	b.OnCommand("nocleanservice", needAdmin(b, keepService))

	b.OnCommand("cleanservicetypes", func(ctx context.Context, m *gogram.Message, _ string) {
		var sb strings.Builder
		sb.WriteString("Here is the list of supported service types:")
		for _, t := range cleanServiceTypes {
			sb.WriteString("\n- " + t.name + ": " + t.desc)
		}
		m.Reply(ctx, sb.String())
	})

	// Command cleaning: delete the triggering command message once handled.
	// Deleting first is safe; replies do not depend on the original message.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || m.Service || m.ChatID >= 0 || !strings.HasPrefix(m.Text, "/") {
			return
		}
		st := b.Store.Settings(m.ChatID)
		if len(st.CleanCommands) == 0 {
			return
		}
		name := strings.TrimPrefix(strings.Fields(m.Text)[0], "/")
		if i := strings.Index(name, "@"); i >= 0 {
			name = name[:i]
		}
		name = strings.ToLower(name)
		var kind string
		switch {
		case adminCommands[name]:
			kind = "admin"
		case userCommands[name]:
			kind = "user"
		default:
			kind = "other"
		}
		for _, t := range st.CleanCommands {
			if t == "all" || t == kind {
				if _, err := b.DeleteMessages(ctx, m.ChatID, m.ID); err != nil {
					logf("cleancommand delete in %d failed: %v", m.ChatID, err)
				}
				return
			}
		}
	})

	// Service cleaning: delete service messages of the configured types.
	b.OnMessage(func(ctx context.Context, m *gogram.Message) {
		if m.Out || !m.Service || m.ChatID >= 0 || m.Action == "" {
			return
		}
		st := b.Store.Settings(m.ChatID)
		if len(st.CleanServices) == 0 {
			return
		}
		kind := serviceKind(m.Action)
		for _, t := range st.CleanServices {
			if t == "all" || t == kind {
				if _, err := b.DeleteMessages(ctx, m.ChatID, m.ID); err != nil {
					logf("cleanservice delete in %d failed: %v", m.ChatID, err)
				}
				return
			}
		}
	})
}

func serviceTypeNames() []string {
	out := make([]string, 0, len(cleanServiceTypes))
	for _, t := range cleanServiceTypes {
		out = append(out, t.name)
	}
	return out
}

// serviceKind maps a TL message action to a cleanservice category.
func serviceKind(action string) string {
	switch action {
	case "messageActionChatAddUser", "messageActionChatJoinedByLink", "messageActionChatJoinedByRequest":
		return "join"
	case "messageActionChatDeleteUser":
		return "leave"
	case "messageActionPinMessage":
		return "pin"
	case "messageActionChatEditTitle", "messageActionTopicCreate", "messageActionTopicEdit":
		return "title"
	case "messageActionChatEditPhoto", "messageActionChatDeletePhoto":
		return "photo"
	case "messageActionGroupCall", "messageActionGroupCallScheduled", "messageActionInviteToGroupCall":
		return "videochat"
	default:
		return "other"
	}
}

// chatExport is the portable chat-data file produced by /export.
type chatExport struct {
	Notes    map[string]store.Note `json:"notes,omitempty"`
	Filters  map[string]string     `json:"filters,omitempty"`
	Settings store.Settings        `json:"settings"`
}

// exportableCategories lists the /export categories Rose supports.
var exportableCategories = []string{"notes", "filters", "settings"}

func registerExport(b *core.Bot) {
	b.OnCommand("export", needAdmin(b, func(ctx context.Context, m *gogram.Message, args string) {
		cats := strings.Fields(strings.ToLower(args))
		if len(cats) == 0 {
			cats = exportableCategories
		}
		for _, c := range cats {
			ok := false
			for _, v := range exportableCategories {
				if c == v {
					ok = true
				}
			}
			if !ok {
				m.Reply(ctx, fmt.Sprintf("I don't know how to export %q - the available categories are: %s", c, strings.Join(exportableCategories, ", ")))
				return
			}
		}
		exp := chatExport{}
		for _, c := range cats {
			switch c {
			case "notes":
				exp.Notes = b.Store.Notes(m.ChatID)
			case "filters":
				exp.Filters = b.Store.Filters(m.ChatID)
			case "settings":
				exp.Settings = b.Store.Settings(m.ChatID)
			}
		}
		data, err := marshalExport(exp)
		if err != nil {
			m.Reply(ctx, "Something went wrong building that export.")
			return
		}
		caption := fmt.Sprintf("This is the chat export for %s.", chatTitle(ctx, b, m.ChatID))
		if _, err := b.SendDocument(ctx, m.ChatID, data, caption,
			[]gogram.DocumentOption{gogram.FileName(fmt.Sprintf("%d_export.txt", m.ChatID)), gogram.MimeType("text/plain")},
			gogram.ReplyTo(m.ID)); err != nil {
			logf("export to %d failed: %v", m.ChatID, err)
			m.Reply(ctx, "Something went wrong sending that export.")
		}
	}))
}

func sortedJoin(s []string) string {
	sort.Strings(s)
	return strings.Join(s, ", ")
}

func marshalExport(e chatExport) ([]byte, error) {
	return json.MarshalIndent(e, "", "  ")
}
