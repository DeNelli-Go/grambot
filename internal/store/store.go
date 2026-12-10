// Package store is the bot's tiny JSON-file database. Every per-chat setting
// lives here: notes, filters, warn counts and toggles. One mutex guards the
// whole file; chats are keyed by their Bot API style id (groups negative).
package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Media points at a file kept next to the database, so a filter or note can
// answer with a photo, video, document and so on.
type Media struct {
	Kind string `json:"kind"` // photo, video, audio, voice, document, ...
	File string `json:"file"` // file name inside the media directory
	Name string `json:"name,omitempty"`
	Mime string `json:"mime,omitempty"`
}

// MaxMediaSize caps a stored file; bigger ones are refused.
const MaxMediaSize = 20 << 20

// SaveMedia stores data in the media directory and returns its file name. The
// name is the SHA-256 of the content, so identical files are kept once.
func (s *Store) SaveMedia(data []byte) (string, error) {
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:])
	return name, s.be.putMedia(name, data)
}

// ReadMedia loads a stored file by the name SaveMedia returned.
func (s *Store) ReadMedia(name string) ([]byte, error) {
	if name != filepath.Base(name) {
		return nil, os.ErrInvalid
	}
	return s.be.getMedia(name)
}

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
	Lang        string          `json:"lang,omitempty"`
	Disabled    map[string]bool `json:"disabled,omitempty"`
	LogChannel  int64           `json:"log_channel,omitempty"`
	Locks       map[string]bool `json:"locks,omitempty"`
	Welcome     bool            `json:"welcome"`
	WelcomeText string          `json:"welcome_text,omitempty"`
	Rules       string          `json:"rules,omitempty"`
	// Captcha for new members.
	Captcha         bool   `json:"captcha,omitempty"`
	CaptchaMode     string `json:"captcha_mode,omitempty"`      // button|math|text|text2 (default button)
	CaptchaKick     bool   `json:"captcha_kick,omitempty"`      // kick when the captcha is not solved in time
	CaptchaKickTime int64  `json:"captcha_kick_time,omitempty"` // seconds before the kick (default 120)
	CaptchaMuteTime int64  `json:"captcha_mute_time,omitempty"` // seconds before an automatic unmute; 0 = never
	CaptchaText     string `json:"captcha_text,omitempty"`      // custom captcha message
	CaptchaRules    bool   `json:"captcha_rules,omitempty"`     // attach a rules button to the captcha
	// Antiraid.
	AntiraidUntil  int64 `json:"antiraid_until,omitempty"`   // raid mode active until this unix time; 0 = off
	RaidTime       int64 `json:"raid_time,omitempty"`        // default raid duration in seconds (default 6h)
	RaidActionTime int64 `json:"raid_action_time,omitempty"` // seconds a raider is banned for (default 3600)
	AutoAntiraid   int   `json:"autoantiraid,omitempty"`     // joins per minute that auto-enable raid; 0 = off
	// Cleaning (clean_command / clean_service).
	CleanCommands []string `json:"clean_commands,omitempty"` // command types deleted: all|admin|user|other
	CleanServices []string `json:"clean_services,omitempty"` // service types deleted: all|join|leave|other|photo|pin|title|videochat
	// Warn settings.
	WarnLimit    int    `json:"warn_limit,omitempty"`     // warns before the action; 0 = default 3
	WarnMode     string `json:"warn_mode,omitempty"`      // ban|mute|kick|tban|tmute; empty = ban
	WarnModeTime int64  `json:"warn_mode_time,omitempty"` // seconds for tban/tmute
	WarnTime     int64  `json:"warn_time,omitempty"`      // seconds a warn lasts; 0 = forever
	LockWarns    bool   `json:"lock_warns,omitempty"`     // warn users who send locked content
	// Antiflood.
	FloodMode       string `json:"flood_mode,omitempty"`        // ban|mute|kick|tban|tmute; empty = ban
	FloodModeTime   int64  `json:"flood_mode_time,omitempty"`   // seconds for tban/tmute
	FloodTimerCount int    `json:"flood_timer_count,omitempty"` // timed flood: messages...
	FloodTimerSecs  int64  `json:"flood_timer_secs,omitempty"`  // ...within this many seconds; 0 = off
	ClearFlood      bool   `json:"clear_flood,omitempty"`       // delete every flooding message
	// Disabling; Disabled itself is declared above.
	DisableAdmin bool `json:"disable_admin,omitempty"` // disabled commands also stop for admins
	DisableDel   bool `json:"disable_del,omitempty"`   // delete disabled commands used by non-admins
	// Greetings; Welcome and WelcomeText are above.
	Goodbye bool `json:"goodbye,omitempty"`
	// Welcomes and goodbyes stay on until an admin switches them off.
	WelcomeOff   bool   `json:"welcome_off,omitempty"`
	GoodbyeOff   bool   `json:"goodbye_off,omitempty"`
	GoodbyeText  string `json:"goodbye_text,omitempty"`
	WelcomeMute  bool   `json:"welcome_mute,omitempty"`  // mute new members on join
	CleanWelcome bool   `json:"clean_welcome,omitempty"` // delete the previous welcome/goodbye
	// Log channel categories switched off with /nolog.
	LogOff   map[string]bool `json:"log_off,omitempty"`
	QuietFed bool            `json:"quiet_fed,omitempty"` // no fban notices in this chat
	// Blocklist.
	BlocklistMode     string            `json:"blocklist_mode,omitempty"`      // ""=delete only, else warn|ban|mute|kick|tban|tmute
	BlocklistModeTime int64             `json:"blocklist_mode_time,omitempty"` // seconds for tban/tmute
	BlocklistNoDelete bool              `json:"blocklist_no_delete,omitempty"` // keep blocklisted messages
	BlocklistReason   string            `json:"blocklist_reason,omitempty"`    // default reason
	BlocklistReasons  map[string]string `json:"blocklist_reasons,omitempty"`   // per-trigger reason
	Allowlist         []string          `json:"allowlist,omitempty"`
	// Pins, rules and toggles.
	AntiChannelPin bool   `json:"anti_channel_pin,omitempty"`
	CleanLinked    bool   `json:"clean_linked,omitempty"`
	PrivateRules   bool   `json:"private_rules,omitempty"`
	RulesButton    string `json:"rules_button,omitempty"`
	ReportsOff     bool   `json:"reports_off,omitempty"`
	PrivateNotes   bool   `json:"private_notes,omitempty"`
	AnonAdmin      bool   `json:"anon_admin,omitempty"`
	AdminErrorOff  bool   `json:"admin_error_off,omitempty"`
	ActionTopic    int    `json:"action_topic,omitempty"`
	LastPin        int    `json:"last_pin,omitempty"` // last message pinned through the bot, restored by antichannelpin
}

