package modules

import "testing"

func TestPurgeIDs(t *testing.T) {
	ch := purgeIDs(10, 10)
	if len(ch) != 1 || len(ch[0]) != 1 || ch[0][0] != 10 {
		t.Fatalf("single: %v", ch)
	}
	ch = purgeIDs(1, 250)
	if len(ch) != 3 || len(ch[0]) != 100 || len(ch[2]) != 50 || ch[2][49] != 250 {
		t.Fatalf("chunks: %d", len(ch))
	}
}
