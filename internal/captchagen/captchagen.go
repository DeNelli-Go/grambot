// Package captchagen builds the join captcha challenges and the wording that
// goes with them. It holds no state and does no I/O, so it can be tested alone.
package captchagen

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// Tries is how many attempts a user gets before they are removed.
const Tries = 3

const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

// Challenge is one picture captcha.
type Challenge struct {
	Kind   string   // "math", "text" or "text2"
	Text   string   // what the picture shows
	Answer string   // expected answer, lowercase
	Opts   []string // keyboard labels: 9 answers (math, text) or 15 characters (text2)
}

// Valid reports whether kind is one of the picture modes.
func Valid(kind string) bool { return kind == "math" || kind == "text" || kind == "text2" }

func word(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}

func shuffle(r *rand.Rand, v []string) {
	r.Shuffle(len(v), func(i, j int) { v[i], v[j] = v[j], v[i] })
}

// New draws a fresh challenge of the given kind.
func New(kind string, r *rand.Rand) Challenge {
	switch kind {
	case "text":
		ans := word(r, 6)
		seen := map[string]bool{ans: true}
		opts := []string{ans}
		for len(opts) < 9 {
			w := word(r, 6)
			if !seen[w] {
				seen[w] = true
				opts = append(opts, w)
			}
		}
		shuffle(r, opts)
		return Challenge{Kind: kind, Text: ans, Answer: ans, Opts: opts}
	case "text2":
		ans := word(r, 6)
		opts := make([]string, 0, 15)
		for _, c := range ans {
			opts = append(opts, string(c))
		}
		for len(opts) < 15 {
			opts = append(opts, string(alphabet[r.Intn(len(alphabet))]))
		}
		shuffle(r, opts)
		return Challenge{Kind: kind, Text: ans, Answer: ans, Opts: opts}
	}
	a, b := r.Intn(12)+1, r.Intn(12)+1
	var res int
	var sym string
	switch r.Intn(3) {
	case 0:
		res, sym = a+b, "+"
	case 1:
		res, sym = a-b, "-"
	default:
		res, sym = a*b, "x"
	}
	seen := map[int]bool{res: true}
	opts := []string{strconv.Itoa(res)}
	for len(opts) < 9 {
		n := r.Intn(161) - 60
		if !seen[n] {
			seen[n] = true
			opts = append(opts, strconv.Itoa(n))
		}
	}
	shuffle(r, opts)
	return Challenge{Kind: "math", Text: fmt.Sprintf("%d%s%d=?", a, sym, b), Answer: strconv.Itoa(res), Opts: opts}
}

// Check reports whether picked is the right answer. For text2 picked is every
// tapped character in order. The comparison ignores case.
func Check(c Challenge, picked string) bool {
	return picked != "" && strings.EqualFold(picked, c.Answer)
}

// Prompt is the caption under the picture. left is the number of tries still
// available; failed switches the first line to the retry wording.
func Prompt(kind string, left int, failed bool) string {
	var first string
	if failed {
		first = fmt.Sprintf("CAPTCHA failed - please try again. %d/%d attempts remaining.", left, Tries)
	} else {
		first = fmt.Sprintf("Please complete the above CAPTCHA! You have %d/%d tries left.", left, Tries)
	}
	if kind == "text2" {
		first += "\n\nTo solve, select each character on the keyboard below, in order, from left to right."
	}
	return first + "\n\nNote: If you can't see the full picture, try opening it."
}

// Wording shown when the captcha ends.
const (
	Passed     = "Congratulations, you've passed the CAPTCHA. You've been unmuted in the chat.\n\nYou can now return to the chat."
	OutOfTries = "You are out of attempts. You have been removed from the chat."
)
