package modules

import "testing"

func TestParseImport(t *testing.T) {
	good := []byte(`{"notes":{"a":{"text":"hi"}},"filters":{"x":"y"},"settings":{}}`)
	e, err := parseImport(good)
	if err != nil || e.Notes["a"].Text != "hi" || e.Filters["x"] != "y" {
		t.Fatalf("good export failed: %+v %v", e, err)
	}
	if _, err := parseImport([]byte(`not json`)); err == nil {
		t.Fatal("garbage must fail")
	}
	if _, err := parseImport([]byte(`{"settings":{}}`)); err == nil {
		t.Fatal("empty export must fail")
	}
	if _, err := parseImport([]byte(`{"settings":{"welcome":true}}`)); err != nil {
		t.Fatalf("settings-only export must pass: %v", err)
	}
}
