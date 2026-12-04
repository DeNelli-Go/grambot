package modules

import "testing"

func TestFloodConsecutive(t *testing.T) {
	var f floodTracker
	for i := 1; i <= 4; i++ {
		if f.add(1, i, 100, 5, 0, 0) != nil {
			t.Fatalf("flagged at %d", i)
		}
	}
	if hit := f.add(1, 5, 100, 5, 0, 0); len(hit) != 5 {
		t.Fatalf("hit = %v", hit)
	}
	// another user in between resets the streak
	f.add(1, 6, 100, 5, 0, 0)
	f.add(2, 7, 100, 5, 0, 0)
	for i := 0; i < 3; i++ {
		if f.add(1, 8+i, 100, 5, 0, 0) != nil {
			t.Fatal("streak should have been reset")
		}
	}
}

func TestFloodTimed(t *testing.T) {
	var f floodTracker
	// 3 messages in 10s, interleaved so the consecutive rule never fires
	if f.add(1, 1, 100, 0, 3, 10) != nil || f.add(2, 2, 101, 0, 3, 10) != nil {
		t.Fatal("early flag")
	}
	f.add(1, 3, 102, 0, 3, 10)
	if hit := f.add(1, 4, 103, 0, 3, 10); len(hit) != 3 {
		t.Fatalf("hit = %v", hit)
	}
	// old messages fall out of the window
	var g floodTracker
	g.add(1, 1, 100, 0, 3, 10)
	g.add(2, 2, 101, 0, 3, 10)
	g.add(1, 3, 105, 0, 3, 10)
	if g.add(1, 4, 120, 0, 3, 10) != nil {
		t.Fatal("expired messages counted")
	}
}

func TestParseFloodTime(t *testing.T) {
	if n, bad := parseFloodTime("10s"); n != 10 || bad != "" {
		t.Errorf("10s = %d %q", n, bad)
	}
	if n, _ := parseFloodTime("2m"); n != 120 {
		t.Errorf("2m = %d", n)
	}
	if _, bad := parseFloodTime("10"); bad != "'10' isn't a valid time - 0 is not a valid time char; expected one of w/d/h/m (weeks, days, hours, minutes)" {
		t.Errorf("10: %q", bad)
	}
	if _, bad := parseFloodTime("abc"); bad != "'abc' isn't a valid time - ab is not a valid number" {
		t.Errorf("abc: %q", bad)
	}
}
