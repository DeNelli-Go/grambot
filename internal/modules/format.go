package modules

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"denelli.in/gogram/gogram"
	"github.com/DeNelli-Go/grambot/internal/core"
	"github.com/DeNelli-Go/grambot/internal/store"
)

// Message formatting for filters, notes and greetings: markdown,
// [label](buttonurl://link) buttons, {first}-style fillings, the {preview},
// {nonotif}, {protect} and {rules} flags and %%% random picks.

// Rendered is a formatted message ready to send with Parse("html").
type Rendered struct {
	HTML     string
	Keyboard *gogram.InlineKeyboard // nil when the text has no buttons
	// FirstButton is the label of the first button, used as the message text
	// when a reply is nothing but buttons.
	FirstButton string
	Preview     bool // {preview}: keep link previews on
	Silent      bool // {nonotif}
	Protect     bool // {protect}
}

// fillInfo carries what the {fillings} need.
type fillInfo struct {
	User     *gogram.User
	ChatName string
	ChatID   int64
	Bot      string // bot username, for note and rules buttons
}

var (
	reRandomSplit = regexp.MustCompile(`(?m)^[ \t]*%%%[ \t]*$`)
	reButton      = regexp.MustCompile(`\[([^\[\]]+)\]\(buttonurl:(?://)?([^)\s]+)\)`)
	rePre         = regexp.MustCompile("(?s)```(?:[A-Za-z0-9_+-]*\n)?(.*?)```")
	reCode        = regexp.MustCompile("`([^`\n]+)`")
	reLink        = regexp.MustCompile(`\[([^\[\]]+)\]\(([^)\s]+)\)`)
	reSpoiler     = regexp.MustCompile(`(?s)\|\|(.+?)\|\|`)
	reUnderline   = regexp.MustCompile(`(?s)__(.+?)__`)
	reBold        = regexp.MustCompile(`\*([^*\n]+)\*`)
	reItalic      = regexp.MustCompile(`(^|[^\w])_([^_\n]+)_($|[^\w])`)
	reStrike      = regexp.MustCompile(`~([^~\n]+)~`)
	reStash       = regexp.MustCompile("\x00(\\d+)\x00")
)

var htmlEsc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// renderFmt turns formatted text into Telegram HTML plus buttons.
func renderFmt(raw string, f fillInfo) Rendered {
	var out Rendered
	if parts := reRandomSplit.Split(raw, -1); len(parts) > 1 {
		raw = strings.TrimSpace(parts[rand.Intn(len(parts))])
	}
	flags := map[string]*bool{"{preview}": &out.Preview, "{nonotif}": &out.Silent, "{protect}": &out.Protect,
		"{user}": new(bool), "{admin}": new(bool), "{replytag}": new(bool)}
	for tag, p := range flags {
		if strings.Contains(raw, tag) {
			*p = true
			raw = strings.ReplaceAll(raw, tag, "")
		}
	}
	var rows [][]*gogram.Object
	addBtn := func(label, url string, same bool) {
		if out.FirstButton == "" && strings.TrimSpace(label) != "" {
			out.FirstButton = label
		}
		btn := gogram.URLButton(label, url)
		if same && len(rows) > 0 {
			rows[len(rows)-1] = append(rows[len(rows)-1], btn)
			return
		}
		rows = append(rows, []*gogram.Object{btn})
	}
	raw = reButton.ReplaceAllStringFunc(raw, func(s string) string {
		g := reButton.FindStringSubmatch(s)
		target, same := strings.CutSuffix(g[2], ":same")
		addBtn(g[1], buttonURL(target, f), same)
		return ""
	})
	if strings.Contains(raw, "{rules}") {
		raw = strings.ReplaceAll(raw, "{rules}", "")
		addBtn("Rules", fmt.Sprintf("https://t.me/%s?start=%d", f.Bot, f.ChatID), false)
	}
	html := markdownToHTML(strings.TrimSpace(raw))
	html = fillHTML(html, f)
	out.HTML = strings.TrimSpace(html)
	if len(rows) > 0 {
		kb := gogram.NewInlineKeyboard()
		for _, r := range rows {
			kb.Row(r...)
		}
		out.Keyboard = kb
	}
	return out
}

// buttonURL turns a buttonurl target into a link. "#note" opens the note in PM.
func buttonURL(target string, f fillInfo) string {
	if name, ok := strings.CutPrefix(target, "#"); ok {
		return fmt.Sprintf("https://t.me/%s?start=note_%d_%s", f.Bot, f.ChatID, name)
	}
	if !strings.Contains(target, "://") && !strings.HasPrefix(target, "tg:") && !strings.HasPrefix(target, "mailto:") {
		return "https://" + target
	}
	return target
}

// markdownToHTML converts markdown to Telegram HTML. The text is escaped
// first, and code and link pieces are set aside so nothing inside them is
// formatted twice.
func markdownToHTML(s string) string {
	s = htmlEsc.Replace(s)
	var stash []string
	keep := func(h string) string {
		stash = append(stash, h)
		return "\x00" + strconv.Itoa(len(stash)-1) + "\x00"
	}
	s = rePre.ReplaceAllStringFunc(s, func(m string) string {
		return keep("<pre>" + rePre.FindStringSubmatch(m)[1] + "</pre>")
	})
	s = reCode.ReplaceAllStringFunc(s, func(m string) string {
		return keep("<code>" + reCode.FindStringSubmatch(m)[1] + "</code>")
	})
	s = reLink.ReplaceAllStringFunc(s, func(m string) string {
		g := reLink.FindStringSubmatch(m)
		url := g[2]
		if !strings.Contains(url, "://") && !strings.HasPrefix(url, "tg:") && !strings.HasPrefix(url, "mailto:") {
			url = "https://" + url
		}
		return keep(`<a href="` + strings.ReplaceAll(url, `"`, "%22") + `">` + g[1] + "</a>")
	})
	s = reSpoiler.ReplaceAllString(s, "<tg-spoiler>$1</tg-spoiler>")
	s = reUnderline.ReplaceAllString(s, "<u>$1</u>")
	s = reBold.ReplaceAllString(s, "<b>$1</b>")
	s = reItalic.ReplaceAllString(s, "$1<i>$2</i>$3")
	s = reStrike.ReplaceAllString(s, "<s>$1</s>")
	s = quoteBlocks(s)
	for reStash.MatchString(s) {
		s = reStash.ReplaceAllStringFunc(s, func(m string) string {
			i, _ := strconv.Atoi(reStash.FindStringSubmatch(m)[1])
			return stash[i]
		})
	}
	return s
}

