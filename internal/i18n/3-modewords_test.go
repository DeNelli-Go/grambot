package i18n

import "testing"

func TestModeWordsTranslate(t *testing.T) {
	got := Translate("zh-cn", "\nUsers that flood will be banned.")
	if got == "\nUsers that flood will be banned." {
		t.Fatalf("not translated: %q", got)
	}
	if want := "已封禁"; !contains(got, want) {
		t.Fatalf("missing %q in %q", want, got)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
