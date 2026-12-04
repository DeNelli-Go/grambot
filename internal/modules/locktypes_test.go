package modules

import "testing"

func TestRoseLockTypesUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range roseLockTypes {
		if seen[l] {
			t.Fatalf("duplicate lock type %q", l)
		}
		seen[l] = true
	}
	if len(roseLockTypes) != 52 {
		t.Fatalf("want 52 lock types, got %d", len(roseLockTypes))
	}
}