// Connection links a user's PM session to a group they administer.
type Connection struct {
	ChatID int64 `json:"chat_id"`
}

type data struct {
	Notes       map[int64]map[string]Note    `json:"notes"`
	Filters     map[int64]map[string]string  `json:"filters"`
	FilterMedia map[int64]map[string]Media   `json:"filter_media,omitempty"`
	Warns       map[int64]map[int64]int      `json:"warns"`
	WarnReasons map[int64]map[int64][]string `json:"warn_reasons"`
	WarnTimes   map[int64]map[int64][]int64  `json:"warn_times,omitempty"`
	Approved    map[int64]map[int64]bool     `json:"approved,omitempty"`
	AFK         map[int64]map[int64]AFK      `json:"afk"`
	Blacklist   map[int64][]string           `json:"blacklist"`
	GBans       map[int64]bool               `json:"gbans"`
	Connections map[int64]int64              `json:"connections"`  // user id -> chat id
	ConnHistory map[int64][]int64            `json:"conn_history"` // user id -> recent chats, newest first
	RSS         map[int64][]string           `json:"rss"`
	RSSSeen     map[int64]map[string]string  `json:"rss_seen"`
	Users       map[int64]map[int64]bool     `json:"users"`
	Settings    map[int64]Settings           `json:"settings"`
	OwnerLog    int64                        `json:"owner_log,omitempty"`   // private channel for the owner activity log
	OwnerSeen   map[string]bool              `json:"owner_seen,omitempty"`  // "user:chat" pairs already logged
	OwnerChans  map[int64]bool               `json:"owner_chans,omitempty"` // channels the bot was in at the last owner-log scan
	CmdByChat   map[int64]int64              `json:"cmd_by_chat,omitempty"` // commands run per chat
	CmdByDay    map[string]int64             `json:"cmd_by_day,omitempty"`  // commands per UTC day, last 7 kept
	Retrieved   map[int64]int64              `json:"retrieved,omitempty"`   // user id -> unix time of the last data retrieval
	Feds        map[string]*Fed              `json:"feds,omitempty"`        // federations by id
	FedChats    map[int64]string             `json:"fed_chats,omitempty"`   // chat -> federation id
	FedListAt   map[int64]int64              `json:"fed_list_at,omitempty"` // user -> last fedbanlist/fedexport time
}

