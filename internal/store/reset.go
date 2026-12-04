package store

import "encoding/json"

// ClearNotes deletes every note in a chat and returns how many there were.
func (s *Store) ClearNotes(chat int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.d.Notes[chat])
	if n == 0 {
		return 0, nil
	}
	delete(s.d.Notes, chat)
	return n, s.saveLocked()
}

// ChatBackup is the portable part of a chat's data.
type ChatBackup struct {
	Notes     map[string]Note   `json:"notes,omitempty"`
	Filters   map[string]string `json:"filters,omitempty"`
	Blacklist []string          `json:"blacklist,omitempty"`
	Settings  Settings          `json:"settings"`
	Approved  []int64           `json:"approved,omitempty"`
}

// ExportChat returns a chat's data as JSON, for /export and the /reset backup.
func (s *Store) ExportChat(chat int64) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := ChatBackup{
		Notes: map[string]Note{}, Filters: map[string]string{},
		Blacklist: append([]string(nil), s.d.Blacklist[chat]...),
		Settings:  s.d.Settings[chat],
	}
	for k, v := range s.d.Notes[chat] {
		b.Notes[k] = v
	}
	for k, v := range s.d.Filters[chat] {
		b.Filters[k] = v
	}
	for u := range s.d.Approved[chat] {
		b.Approved = append(b.Approved, u)
	}
	return json.MarshalIndent(b, "", "  ")
}

// ResetChat wipes everything stored for a chat: notes, filters, warns,
// approvals, blocklist, settings, RSS feeds and federation membership.
func (s *Store) ResetChat(chat int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.Notes, chat)
	delete(s.d.Filters, chat)
	delete(s.d.FilterMedia, chat)
	delete(s.d.Warns, chat)
	delete(s.d.WarnReasons, chat)
	delete(s.d.WarnTimes, chat)
	delete(s.d.Approved, chat)
	delete(s.d.AFK, chat)
	delete(s.d.Blacklist, chat)
	delete(s.d.Settings, chat)
	delete(s.d.RSS, chat)
	delete(s.d.FedChats, chat)
	return s.saveLocked()
}
