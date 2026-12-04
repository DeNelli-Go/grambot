package modules

import "testing"

func TestParseTriggers(t *testing.T) {
	tr, re := parseTriggers("badword\nsecond")
	if len(tr) != 1 || tr[0] != "badword" || re[0] != "" {
		t.Fatalf("got %v %v", tr, re)
	}
	tr, re = parseTriggers("\"the admins suck\" Respect your admins!")
	if len(tr) != 1 || tr[0] != "the admins suck" || re[0] != "Respect your admins!" {
		t.Fatalf("got %v %v", tr, re)
	}
	tr, re = parseTriggers("two words")
	if tr[0] != "two" || re[0] != "words" {
		t.Fatalf("got %v %v", tr, re)
	}
	if tr, _ := parseTriggers("  "); len(tr) != 0 {
		t.Fatal("blank input must give no triggers")
	}
}

func TestMatchesWord(t *testing.T) {
	if !matchesWord("this is a BadWord!", "badword") || matchesWord("badwords", "badword") {
		t.Fatal("whole-word matching broken")
	}
	if !matchesWord("the admins suck, really", "the admins suck") {
		t.Fatal("phrase match broken")
	}
}

func TestBlocklistModeText(t *testing.T) {
	if got := blocklistModeText("warn", 0); got != "Users who say any blocklisted words will now have their message deleted, and then be warned" {
		t.Fatal(got)
	}
}

func TestOnePhrase(t *testing.T) {
	if p, ok := onePhrase("\"A b\""); !ok || p != "a b" {
		t.Fatal(p, ok)
	}
	if _, ok := onePhrase("\"a\" \"b\""); ok {
		t.Fatal("several quoted names must be rejected")
	}
	if p, _ := onePhrase("a, b"); p != "a, b" {
		t.Fatal(p)
	}
}
