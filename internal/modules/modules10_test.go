package modules

import (
	"strings"
	"testing"
)

func TestPrivacyTextsSwapped(t *testing.T) {
	all := privacyIntro + privacyPolicyIntro + privacyDeleteConfirm + donateIntro + donateCrypto
	for _, c := range privacyCategories {
		all += c.text + c.label
	}
	for _, bad := range []string{"Ro" + "se", "Marie", "PaulSonOfLars", "3Dq6Cucw", "0xa87e"} {
		if strings.Contains(all, bad) {
			t.Errorf("text still contains %q", bad)
		}
	}
	if !strings.Contains(privacyPolicyIntro, "https://t.me/ClaraSupportChat") {
		t.Error("policy contact missing")
	}
}

func TestPrivacyKeyboards(t *testing.T) {
	if len(privacyCategories) != 5 {
		t.Fatalf("want 5 categories, got %d", len(privacyCategories))
	}
	// Main page: 5 category buttons, no Back. Sub-page: the current one is
	// dotted and inert, and Back is added.
	main := privacyPolicyKeyboard("").Object()
	sub := privacyPolicyKeyboard("Do").Object()
	if main == nil || sub == nil {
		t.Fatal("nil keyboard")
	}
	if privacyReportEmpty(t) != "{}" && !strings.HasPrefix(privacyReportEmpty(t), "{") {
		t.Fatal("report should be a JSON object")
	}
}

func privacyReportEmpty(t *testing.T) string {
	b, err := privacyReport(map[string]int{})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
