package store

// Federations: a ban list shared by every chat that joins. One user owns at
// most one federation. A federation can subscribe to others and then also
// applies their bans.

import (
	"crypto/rand"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// FedBan is one entry of a federation's ban list.
type FedBan struct {
	Reason string `json:"reason,omitempty"`
	At     int64  `json:"at"`
	By     int64  `json:"by"`
	Name   string `json:"name,omitempty"`
}

// Fed is a federation.
type Fed struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Owner       int64            `json:"owner"`
	Admins      []int64          `json:"admins,omitempty"` // includes the owner
	Bans        map[int64]FedBan `json:"bans,omitempty"`
	Subs        []string         `json:"subs,omitempty"`
	NoNotif     bool             `json:"no_notif,omitempty"`
	ForceReason bool             `json:"force_reason,omitempty"`
}

// ErrFedOwned is returned when the user already owns a federation.
var ErrFedOwned = errors.New("user already owns a federation")

// NewFedID makes a random version-4 UUID string.
func NewFedID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (f *Fed) clone() Fed {
	c := *f
	c.Admins = append([]int64(nil), f.Admins...)
	c.Subs = append([]string(nil), f.Subs...)
	c.Bans = make(map[int64]FedBan, len(f.Bans))
	for k, v := range f.Bans {
		c.Bans[k] = v
	}
	return c
}

// IsAdmin reports whether the user administers the federation.
func (f Fed) IsAdmin(user int64) bool {
	if user == f.Owner {
		return true
	}
	for _, a := range f.Admins {
		if a == user {
			return true
		}
	}
	return false
}

func (s *Store) fedInit() {
	if s.d.Feds == nil {
		s.d.Feds = map[string]*Fed{}
	}
	if s.d.FedChats == nil {
		s.d.FedChats = map[int64]string{}
	}
	if s.d.FedListAt == nil {
		s.d.FedListAt = map[int64]int64{}
	}
}

// NewFed creates a federation owned by user.
func (s *Store) NewFed(owner int64, name string) (Fed, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fedInit()
	for _, f := range s.d.Feds {
		if f.Owner == owner {
			return f.clone(), ErrFedOwned
		}
	}
	f := &Fed{ID: NewFedID(), Name: name, Owner: owner, Admins: []int64{owner}, Bans: map[int64]FedBan{}}
	s.d.Feds[f.ID] = f
	return f.clone(), s.saveLocked()
}

// Fed returns a federation by id.
func (s *Store) Fed(id string) (Fed, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.d.Feds[strings.ToLower(strings.TrimSpace(id))]
	if !ok {
		return Fed{}, false
	}
	return f.clone(), true
}

// FedOwnedBy returns the federation a user owns.
func (s *Store) FedOwnedBy(user int64) (Fed, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range s.d.Feds {
		if f.Owner == user {
			return f.clone(), true
		}
	}
	return Fed{}, false
}

// FedsAdminOf lists the federations a user administers without owning.
func (s *Store) FedsAdminOf(user int64) []Fed {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Fed
	for _, f := range s.d.Feds {
		if f.Owner != user && f.clone().IsAdmin(user) {
			out = append(out, f.clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// FedMutate applies fn to a federation and saves; false when it is unknown.
func (s *Store) FedMutate(id string, fn func(f *Fed)) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.d.Feds[id]
	if !ok {
		return false, nil
	}
	fn(f)
	return true, s.saveLocked()
}

// DeleteFed removes a federation and detaches its chats and subscriptions.
func (s *Store) DeleteFed(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.Feds, id)
	for c, fid := range s.d.FedChats {
		if fid == id {
			delete(s.d.FedChats, c)
		}
	}
	for _, f := range s.d.Feds {
		keep := f.Subs[:0]
		for _, sub := range f.Subs {
			if sub != id {
				keep = append(keep, sub)
			}
		}
		f.Subs = keep
	}
	return s.saveLocked()
}

// FedOfChat returns the federation a chat belongs to.
func (s *Store) FedOfChat(chat int64) (Fed, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.d.Feds[s.d.FedChats[chat]]
	if !ok {
		return Fed{}, false
	}
	return f.clone(), true
}

// JoinFed puts a chat in a federation, replacing any earlier one.
func (s *Store) JoinFed(chat int64, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fedInit()
	s.d.FedChats[chat] = id
	return s.saveLocked()
}

// LeaveFed removes a chat from its federation.
func (s *Store) LeaveFed(chat int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.FedChats, chat)
	return s.saveLocked()
}

// FedChatIDs lists the chats in a federation.
func (s *Store) FedChatIDs(id string) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []int64
	for c, fid := range s.d.FedChats {
		if fid == id {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// FedBanned finds a ban for user that applies to a federation: its own list
// first, then the lists of the federations it subscribes to. It returns the
// federation that holds the ban.
func (s *Store) FedBanned(fedID string, user int64) (Fed, FedBan, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.d.Feds[fedID]
	if !ok {
		return Fed{}, FedBan{}, false
	}
	if b, ok := f.Bans[user]; ok {
		return f.clone(), b, true
	}
	for _, sub := range f.Subs {
		if sf, ok := s.d.Feds[sub]; ok {
			if b, ok := sf.Bans[user]; ok {
				return sf.clone(), b, true
			}
		}
	}
	return Fed{}, FedBan{}, false
}

// FedsBanning lists the federations that banned the user.
func (s *Store) FedsBanning(user int64) []Fed {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Fed
	for _, f := range s.d.Feds {
		if _, ok := f.Bans[user]; ok {
			out = append(out, f.clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// FedListAllowed reports whether the user may run another fedbanlist-type
// command, and records the attempt when they may. The gap is 30 minutes.
func (s *Store) FedListAllowed(user int64, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fedInit()
	if last := s.d.FedListAt[user]; last != 0 && now.Unix()-last < 30*60 {
		return false
	}
	s.d.FedListAt[user] = now.Unix()
	s.saveLocked()
	return true
}

// EachFedSubscribedTo calls fn for every federation that subscribes to id.
func (s *Store) EachFedSubscribedTo(id string, fn func(Fed)) {
	s.mu.Lock()
	var subs []Fed
	for _, f := range s.d.Feds {
		for _, sub := range f.Subs {
			if sub == id {
				subs = append(subs, f.clone())
			}
		}
	}
	s.mu.Unlock()
	for _, f := range subs {
		fn(f)
	}
}
