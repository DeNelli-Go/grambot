// Package i18n translates Clara's built-in replies and button labels.
//
// Catalogs live in locales/<code>.json: a flat map from the English text, as
// the code writes it (printf verbs and HTML included), to the translation.
// English is the key and the fallback, so a missing key sends the English
// text unchanged.
//
// Only built-in strings are ever translated. Text an admin wrote (welcome
// messages, rules, notes, filters, blocklist replies) reaches a chat as a
// captured placeholder value, and placeholder values are copied through
// byte for byte.
package i18n

import (
	"embed"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed locales/*.json
var files embed.FS

// Placeholders matches printf verbs.
var verbRe = regexp.MustCompile(`%(\[(\d+)\])?[-+# 0-9.]*[a-zA-Z%]`)

// TokenRe matches the parts of a string that must survive translation
// untouched: printf verbs, HTML tags and entities, commands and mentions.
var wordRe = regexp.MustCompile(`^[a-z]{3,12}$`)

var TokenRe = regexp.MustCompile(`%(?:\[\d+\])?[-+# 0-9.]*[a-zA-Z%]|<[^>]*>|&\w+;|/[a-z_]+|@\w+|https?://\S+`)

type template struct {
	re    *regexp.Regexp // captures stay on one line
	loose *regexp.Regexp // captures may span lines
	value string
	lit   int
}

type catalog struct {
	exact     map[string]string
	templates []template
	prefixes  []string // sorted longest first
	suffixes  []string // short ", word" tails glued onto a line
	modeWords map[string]string
}

var (
	mu    sync.Mutex
	cache = map[string]*catalog{}
)

// Languages lists the codes that have a catalog.
func Languages() []string {
	ents, _ := files.ReadDir("locales")
	var out []string
	for _, e := range ents {
		out = append(out, strings.TrimSuffix(e.Name(), ".json"))
	}
	sort.Strings(out)
	return out
}

// Load returns the raw key to translation map for lang, or nil.
func Load(lang string) map[string]string {
	b, err := files.ReadFile("locales/" + lang + ".json")
	if err != nil {
		return nil
	}
	m := map[string]string{}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

func get(lang string) *catalog {
	mu.Lock()
	defer mu.Unlock()
	if c, ok := cache[lang]; ok {
		return c
	}
	m := Load(lang)
	var c *catalog
	if m != nil {
		c = build(m)
		c.modeWords = modeWords[lang]
	}
	cache[lang] = c
	return c
}

// expand adds, next to every key, its whitespace-trimmed form and, when the
// translation keeps the same number of lines, each line on its own. Replies
// are glued from several literals and arrive split on newlines, so a literal
// such as "Admins in %s:\n" must also match the line "Admins in X:".
func expand(m map[string]string) map[string]string {
	out := make(map[string]string, len(m)*2)
	for k, v := range m {
		out[k] = v
	}
	add := func(k, v string) {
		if len(k) < 4 || k == v {
			return
		}
		if _, ok := out[k]; !ok {
			out[k] = v
		}
	}
	for k, v := range m {
		tk, tv := strings.TrimSpace(k), strings.TrimSpace(v)
		if tk != k && tv != "" {
			add(tk, tv)
		}
		kl, vl := strings.Split(tk, "\n"), strings.Split(tv, "\n")
		if len(kl) > 1 && len(kl) == len(vl) {
			for i := range kl {
				add(strings.TrimSpace(kl[i]), strings.TrimSpace(vl[i]))
			}
		}
	}
	return out
}

func build(m map[string]string) *catalog {
	c := &catalog{exact: map[string]string{}}
	for k, v := range expand(m) {
		if k == v {
			continue
		}
		if !verbRe.MatchString(k) {
			c.exact[k] = v
			if strings.HasPrefix(k, ", ") && len(k) <= 24 {
				c.suffixes = append(c.suffixes, k)
			}
			if len(strings.TrimSpace(k)) >= 6 && (strings.HasSuffix(k, " ") || strings.HasSuffix(k, ":") || strings.HasSuffix(k, ">")) {
				c.prefixes = append(c.prefixes, k)
			}
			continue
		}
		locs := verbRe.FindAllStringIndex(k, -1)
		// A capture may span lines only when it is the very end of the
		// key (admin text wrapped by a built-in heading); anywhere else it
		// stays on one line so glued replies split cleanly.
		pat := func(capture string) (*regexp.Regexp, int, error) {
			var sb strings.Builder
			sb.WriteString("(?s)^")
			last, lit := 0, 0
			for n, l := range locs {
				sb.WriteString(regexp.QuoteMeta(k[last:l[0]]))
				lit += l[0] - last
				if k[l[0]:l[1]] == "%%" {
					sb.WriteString("%")
				} else if n == len(locs)-1 && l[1] == len(k) {
					sb.WriteString("(.*?)")
				} else {
					sb.WriteString(capture)
				}
				last = l[1]
			}
			sb.WriteString(regexp.QuoteMeta(k[last:]))
			lit += len(k) - last
			sb.WriteString("$")
			re, err := regexp.Compile(sb.String())
			return re, lit, err
		}
		re, lit, err := pat("([^\\n]*?)")
		loose, _, err2 := pat("(.*?)")
		if err != nil || err2 != nil || lit < 4 {
			continue
		}
		c.templates = append(c.templates, template{re, loose, v, lit})
	}
	sort.Slice(c.templates, func(i, j int) bool { return c.templates[i].lit > c.templates[j].lit })
	sort.Slice(c.prefixes, func(i, j int) bool { return len(c.prefixes[i]) > len(c.prefixes[j]) })
	return c
}

// fill puts the captured values back into the translated template. A verb
// written as %[n]s takes the n-th captured value, so a translation may reorder
// placeholders; a plain verb takes the next value in order.
func fill(value string, caps []string) string {
	i := 0
	return verbRe.ReplaceAllStringFunc(value, func(v string) string {
		if v == "%%" {
			return "%"
		}
		m := verbRe.FindStringSubmatch(v)
		n := 0
		if m[2] != "" {
			n, _ = strconv.Atoi(m[2])
		} else {
			i++
			n = i
		}
		if n >= 1 && n <= len(caps) {
			return caps[n-1]
		}
		return v
	})
}

func (c *catalog) piece(s string) (string, bool) {
	if v, ok := c.exact[s]; ok {
		return v, true
	}
	for _, t := range c.templates {
		if m := t.re.FindStringSubmatch(s); m != nil {
			return fill(t.value, c.words(m[1:])), true
		}
	}
	return "", false
}

// words translates a captured value that is itself a built-in single word,
// such as the "banned" in "Users that flood will be banned." Anything else,
// admin text and names included, is left exactly as it came.
func (c *catalog) words(caps []string) []string {
	out := make([]string, len(caps))
	for i, v := range caps {
		out[i] = v
		if wordRe.MatchString(v) {
			if t, ok := c.exact[v]; ok {
				out[i] = t
			} else if t, ok := c.modeWords[v]; ok {
				out[i] = t
			}
		}
	}
	return out
}

func (c *catalog) line(s string) (string, bool) {
	if s == "" {
		return s, false
	}
	if v, ok := c.piece(s); ok {
		return v, true
	}
	if t := strings.TrimSpace(s); t != s && t != "" {
		if v, ok := c.piece(t); ok {
			i := strings.Index(s, t)
			return s[:i] + strings.TrimSpace(v) + s[i+len(t):], true
		}
	}
	for _, p := range c.prefixes {
		if len(s) > len(p) && strings.HasPrefix(s, p) {
			return c.exact[p] + s[len(p):], true
		}
	}
	for _, x := range c.suffixes {
		if len(s) > len(x) && strings.HasSuffix(s, x) {
			v := c.exact[x]
			if !strings.HasPrefix(v, ", ") && !strings.HasPrefix(v, ",") {
				v = ", " + strings.TrimLeft(v, " ")
			}
			return s[:len(s)-len(x)] + v, true
		}
	}
	return s, false
}

// Translate returns text in lang. English, unknown languages and text with no
// built-in match come back unchanged.
func Translate(lang, text string) string {
	if lang == "" || lang == "en" || text == "" {
		return text
	}
	c := get(lang)
	if c == nil {
		return text
	}
	if v, ok := c.piece(text); ok {
		return v
	}
	lines := strings.Split(text, "\n")
	changed := false
	for i, l := range lines {
		if v, ok := c.line(l); ok {
			lines[i] = v
			changed = true
		}
	}
	if !changed {
		for _, t := range c.templates {
			if m := t.loose.FindStringSubmatch(text); m != nil {
				return fill(t.value, c.words(m[1:]))
			}
		}
		return text
	}
	return strings.Join(lines, "\n")
}