// quoteBlocks wraps runs of lines starting with ">" in a blockquote.
func quoteBlocks(s string) string {
	if !strings.Contains(s, "&gt;") {
		return s
	}
	var out []string
	var quote []string
	flush := func() {
		if len(quote) > 0 {
			out = append(out, "<blockquote>"+strings.Join(quote, "\n")+"</blockquote>")
			quote = nil
		}
	}
	for _, line := range strings.Split(s, "\n") {
		if q, ok := strings.CutPrefix(line, "&gt;"); ok {
			quote = append(quote, strings.TrimPrefix(q, " "))
			continue
		}
		flush()
		out = append(out, line)
	}
	flush()
	return strings.Join(out, "\n")
}

// fillHTML replaces the {fillings} in already-escaped HTML.
func fillHTML(s string, f fillInfo) string {
	if f.User == nil || !strings.Contains(s, "{") {
		return s
	}
	u := f.User
	first := htmlEsc.Replace(u.FirstName)
	full := htmlEsc.Replace(strings.TrimSpace(u.FirstName + " " + u.LastName))
	id := strconv.FormatInt(u.ID, 10)
	mention := `<a href="tg://user?id=` + id + `">` + first + `</a>`
	username := mention
	if u.Username != "" {
		username = "@" + htmlEsc.Replace(u.Username)
	}
	return strings.NewReplacer(
		"{first}", first,
		"{last}", htmlEsc.Replace(u.LastName),
		"{fullname}", full,
		"{username}", username,
		"{mention}", mention,
		"{id}", id,
		"{chatname}", htmlEsc.Replace(f.ChatName),
	).Replace(s)
}

// sendOpts builds the send options a Rendered message needs.
func (r Rendered) sendOpts(replyTo int) []gogram.SendOption {
	opts := []gogram.SendOption{gogram.Parse("html")}
	if replyTo != 0 {
		opts = append(opts, gogram.ReplyTo(replyTo))
	}
	if r.Keyboard != nil {
		opts = append(opts, gogram.Markup(r.Keyboard.Object()))
	}
	if !r.Preview {
		opts = append(opts, gogram.DisablePreview())
	}
	if r.Silent {
		opts = append(opts, gogram.Silent())
	}
	if r.Protect {
		opts = append(opts, gogram.ProtectContent())
	}
	return opts
}

// fillFor builds the fillings for a reply to m's sender in chat.
func fillFor(ctx context.Context, b *core.Bot, userID, chatID int64) fillInfo {
	u, err := b.GetUser(ctx, userID)
	if err != nil || u == nil {
		u = &gogram.User{ID: userID}
	}
	return fillInfo{User: u, ChatName: chatTitle(ctx, b, chatID), ChatID: chatID, Bot: b.Me().Username}
}

// replyFmt answers m with formatted text and an optional stored file.
func replyFmt(ctx context.Context, b *core.Bot, m *gogram.Message, raw string, md *store.Media, chatID int64) error {
	return replyFmtTo(ctx, b, m, raw, md, chatID, m.FromID, 0)
}

// replyFmtTo is replyFmt with the {fillings} user and the message being
// answered chosen by the caller (the {replytag} filling targets the user the
// trigger replied to). replyTo 0 means m itself.
func replyFmtTo(ctx context.Context, b *core.Bot, m *gogram.Message, raw string, md *store.Media, chatID, fillUser int64, replyTo int) error {
	r := renderFmt(raw, fillFor(ctx, b, fillUser, chatID))
	if replyTo == 0 {
		replyTo = replyMsgID(m)
	}
	if md != nil {
		// The file carries the text: a reply that is only buttons has no body
		// of its own, so the button label goes out as the caption.
		// The file carries the caption: a reply that is only buttons sends the
		// photo with no caption and the buttons under it, never the label twice.
		err := sendStoredMedia(ctx, b, m, *md, r.HTML, r.sendOpts(replyTo)...)
		log.Printf("media reply: kind=%q caption=%q err=%v", md.Kind, r.HTML, err)
		return err
	}
	text := r.replyText()
	if text == "" {
		return nil
	}
	_, err := b.SendMessage(ctx, sayChat(m), text, r.sendOpts(replyTo)...)
	return err
}

// replyText is the text a rendered reply is sent with. A reply that is only
// buttons renders to an empty body, which Telegram refuses to send, so the
// first button's label becomes the text and the button still appears. Without
// buttons an empty body means there is nothing to send.
func (r Rendered) replyText() string {
	if r.HTML != "" {
		return r.HTML
	}
	if r.Keyboard == nil {
		return ""
	}
	label := strings.TrimSpace(r.FirstButton)
	if label == "" {
		return "\u200b"
	}
	return htmlEsc.Replace(label)
}