// Store is the open database.
type Store struct {
	path   string
	be     backend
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
	fb := fileBackend{path: path}
	b, err := fb.load()
	if err != nil {
		return nil, err
	}
	return newStore(fb, path, b)
}

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

func newStore(be backend, path string, b []byte) (*Store, error) {
	s := &Store{path: path, be: be}
	if len(b) > 0 {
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
	if s.d.FilterMedia == nil {
		s.d.FilterMedia = map[int64]map[string]Media{}
	}
	if s.d.Warns == nil {
		s.d.Warns = map[int64]map[int64]int{}
	}
	if s.d.WarnReasons == nil {
		s.d.WarnReasons = map[int64]map[int64][]string{}
	}
	if s.d.WarnTimes == nil {
		s.d.WarnTimes = map[int64]map[int64][]int64{}
	}
	if s.d.Approved == nil {
		s.d.Approved = map[int64]map[int64]bool{}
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
	if s.d.RSS == nil {
		s.d.RSS = map[int64][]string{}
	}
	if s.d.RSSSeen == nil {
		s.d.RSSSeen = map[int64]map[string]string{}
	}
	if s.d.Users == nil {
		s.d.Users = map[int64]map[int64]bool{}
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
	return s.be.save(b)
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

// Notes returns a copy of a chat's notes.
func (s *Store) Notes(chat int64) map[string]Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]Note{}
	for n, v := range s.d.Notes[chat] {
		out[n] = v
	}
	return out
}

// Filters returns a copy of a chat's filters.
func (s *Store) Filters(chat int64) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]string{}
	for w, v := range s.d.Filters[chat] {
		out[w] = v
	}
	return out
}

// AddWarn bumps a user's warn count and returns the new total.
func (s *Store) AddWarn(chat, user int64) (int, error) {
	return s.AddWarnReason(chat, user, "")
}

// AddWarnReason bumps a user's warn count, recording the reason, and returns
// the new total.
func (s *Store) AddWarnReason(chat, user int64, reason string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Warns[chat]
	if m == nil {
		m = map[int64]int{}
		s.d.Warns[chat] = m
	}
	m[user]++
	rm := s.d.WarnReasons[chat]
	if rm == nil {
		rm = map[int64][]string{}
		s.d.WarnReasons[chat] = rm
	}
	rm[user] = append(rm[user], reason)
	tm := s.d.WarnTimes[chat]
	if tm == nil {
		tm = map[int64][]int64{}
		s.d.WarnTimes[chat] = tm
	}
	tm[user] = append(tm[user], time.Now().Unix())
	return m[user], s.saveLocked()
}

// Reasons returns a user's recorded warn reasons.
func (s *Store) Reasons(chat, user int64) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.d.WarnReasons[chat][user]...)
}

