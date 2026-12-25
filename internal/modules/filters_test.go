package modules

import (
	"reflect"
	"testing"
)

func TestParseFilterArgs(t *testing.T) {
	cases := []struct {
		in   string
		want []string
		rest string
	}{
		{"puppies I love puppies!", []string{"puppies"}, "I love puppies!"},
		{`"I love dogs" I love dogs too!`, []string{"i love dogs"}, "I love dogs too!"},
		{`(hi, hello, hey, "hi there") Hello to you too!`, []string{"hi", "hello", "hey", "hi there"}, "Hello to you too!"},
		{"dog", []string{"dog"}, ""},
		{"prefix:/command You sent a /command", []string{"prefix:/command"}, "You sent a /command"},
		{`"exact:hi there" Please avoid chit chat`, []string{"exact:hi there"}, "Please avoid chit chat"},
		{"", nil, ""},
	}
	for _, c := range cases {
		got, rest := parseFilterArgs(c.in)
		if !reflect.DeepEqual(got, c.want) || rest != c.rest {
			t.Errorf("parseFilterArgs(%q) = %v, %q; want %v, %q", c.in, got, rest, c.want, c.rest)
		}
	}
}

func TestFilterMatches(t *testing.T) {
	yes := [][2]string{
		{"puppies", "I really like puppies, a lot"},
		{"puppies", "PUPPIES!"},
		{"i love dogs", "so i love dogs, honestly"},
		{"prefix:/command", "/command now"},
		{"exact:hi", "Hi"},
	}
	no := [][2]string{
		{"puppies", "puppiesandkittens"},
		{"dog", "dogs are fine"},
		{"prefix:/command", "say /command"},
		{"exact:hi", "hi there"},
	}
	for _, c := range yes {
		if !filterMatches(c[0], c[1]) {
			t.Errorf("%q should match %q", c[0], c[1])
		}
	}
	for _, c := range no {
		if filterMatches(c[0], c[1]) {
			t.Errorf("%q should not match %q", c[0], c[1])
		}
	}
	if n, ok := findFilter([]string{"hi", "hi there"}, "well hi there"); !ok || n != "hi there" {
		t.Errorf("longest trigger should win, got %q", n)
	}
}

func TestFilterFiresOnCommandText(t *testing.T) {
	for _, text := range []string{"/pingx", "/pingx@somebot", "/rules@somebot pingx", "hey /pingx"} {
		if n, ok := findFilter([]string{"pingx"}, text); !ok || n != "pingx" {
			t.Fatalf("filter should fire on %q", text)
		}
	}
}

// A filter reply that is nothing but a button renders to an empty message, so
// the filter is saved, shows up in /filters and then never sends anything. The
// label becomes the text so the button still goes out.
func TestButtonOnlyReplySendsItsLabel(t *testing.T) {
	raw := "[📥 DOWNLOAD 📥](buttonurl://https://t.me/Emily_in_Paris_Series_all)"
	r := renderFmt(raw, fillInfo{})
	if r.HTML != "" {
		t.Fatalf("button-only reply should render no text, got %q", r.HTML)
	}
	if r.Keyboard == nil {
		t.Fatal("button-only reply should still carry its button")
	}
	if got, want := r.replyText(), "📥 DOWNLOAD 📥"; got != want {
		t.Fatalf("replyText = %q, want %q", got, want)
	}
	if !buttonOnlyReply(raw, fillInfo{}) {
		t.Fatal("a reply with no text and a button is button-only")
	}
}

// Text next to a button keeps its own text: the label is only a fallback.
func TestReplyTextPrefersTheText(t *testing.T) {
	raw := "Get it here\n[📥 DOWNLOAD 📥](buttonurl://https://t.me/x)"
	r := renderFmt(raw, fillInfo{})
	if got, want := r.replyText(), "Get it here"; got != want {
		t.Fatalf("replyText = %q, want %q", got, want)
	}
	if buttonOnlyReply(raw, fillInfo{}) {
		t.Fatal("a reply with text of its own is not button-only")
	}
}

// A reply with neither text nor buttons sends nothing, as before.
func TestReplyTextEmptyReplySendsNothing(t *testing.T) {
	r := renderFmt("{user}", fillInfo{})
	if got := r.replyText(); got != "" {
		t.Fatalf("replyText = %q, want nothing", got)
	}
}

// The label is escaped because replies go out as HTML.
func TestReplyTextEscapesTheLabel(t *testing.T) {
	r := renderFmt("[a & b](buttonurl://https://t.me/x)", fillInfo{})
	if got, want := r.replyText(), "a &amp; b"; got != want {
		t.Fatalf("replyText = %q, want %q", got, want)
	}
}

// The five filters of the reported chat must all be found by the phrase that
// triggers them; only the reply content decided whether they answered.
func TestPhraseFiltersMatchAsTyped(t *testing.T) {
	names := []string{"doomsday", "dune", "emily in paris", "harry potter", "ramayana"}
	for _, text := range []string{"emily in paris", "Emily in Paris", "emily in paris!", "so, emily in paris it is"} {
		if got, ok := findFilter(names, text); !ok || got != "emily in paris" {
			t.Errorf("findFilter(%q) = %q, %v; want \"emily in paris\"", text, got, ok)
		}
	}
	if got, ok := findFilter(names, "harry potter"); !ok || got != "harry potter" {
		t.Errorf("harry potter should match, got %q, %v", got, ok)
	}
	// The matching rules themselves are unchanged.
	for _, c := range []struct{ trigger, text string }{
		{"prefix:/command", "/command now"},
		{"exact:hi", "hi"},
	} {
		if !filterMatches(c.trigger, c.text) {
			t.Errorf("%q should still match %q", c.trigger, c.text)
		}
	}
	if filterMatches("exact:hi", "hi there") {
		t.Error("exact: must still need the whole text")
	}
}
