// Package store is the bot's tiny JSON-file database. Every per-chat setting
// lives here: notes, filters, warn counts and toggles. One mutex guards the
// whole file; chats are keyed by their Bot API style id (groups negative).
package store

import (
	"encoding/json"
	"os"
	"sync"
)

// Note is one saved reply a chat can recall with "/get name" or "#name".
type Note struct {
	Text string `json:"text"`
}

// Settings are a chat's toggles and texts.
type Settings struct {
	Welcome     bool   `json:"welcome"`
	WelcomeText string `json:"welcome_text,omitempty"`
	Rules       string `json:"rules,omitempty"`
}

type data struct {
	Notes    map[int64]map[string]Note   `json:"notes"`
	Filters  map[int64]map[string]string `json:"filters"`
	Warns    map[int64]map[int64]int     `json:"warns"`
	Settings map[int64]Settings          `json:"settings"`
}

// Store is the open database.
type Store struct {
	path string
	mu   sync.Mutex
	d    data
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
