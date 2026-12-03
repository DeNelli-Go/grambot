package modules

import (
	"strings"
	"testing"

	"github.com/shamilhabeebnelli/go-gram/gogram"
)

func testFill() fillInfo {
	return fillInfo{User: &gogram.User{ID: 7, FirstName: "John", LastName: "Smith", Username: "john"},
		ChatName: "Test <Chat>", ChatID: -100123, Bot: "goclarabot"}
}

func TestRoseButtonSyntax(t *testing.T) {
	r := renderRose("Hai [Hello](buttonurl:denelli.in)", testFill())
	if r.HTML != "Hai" {
		t.Fatalf("text = %q, want the button syntax stripped", r.HTML)
	}
	if r.Keyboard == nil {
		t.Fatal("expected a keyboard")
	}
	obj := r.Keyboard.Object()
	if !strings.Contains(obj.String(), "https://denelli.in") || !strings.Contains(obj.String(), "Hello") {
		t.Fatalf("keyboard = %s", obj.String())
	}
}

func TestRoseButtonSameRowAndSlashes(t *testing.T) {
	r := renderRose("pick [a](buttonurl://example.com) [b](buttonurl://example.com/x:same) [c](buttonurl://#main)", testFill())
	if r.HTML != "pick" {
		t.Fatalf("text = %q", r.HTML)
	}
	s := r.Keyboard.Object().String()
	for _, want := range []string{"https://example.com", "example.com/x", "start=note_-100123_main"} {
		if !strings.Contains(s, want) {
			t.Errorf("keyboard missing %q: %s", want, s)
		}
	}
}

func TestRoseMarkdown(t *testing.T) {
	cases := map[string]string{
		"*bold* and _it_":             "<b>bold</b> and <i>it</i>",
		"__under__ ~gone~ ||secret||": "<u>under</u> <s>gone</s> <tg-spoiler>secret</tg-spoiler>",
		"`a*b*c` and snake_case_name": "<code>a*b*c</code> and snake_case_name",
		"[site](example.com)":         `<a href="https://example.com">site</a>`,
		"1 < 2 & 3":                   "1 &lt; 2 &amp; 3",
		">one\n>two\nafter":           "<blockquote>one\ntwo</blockquote>\nafter",
		"```\ncode *x*\n```":          "<pre>code *x*\n</pre>",
	}
	for in, want := range cases {
		if got := markdownToHTML(in); got != want {
			t.Errorf("markdownToHTML(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRoseFillingsAndFlags(t *testing.T) {
	r := renderRose("Hi {first} {last} ({fullname}) {username} id {id} in {chatname} {preview}{nonotif}{protect}", testFill())
	want := "Hi John Smith (John Smith) @john id 7 in Test &lt;Chat&gt;"
	if r.HTML != want {
		t.Fatalf("html = %q, want %q", r.HTML, want)
	}
	if !r.Preview || !r.Silent || !r.Protect {
		t.Fatalf("flags not set: %+v", r)
	}
	m := renderRose("hello {mention}", testFill())
	if m.HTML != `hello <a href="tg://user?id=7">John</a>` {
		t.Fatalf("mention = %q", m.HTML)
	}
}

func TestRoseRulesButtonAndRandom(t *testing.T) {
	r := renderRose("read the rules {rules}", testFill())
	if r.HTML != "read the rules" || !strings.Contains(r.Keyboard.Object().String(), "start=-100123") {
		t.Fatalf("rules button wrong: %q %v", r.HTML, r.Keyboard)
	}
	seen := map[string]bool{}
	for i := 0; i < 60; i++ {
		seen[renderRose("one\n%%%\ntwo", testFill()).HTML] = true
	}
	if !seen["one"] || !seen["two"] || len(seen) != 2 {
		t.Fatalf("random pick should return one of the parts, got %v", seen)
	}
}
