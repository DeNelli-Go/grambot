package modules

import "testing"

func TestLockTypesUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range lockTypeList {
		if seen[l] {
			t.Fatalf("duplicate lock type %q", l)
		}
		seen[l] = true
	}
	if len(lockTypeList) != 52 {
		t.Fatalf("want 52 lock types, got %d", len(lockTypeList))
	}
}