// RemoveWarn drops one warn (and its latest reason). It reports whether a
// warn was removed.
func (s *Store) RemoveWarn(chat, user int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Warns[chat]
	if m == nil || m[user] == 0 {
		return false, nil
	}
	m[user]--
	if m[user] == 0 {
		delete(m, user)
	}
	if rm := s.d.WarnReasons[chat]; rm != nil && len(rm[user]) > 0 {
		rm[user] = rm[user][:len(rm[user])-1]
		if len(rm[user]) == 0 {
			delete(rm, user)
		}
	}
	if tm := s.d.WarnTimes[chat]; tm != nil && len(tm[user]) > 0 {
		tm[user] = tm[user][:len(tm[user])-1]
		if len(tm[user]) == 0 {
			delete(tm, user)
		}
	}
	return true, s.saveLocked()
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
	if rm := s.d.WarnReasons[chat]; rm != nil {
		delete(rm, user)
	}
	if tm := s.d.WarnTimes[chat]; tm != nil {
		delete(tm, user)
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
	delete(s.d.FilterMedia[chat], word)
	return s.saveLocked()
}

// SetFilterMedia saves a filter whose reply is a file with an optional caption.
func (s *Store) SetFilterMedia(chat int64, word, caption string, md Media) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.d.Filters[chat]
	if m == nil {
		m = map[string]string{}
		s.d.Filters[chat] = m
	}
	m[word] = caption
	if s.d.FilterMedia[chat] == nil {
		s.d.FilterMedia[chat] = map[string]Media{}
	}
	s.d.FilterMedia[chat][word] = md
	return s.saveLocked()
}

// FilterMedia returns the file attached to a filter, if it has one.
func (s *Store) FilterMedia(chat int64, word string) (Media, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	md, ok := s.d.FilterMedia[chat][word]
	return md, ok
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
	delete(s.d.FilterMedia[chat], word)
	return true, s.saveLocked()
}

// DeleteAllFilters removes every filter of a chat and returns how many it had.
func (s *Store) DeleteAllFilters(chat int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.d.Filters[chat])
	if n == 0 {
		return 0, nil
	}
	delete(s.d.Filters, chat)
	delete(s.d.FilterMedia, chat)
	return n, s.saveLocked()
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

// AddRSS subscribes a chat to a feed.
// SetConnection links a user's PM to a chat; ClearConnection removes the link.
func (s *Store) SetConnection(user, chat int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Connections == nil {
		s.d.Connections = map[int64]int64{}
	}
	s.d.Connections[user] = chat
	return s.saveLocked()
}

// Connection returns the chat a user is connected to from PM.
func (s *Store) Connection(user int64) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.d.Connections[user]
	return c, ok
}

func (s *Store) ClearConnection(user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.Connections, user)
	return s.saveLocked()
}

// PushConnHistory records a chat in the user's recent-connection list (newest
// first, de-duplicated, capped at 10).
func (s *Store) PushConnHistory(user, chat int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.ConnHistory == nil {
		s.d.ConnHistory = map[int64][]int64{}
	}
	hist := []int64{chat}
	for _, c := range s.d.ConnHistory[user] {
		if c != chat {
			hist = append(hist, c)
		}
	}
	if len(hist) > 10 {
		hist = hist[:10]
	}
	s.d.ConnHistory[user] = hist
	return s.saveLocked()
}

// ConnHistory returns the user's recent-connection list, newest first.
func (s *Store) ConnHistory(user int64) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]int64, len(s.d.ConnHistory[user]))
	copy(out, s.d.ConnHistory[user])
	return out
}

// LastConnection returns the user's most recently connected chat.
func (s *Store) LastConnection(user int64) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	hist := s.d.ConnHistory[user]
	if len(hist) == 0 {
		return 0, false
	}
	return hist[0], true
}

func (s *Store) AddRSS(chat int64, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.d.RSS[chat] {
		if u == url {
			return nil
		}
	}
	s.d.RSS[chat] = append(s.d.RSS[chat], url)
	return s.saveLocked()
}

// DeleteRSS removes a feed; false when unknown.
func (s *Store) DeleteRSS(chat int64, url string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.d.RSS[chat]
	for i, u := range l {
		if u == url {
			s.d.RSS[chat] = append(l[:i], l[i+1:]...)
			return true, s.saveLocked()
		}
	}
	return false, nil
}

// RSSFeeds lists a chat's feeds.
func (s *Store) RSSFeeds(chat int64) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.d.RSS[chat]...)
}

// AllRSS lists every chat's feeds.
func (s *Store) AllRSS() map[int64][]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64][]string{}
	for c, l := range s.d.RSS {
		out[c] = append([]string(nil), l...)
	}
	return out
}

// RSSSeen reports whether a feed item was already posted.
func (s *Store) RSSSeen(chat int64, url, guid string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.RSSSeen[chat][url+":"+guid] != ""
}

