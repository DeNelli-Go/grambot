package modules

// /import restores a file produced by /export: notes, filters and settings.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/shamilhabeebnelli/go-gram/gogram"
	"github.com/shamilhabeebnelli/grambot/internal/core"
)

// parseImport decodes an export file and checks that it carries something.
func parseImport(data []byte) (chatExport, error) {
	var e chatExport
	if err := json.Unmarshal(data, &e); err != nil {
		return e, fmt.Errorf("not a valid export file: %w", err)
	}
	if len(e.Notes) == 0 && len(e.Filters) == 0 && !hasSettings(data) {
		return e, errors.New("the file has nothing to import")
	}
	return e, nil
}

// hasSettings reports whether the raw export carries a non-empty settings block.
func hasSettings(data []byte) bool {
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return false
	}
	s, ok := raw["settings"]
	return ok && strings.TrimSpace(string(s)) != "{}" && strings.TrimSpace(string(s)) != "null"
}

func registerImport(b *core.Bot) {
	b.OnCommand("import", needAdmin(b, func(ctx context.Context, m *gogram.Message, _ string) {
		if m.ReplyToMessageID == 0 {
			// NOT CAPTURED: Rose's wording for a missing reply.
			m.Reply(ctx, "Reply to an export file with /import to restore it.")
			return
		}
		src, err := b.GetReplyTarget(ctx, m.ChatID, m.ID)
		if err != nil || src == nil || src.MediaType != "document" {
			m.Reply(ctx, "Reply to an export file with /import to restore it.")
			return
		}
		data, err := src.Download(ctx)
		if err != nil {
			logf("import download in %d failed: %v", m.ChatID, err)
			m.Reply(ctx, "I couldn't download that file.")
			return
		}
		exp, err := parseImport(data)
		if err != nil {
			m.Reply(ctx, "That doesn't look like a chat export: "+err.Error()+".")
			return
		}
		notes, filters := 0, 0
		for name, n := range exp.Notes {
			if b.Store.SetNote(m.ChatID, name, n.Text) == nil {
				notes++
			}
		}
		for word, reply := range exp.Filters {
			if b.Store.SetFilter(m.ChatID, word, reply) == nil {
				filters++
			}
		}
		if hasSettings(data) {
			cur := b.Store.Settings(m.ChatID)
			imp := exp.Settings
			imp.Locks = cur.Locks
			if imp.Locks == nil || len(exp.Settings.Locks) > 0 {
				imp.Locks = exp.Settings.Locks
			}
			if err := b.Store.SetSettings(m.ChatID, imp); err != nil {
				logf("import settings in %d failed: %v", m.ChatID, err)
			}
		}
		// NOT CAPTURED: Rose's success wording.
		m.Reply(ctx, fmt.Sprintf("Import complete: %d notes, %d filters and the chat settings were restored.", notes, filters))
	}))
}
