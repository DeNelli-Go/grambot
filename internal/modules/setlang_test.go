package modules

import "testing"

func TestLangPicker(t *testing.T) {
	if len(langPicker) != 40 {
		t.Fatalf("want 40 picker entries, got %d", len(langPicker))
	}
	for _, c := range []string{"ML-IN", "hi", "EN-GB", "en"} {
		if _, ok := translatedLang(c); !ok {
			t.Errorf("%s should be translated", c)
		}
	}
	for _, c := range []string{"fr", "EN-PT", ""} {
		if _, ok := translatedLang(c); ok {
			t.Errorf("%s should fall back to English", c)
		}
	}
	if l, _ := translatedLang("ML-IN"); l != "ml" {
		t.Errorf("ML-IN maps to %q", l)
	}
}