// MarkRSS remembers a posted feed item.
func (s *Store) MarkRSS(chat int64, url, guid string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.RSSSeen[chat] == nil {
		s.d.RSSSeen[chat] = map[string]string{}
	}
	s.d.RSSSeen[chat][url+":"+guid] = "1"
	_ = s.saveLocked()
}

// TouchUser records a user as seen in a chat.
func (s *Store) TouchUser(chat, user int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Users[chat] == nil {
		s.d.Users[chat] = map[int64]bool{}
	}
	if s.d.Users[chat][user] {
		return // already known: skip rewriting the whole database
	}
	s.d.Users[chat][user] = true
	_ = s.saveLocked()
}

// UserCount returns how many users a chat has seen.
func (s *Store) UserCount(chat int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.d.Users[chat])
}

// ChatUsage is one chat's command total for /ownerstats.
type ChatUsage struct {
	Chat  int64
	Count int64
}

// CountCommand records one command run in a chat, per chat and per UTC day.
func (s *Store) CountCommand(chat int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.CmdByChat == nil {
		s.d.CmdByChat = map[int64]int64{}
	}
	s.d.CmdByChat[chat]++
	if s.d.CmdByDay == nil {
		s.d.CmdByDay = map[string]int64{}
	}
	now := time.Now().UTC()
	s.d.CmdByDay[now.Format("2006-01-02")]++
	cutoff := now.Add(-7 * 24 * time.Hour).Format("2006-01-02")
	for d := range s.d.CmdByDay {
		if d < cutoff {
			delete(s.d.CmdByDay, d)
		}
	}
	_ = s.saveLocked()
}

// OwnerUsage returns usage totals for /ownerstats: distinct users seen, chats
// seen, commands today (UTC) and the five chats with the most commands.
func (s *Store) OwnerUsage() (users, chats int, today int64, top []ChatUsage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := map[int64]bool{}
	chatIDs := map[int64]bool{}
	for chat, us := range s.d.Users {
		if chat < 0 {
			chatIDs[chat] = true
		}
		for u := range us {
			seen[u] = true
		}
	}
	for chat := range s.d.CmdByChat {
		if chat < 0 {
			chatIDs[chat] = true
		}
	}
	users, chats = len(seen), len(chatIDs)
	today = s.d.CmdByDay[time.Now().UTC().Format("2006-01-02")]
	for chat, n := range s.d.CmdByChat {
		top = append(top, ChatUsage{Chat: chat, Count: n})
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Count != top[j].Count {
			return top[i].Count > top[j].Count
		}
		return top[i].Chat < top[j].Chat
	})
	if len(top) > 5 {
		top = top[:5]
	}
	return
}

// OwnerLog returns the owner activity log channel id, or 0 when unset.
func (s *Store) OwnerLog() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.OwnerLog
}

// SetOwnerLog sets (or with 0 clears) the owner activity log channel.
func (s *Store) SetOwnerLog(chat int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.OwnerLog = chat
	return s.saveLocked()
}

// OwnerChans returns the channels recorded at the last owner-log scan.
func (s *Store) OwnerChans() map[int64]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[int64]bool, len(s.d.OwnerChans))
	for id := range s.d.OwnerChans {
		out[id] = true
	}
	return out
}

// SetOwnerChans replaces the channels recorded by the owner-log scan.
func (s *Store) SetOwnerChans(chans map[int64]bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.d.OwnerChans = chans
	return s.saveLocked()
}

// FirstSeen marks a user/chat pair as logged and reports whether it was new.
func (s *Store) FirstSeen(user, chat int64) bool {
	k := strconv.FormatInt(user, 10) + ":" + strconv.FormatInt(chat, 10)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.OwnerSeen == nil {
		s.d.OwnerSeen = map[string]bool{}
	}
	if s.d.OwnerSeen[k] {
		return false
	}
	s.d.OwnerSeen[k] = true
	_ = s.saveLocked()
	return true
}

