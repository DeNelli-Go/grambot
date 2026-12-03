package store

import (
	"sort"
	"time"
)

// ExpireWarns drops a user's warns older than maxAge seconds (0 = keep all)
// and returns how many remain.
func (s *Store) ExpireWarns(chat, user, maxAge int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if maxAge <= 0 || s.d.Warns[chat][user] == 0 {
		return s.d.Warns[chat][user]
	}
	times := s.d.WarnTimes[chat][user]
	if len(times) == 0 {
		return s.d.Warns[chat][user] // warns from before timestamps: keep
	}
	cut := time.Now().Unix() - maxAge
	drop := 0
	for drop < len(times) && times[drop] < cut {
		drop++
	}
	if drop == 0 {
		return s.d.Warns[chat][user]
	}
	times = times[drop:]
	reasons := s.d.WarnReasons[chat][user]
	if drop <= len(reasons) {
		reasons = reasons[drop:]
	}
	n := len(times)
	if n == 0 {
		delete(s.d.Warns[chat], user)
		delete(s.d.WarnReasons[chat], user)
		delete(s.d.WarnTimes[chat], user)
	} else {
		s.d.Warns[chat][user] = n
		s.d.WarnReasons[chat][user] = reasons
		s.d.WarnTimes[chat][user] = times
	}
	_ = s.saveLocked()
	return n
}

// ResetAllWarns clears every warn in a chat and returns how many users had some.
func (s *Store) ResetAllWarns(chat int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.d.Warns[chat])
	delete(s.d.Warns, chat)
	delete(s.d.WarnReasons, chat)
	delete(s.d.WarnTimes, chat)
	if n == 0 {
		return 0, nil
	}
	return n, s.saveLocked()
}

// Approve marks a user approved in a chat: automated admin actions skip them.
func (s *Store) Approve(chat, user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Approved[chat] == nil {
		s.d.Approved[chat] = map[int64]bool{}
	}
	s.d.Approved[chat][user] = true
	return s.saveLocked()
}

// Unapprove removes an approval; false when the user was not approved.
func (s *Store) Unapprove(chat, user int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.d.Approved[chat][user] {
		return false, nil
	}
	delete(s.d.Approved[chat], user)
	return true, s.saveLocked()
}

// IsApproved reports whether a user is approved in a chat.
func (s *Store) IsApproved(chat, user int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Approved[chat][user]
}

// ApprovedUsers lists a chat's approved user ids in ascending order.
func (s *Store) ApprovedUsers(chat int64) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []int64
	for id := range s.d.Approved[chat] {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// UnapproveAll clears a chat's approvals and returns how many there were.
func (s *Store) UnapproveAll(chat int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.d.Approved[chat])
	delete(s.d.Approved, chat)
	if n == 0 {
		return 0, nil
	}
	return n, s.saveLocked()
}
