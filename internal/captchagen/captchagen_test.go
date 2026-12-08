package captchagen

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func has(v []string, s string) bool {
	for _, x := range v {
		if x == s {
			return true
		}
	}
	return false
}

func TestMathAnswerIsOneOfNineUniqueButtons(t *testing.T) {
	for seed := int64(0); seed < 200; seed++ {
		c := New("math", rand.New(rand.NewSource(seed)))
		if len(c.Opts) != 9 || !has(c.Opts, c.Answer) {
			t.Fatalf("seed %d: %+v", seed, c)
		}
		u := map[string]bool{}
		for _, o := range c.Opts {
			if u[o] {
				t.Fatalf("seed %d: duplicate %s", seed, o)
			}
			u[o] = true
		}
		var a, b int
		var op string
		for _, s := range []string{"+", "-", "x"} {
			if l, r, ok := strings.Cut(strings.TrimSuffix(c.Text, "=?"), s); ok && l != "" {
				a, _ = strconv.Atoi(l)
				b, _ = strconv.Atoi(r)
				op = s
				break
			}
		}
		want := map[string]int{"+": a + b, "-": a - b, "x": a * b}[op]
		if c.Answer != strconv.Itoa(want) {
			t.Fatalf("seed %d: %s answer %s", seed, c.Text, c.Answer)
		}
	}
}

func TestTextAnswerIsSixCharsAmongNineButtons(t *testing.T) {
	c := New("text", rand.New(rand.NewSource(5)))
	if len(c.Answer) != 6 || len(c.Opts) != 9 || !has(c.Opts, c.Answer) || c.Text != c.Answer {
		t.Fatalf("%+v", c)
	}
}

func TestText2KeyboardHoldsEveryAnswerCharacter(t *testing.T) {
	for seed := int64(0); seed < 100; seed++ {
		c := New("text2", rand.New(rand.NewSource(seed)))
		if len(c.Answer) != 6 || len(c.Opts) != 15 {
			t.Fatalf("%+v", c)
		}
		left := append([]string(nil), c.Opts...)
		for _, ch := range c.Answer {
			found := false
			for i, o := range left {
				if o == string(ch) {
					left = append(left[:i], left[i+1:]...)
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("seed %d: %q missing from keyboard %v", seed, ch, c.Opts)
			}
		}
	}
}

func TestCheckIgnoresCaseAndRejectsEmpty(t *testing.T) {
	c := Challenge{Answer: "4zna7u"}
	if !Check(c, "4ZnA7u") || Check(c, "") || Check(c, "4zna7") {
		t.Fatal("Check misjudged")
	}
}

func TestPromptMatchesCapture(t *testing.T) {
	const note = "Note: If you can't see the full picture, try opening it."
	cases := map[string]string{
		Prompt("math", 3, false):  "Please complete the above CAPTCHA! You have 3/3 tries left.\n\n" + note,
		Prompt("text", 3, false):  "Please complete the above CAPTCHA! You have 3/3 tries left.\n\n" + note,
		Prompt("math", 2, true):   "CAPTCHA failed - please try again. 2/3 attempts remaining.\n\n" + note,
		Prompt("text2", 3, false): "Please complete the above CAPTCHA! You have 3/3 tries left.\n\nTo solve, select each character on the keyboard below, in order, from left to right.\n\n" + note,
		Prompt("text2", 1, true):  "CAPTCHA failed - please try again. 1/3 attempts remaining.\n\nTo solve, select each character on the keyboard below, in order, from left to right.\n\n" + note,
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
	if Passed != "Congratulations, you've passed the CAPTCHA. You've been unmuted in the chat.\n\nYou can now return to the chat." {
		t.Error("Passed wording")
	}
	if OutOfTries != "You are out of attempts. You have been removed from the chat." {
		t.Error("OutOfTries wording")
	}
}
