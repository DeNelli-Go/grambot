package i18n

import (
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The /setlang picker languages. Every one needs a full catalog.
var pickerLangs = []string{
	"en", "en-pt", "ml", "hi", "ar", "az", "be", "bg", "ca", "de", "el", "es",
	"es-ar", "es-co", "fa", "fi", "fil", "fr", "he", "hu", "id", "it", "ko",
	"ms", "nl", "pl", "pt", "pt-br", "ro", "ru", "sr", "sr-cs", "ta", "te",
	"tr", "uk", "uz", "vi", "zh-cn", "zh-tw", "cs",
}

// tokens lists what must survive translation. Printf verbs may be reordered
// (written %[n]s), so they are compared as a sorted set; everything else keeps
// its order.
func tokens(s string) []string {
	var verbs, rest []string
	for _, t := range TokenRe.FindAllString(s, -1) {
		if strings.HasPrefix(t, "%") {
			verbs = append(verbs, indexRe.ReplaceAllString(t, "%"))
		} else {
			rest = append(rest, t)
		}
	}
	sort.Strings(verbs)
	return append(verbs, rest...)
}

var indexRe = regexp.MustCompile(`^%\[\d+\]`)

func TestEveryLanguageHasEveryKey(t *testing.T) {
	en := Load("en")
	if len(en) < 500 {
		t.Fatalf("English catalog too small: %d keys", len(en))
	}
	for _, lang := range pickerLangs {
		cat := Load(lang)
		if cat == nil {
			t.Errorf("%s: no catalog", lang)
			continue
		}
		for k := range en {
			v, ok := cat[k]
			if !ok || strings.TrimSpace(v) == "" {
				t.Errorf("%s: missing key %q", lang, k)
			}
		}
		for k := range cat {
			if _, ok := en[k]; !ok {
				t.Errorf("%s: unknown key %q", lang, k)
			}
		}
	}
}

func TestPlaceholdersAndHTMLSurvive(t *testing.T) {
	en := Load("en")
	for _, lang := range pickerLangs {
		for k, v := range Load(lang) {
			if !reflect.DeepEqual(tokens(k), tokens(v)) {
				t.Errorf("%s: tokens differ for %q: %v vs %v", lang, k, tokens(k), tokens(v))
			}
			if strings.Count(k, "\n") != strings.Count(v, "\n") {
				t.Errorf("%s: line count differs for %q", lang, k)
			}
		}
	}
	_ = en
}

func TestTranslateBuiltinAndKeepCustom(t *testing.T) {
	cat := Load("de")
	const key = "Closed this topic."
	if cat[key] == key || cat[key] == "" {
		t.Fatalf("de should translate %q", key)
	}
	if got := Translate("de", key); got != cat[key] {
		t.Errorf("Translate = %q, want %q", got, cat[key])
	}
	if got := Translate("en", key); got != key {
		t.Errorf("English changed: %q", got)
	}
	if got := Translate("xx", key); got != key {
		t.Errorf("unknown language changed: %q", got)
	}
	// Text an admin wrote is not in the catalog and is never touched.
	custom := "Closed this topic. Please read the pinned rules before posting!"
	if got := Translate("de", "Rules\n"+custom); !strings.Contains(got, custom) {
		t.Errorf("custom text changed: %q", got)
	}
}

func TestTemplateKeepsCapturedAdminText(t *testing.T) {
	// A built-in template wrapped around admin text: the template is
	// translated and the admin text comes through byte for byte.
	m := map[string]string{"The rules for %s are:\n\n%s": "Die Regeln für %s lauten:\n\n%s"}
	c := build(m)
	admin := "Be nice <b>always</b>.\nNo spam, 100% serious."
	got, ok := c.piece("The rules for Test Group are:\n\n" + admin)
	if !ok {
		t.Fatal("template did not match")
	}
	want := "Die Regeln für Test Group lauten:\n\n" + admin
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestTrimmedAndLineKeys(t *testing.T) {
	m := expand(map[string]string{
		"Admins in %s:\n":         "Admins in %s (x):\n",
		"\nNote: up to date":      "\nNote: fresh",
		"One line\nTwo line here": "Uno\nDos",
	})
	for k, v := range map[string]string{
		"Admins in %s:":    "Admins in %s (x):",
		"Note: up to date": "Note: fresh",
		"Two line here":    "Dos",
	} {
		if m[k] != v {
			t.Errorf("expand missing %q: got %q", k, m[k])
		}
	}
}

func TestGluedReplyKeepsEveryLine(t *testing.T) {
	c := build(map[string]string{
		"Flood is on in %s.":  "Flut an in %s.",
		"\nUsers will be %s.": "\nNutzer werden %s.",
		"Rules for %s:\n%s":   "Regeln fuer %s:\n%s",
	})
	text := "Flood is on in Chat.\nUsers will be banned."
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if v, ok := c.line(l); ok {
			lines[i] = v
		}
	}
	got := strings.Join(lines, "\n")
	want := "Flut an in Chat.\nNutzer werden banned."
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
	if v, ok := c.piece(text); ok {
		t.Errorf("whole text must not match a single-line template, got %q", v)
	}
}

func TestSuffixTail(t *testing.T) {
	c := build(map[string]string{", owner": ", Eigentümer"})
	got, ok := c.line("- @someone, owner")
	if !ok || got != "- @someone, Eigentümer" {
		t.Errorf("got %q %v", got, ok)
	}
}

func TestCapturedWordIsTranslated(t *testing.T) {
	c := build(map[string]string{
		"Users will be %s.": "Nutzer werden %s.",
		"banned":            "gebannt",
	})
	if got, _ := c.line("Users will be banned."); got != "Nutzer werden gebannt." {
		t.Errorf("got %q", got)
	}
	if got, _ := c.line("Users will be Denelli."); got != "Nutzer werden Denelli." {
		t.Errorf("name must stay: %q", got)
	}
}

func TestSuffixTailKeepsComma(t *testing.T) {
	c := build(map[string]string{", owner": "Eigentümer"})
	if got, _ := c.line("- @x, owner"); got != "- @x, Eigentümer" {
		t.Errorf("got %q", got)
	}
}
