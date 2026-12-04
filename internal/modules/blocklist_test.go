package modules

import "testing"

func TestParseTriggers(t *testing.T) {
	tr, re := parseTriggers("badword\n\"the admins suck\" Respect your admins!\ntwo words")
	if len(tr) != 3 || tr[0] != "badword" || tr[1] != "the admins suck" || re[1] != "Respect your admins!" || tr[2] != "two" || re[2] != "words" {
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
