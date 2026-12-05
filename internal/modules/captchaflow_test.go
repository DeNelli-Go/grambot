package modules

import "testing"

func TestCaptchaPayload(t *testing.T) {
	if id, ok := captchaPayload("cap_1006052462355"); !ok || id != -1006052462355 {
		t.Fatalf("got %d %v", id, ok)
	}
	for _, bad := range []string{"", "cap_", "cap_x", "cap_-5", "cap_0", "rules", "1006052462355"} {
		if _, ok := captchaPayload(bad); ok {
			t.Fatalf("%q must not parse", bad)
		}
	}
}
