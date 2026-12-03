// Package store is the bot's tiny JSON-file database. Every per-chat setting
// lives here: notes, filters, warn counts and toggles. One mutex guards the
// whole file; chats are keyed by their Bot API style id (groups negative).
package store

import (
	"context"
	"encoding/json"
	"os"
	"sync"
)

// Note is one saved reply a chat can recall with "/get name" or "#name".
type Note struct {
	Text string `json:"text"`
}

// AFK is a user's away status in a chat.
type AFK struct {
	Reason string `json:"reason,omitempty"`
	Since  int64  `json:"since"`
}

// Settings are a chat's toggles and texts.
type Settings struct {
	FloodLimit  int             `json:"flood_limit,omitempty"`
	LogChannel  int64           `json:"log_channel,omitempty"`
	Locks       map[string]bool `json:"locks,omitempty"`
	Welcome     bool            `json:"welcome"`
	WelcomeText string          `json:"welcome_text,omitempty"`
	Rules       string          `json:"rules,omitempty"`
}

type data struct {
	Notes     map[int64]map[string]Note   `json:"notes"`
	Filters   map[int64]map[string]string `json:"filters"`
	Warns     map[int64]map[int64]int     `json:"warns"`
	AFK       map[int64]map[int64]AFK     `json:"afk"`
	Blacklist map[int64][]string          `json:"blacklist"`
	GBans     map[int64]bool              `json:"gbans"`
	Settings  map[int64]Settings          `json:"settings"`
}

// Store is the open database.
type Store struct {
	path   string
	mu     sync.Mutex
	d      data
	logger func(ctx context.Context, chat int64, text string)
}

// SetLogger installs the mod-log sink used by the store's helpers.
func (s *Store) SetLogger(f func(ctx context.Context, chat int64, text string)) { s.logger = f }

// Log sends a line to a chat's log channel when one is set.
func (s *Store) Log(ctx context.Context, chat int64, text string) {
	if s.logger != nil {
		s.logger(ctx, chat, text)
	}
}

// Open loads the database file, or starts an empty one.
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	b, err := os.ReadFile(path)
	if err == nil && len(b) > 0 {
		if err := json.Unmarshal(b, &s.d); err != nil {
			return nil, err
		}
	}
	if s.d.Notes == nil {
		s.d.Notes = map[int64]map[string]Note{}
	}
	if s.d.Filters == nil {
		s.d.Filters = map[int64]map[string]string{}
	}
	if s.d.Warns == nil {
		s.d.Warns = map[int64]map[int64]int{}
	}
	if s.d.Settings == nil {
		s.d.Settings = map[int64]Settings{}
	}
	if s.d.AFK == nil {
		s.d.AFK = map[int64]map[int64]AFK{}
	}
	if s.d.Blacklist == nil {
		s.d.Blacklist = map[int64][]string{}
	}
	if s.d.GBans == nil {
		s.d.GBans = map[int64]bool{}
	}
	if s.d.AFK == nil {
		s.d.AFK = map[int64]map[int64]AFK{}
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(&s.d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o600)
}

// Settings returns a chat's settings.
func (s *Store) Settings(chat int64) Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Settings[chat]
}

// SetSettings stores a chat's settings.
func (s *Store) SetSettings(chat int64, st Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.Settings[chat] = st
	return s.saveLocked()
}

// SetNote saves or replaces a note in a chat.
func (s *Store) SetNote(chat int64, name, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Notes[chat]
	if m == nil {
		m = map[string]Note{}
		s.d.Notes[chat] = m
	}
	m[name] = Note{Text: text}
	return s.saveLocked()
}

// Note looks a note up.
func (s *Store) Note(chat int64, name string) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.d.Notes[chat][name]
	return n, ok
}

// DeleteNote removes a note; false when it did not exist.
func (s *Store) DeleteNote(chat int64, name string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Notes[chat]
	if _, ok := m[name]; !ok {
		return false, nil
	}
	delete(m, name)
	return true, s.saveLocked()
}

// NoteNames lists a chat's note names.
func (s *Store) NoteNames(chat int64) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for n := range s.d.Notes[chat] {
		out = append(out, n)
	}
	return out
}

// AddWarn bumps a user's warn count and returns the new total.
func (s *Store) AddWarn(chat, user int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Warns[chat]
	if m == nil {
		m = map[int64]int{}
		s.d.Warns[chat] = m
	}
	m[user]++
	return m[user], s.saveLocked()
}

// Warns returns a user's warn count.
func (s *Store) Warns(chat, user int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Warns[chat][user]
}

// ResetWarns clears a user's warns.
func (s *Store) ResetWarns(chat, user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.d.Warns[chat]; m != nil {
		delete(m, user)
	}
	return s.saveLocked()
}

// SetFilter saves a word filter: the reply sent when the word appears.
func (s *Store) SetFilter(chat int64, word, reply string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Filters[chat]
	if m == nil {
		m = map[string]string{}
		s.d.Filters[chat] = m
	}
	m[word] = reply
	return s.saveLocked()
}

// Filter looks a filter up.
func (s *Store) Filter(chat int64, word string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.d.Filters[chat][word]
	return r, ok
}

// DeleteFilter removes a filter; false when it did not exist.
func (s *Store) DeleteFilter(chat int64, word string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Filters[chat]
	if _, ok := m[word]; !ok {
		return false, nil
	}
	delete(m, word)
	return true, s.saveLocked()
}

// FilterNames lists a chat's filter words.
func (s *Store) FilterNames(chat int64) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for w := range s.d.Filters[chat] {
		out = append(out, w)
	}
	return out
}

// SetAFK marks a user away in a chat.
func (s *Store) SetAFK(chat, user int64, reason string, since int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.AFK[chat]
	if m == nil {
		m = map[int64]AFK{}
		s.d.AFK[chat] = m
	}
	m[user] = AFK{Reason: reason, Since: since}
	return s.saveLocked()
}

// AFK looks a user's away status up.
func (s *Store) AFK(chat, user int64) (AFK, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.d.AFK[chat][user]
	return a, ok
}

// ClearAFK removes a user's away status.
func (s *Store) ClearAFK(chat, user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.d.AFK[chat]; m != nil {
		delete(m, user)
	}
	return s.saveLocked()
}

// AddBlacklist blacklists a word in a chat.
func (s *Store) AddBlacklist(chat int64, word string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, w := range s.d.Blacklist[chat] {
		if w == word {
			return nil
		}
	}
	s.d.Blacklist[chat] = append(s.d.Blacklist[chat], word)
	return s.saveLocked()
}

// DeleteBlacklist removes a word; false when it was not blacklisted.
func (s *Store) DeleteBlacklist(chat int64, word string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.d.Blacklist[chat]
	for i, w := range l {
		if w == word {
			s.d.Blacklist[chat] = append(l[:i], l[i+1:]...)
			return true, s.saveLocked()
		}
	}
	return false, nil
}

// Blacklist lists a chat's blacklisted words.
func (s *Store) Blacklist(chat int64) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.d.Blacklist[chat]...)
}

// AddGBan globally bans a user.
func (s *Store) AddGBan(user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.GBans[user] = true
	return s.saveLocked()
}

// DeleteGBan lifts a global ban.
func (s *Store) DeleteGBan(user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.GBans, user)
	return s.saveLocked()
}

// GBanned reports whether a user is globally banned.
func (s *Store) GBanned(user int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.GBans[user]
}

// GBanList lists globally banned users.
func (s *Store) GBanList() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []int64
	for id := range s.d.GBans {
		out = append(out, id)
	}
	return out
}
