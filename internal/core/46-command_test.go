package core

import "testing"

func TestCommandForUs(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"/warn user", true},
		{"/warn@goclarabot user", true},
		{"/warn@GoClaraBot", true},
		{"/warn@someotherbot user", false},
		{"/notes@someotherbot", false},
	}
	for _, c := range cases {
		if got := commandForUs(c.text, "goclarabot"); got != c.want {
			t.Errorf("commandForUs(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}
