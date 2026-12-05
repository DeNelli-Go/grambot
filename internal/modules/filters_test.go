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
