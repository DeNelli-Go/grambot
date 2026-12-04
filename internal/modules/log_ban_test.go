package modules

import "testing"

func TestBanLogLine(t *testing.T) {
	got := buildLogText("BAN", "Test Chat", 1, "Admin", 2, "User", "", reasonExtra("spam"))
	for _, want := range []string{"#BAN</a>:", "<b>Chat</b>: Test Chat", "<b>User</b>: User (ID: <code>2</code>)", "<b>Reason</b>: spam"} {
		if !contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if reasonExtra("  ") != "" {
		t.Error("blank reason must give no line")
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