// UserData is everything the store holds about one user, for the privacy
// data report.
type UserData struct {
	UserID      int64              `json:"user_id"`
	Notes       map[string]Note    `json:"notes,omitempty"`
	Filters     map[string]string  `json:"filters,omitempty"`
	Settings    *Settings          `json:"settings,omitempty"`
	Connection  int64              `json:"connection,omitempty"`
	ConnHistory []int64            `json:"connection_history,omitempty"`
	ChatsSeenIn []int64            `json:"chats_seen_in,omitempty"`
	AFK         map[int64]AFK      `json:"afk,omitempty"`
	Warns       map[int64]int      `json:"warns,omitempty"`
	WarnReasons map[int64][]string `json:"warn_reasons,omitempty"`
	GBanned     bool               `json:"gbanned,omitempty"`
}

// UserData collects what is stored about a user: their private-chat notes,
// filters and settings, connections, and per-chat records.
func (s *Store) UserData(user int64) UserData {
	s.mu.Lock()
	defer s.mu.Unlock()
	ud := UserData{UserID: user, Connection: s.d.Connections[user], GBanned: s.d.GBans[user]}
	if n := s.d.Notes[user]; len(n) > 0 {
		ud.Notes = map[string]Note{}
		for k, v := range n {
			ud.Notes[k] = v
		}
	}
	if f := s.d.Filters[user]; len(f) > 0 {
		ud.Filters = map[string]string{}
		for k, v := range f {
			ud.Filters[k] = v
		}
	}
	if st, ok := s.d.Settings[user]; ok {
		c := st
		ud.Settings = &c
	}
	ud.ConnHistory = append(ud.ConnHistory, s.d.ConnHistory[user]...)
	for chat, users := range s.d.Users {
		if users[user] {
			ud.ChatsSeenIn = append(ud.ChatsSeenIn, chat)
		}
	}
	sort.Slice(ud.ChatsSeenIn, func(i, j int) bool { return ud.ChatsSeenIn[i] < ud.ChatsSeenIn[j] })
	for chat, m := range s.d.AFK {
		if a, ok := m[user]; ok {
			if ud.AFK == nil {
				ud.AFK = map[int64]AFK{}
			}
			ud.AFK[chat] = a
		}
	}
	for chat, m := range s.d.Warns {
		if n := m[user]; n > 0 {
			if ud.Warns == nil {
				ud.Warns = map[int64]int{}
			}
			ud.Warns[chat] = n
		}
	}
	for chat, m := range s.d.WarnReasons {
		if r := m[user]; len(r) > 0 {
			if ud.WarnReasons == nil {
				ud.WarnReasons = map[int64][]string{}
			}
			ud.WarnReasons[chat] = append([]string(nil), r...)
		}
	}
	return ud
}

// DeleteUserData removes what the privacy flow promises to delete: the user's
// private-chat notes, filters and settings, their connections, and their
// per-chat records. Moderation records like gbans are kept.
func (s *Store) DeleteUserData(user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.d.Notes, user)
	delete(s.d.Filters, user)
	delete(s.d.Settings, user)
	delete(s.d.Blacklist, user)
	delete(s.d.Connections, user)
	delete(s.d.ConnHistory, user)
	delete(s.d.Retrieved, user)
	for _, m := range s.d.Users {
		delete(m, user)
	}
	for _, m := range s.d.AFK {
		delete(m, user)
	}
	for _, m := range s.d.Warns {
		delete(m, user)
	}
	for _, m := range s.d.WarnReasons {
		delete(m, user)
	}
	return s.saveLocked()
}

// LastRetrieved returns when the user last retrieved their data (0 if never).
func (s *Store) LastRetrieved(user int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.d.Retrieved[user]
}

// SetRetrieved records a data retrieval time.
func (s *Store) SetRetrieved(user, at int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.d.Retrieved == nil {
		s.d.Retrieved = map[int64]int64{}
	}
	s.d.Retrieved[user] = at
	return s.saveLocked()
}

// WelcomeOn reports whether welcomes are enabled; they are on until
// an admin turns them off.
func (s Settings) WelcomeOn() bool { return s.Welcome || !s.WelcomeOff }

// GoodbyeOn reports whether goodbyes are enabled; on by default.
func (s Settings) GoodbyeOn() bool { return s.Goodbye || !s.GoodbyeOff }
