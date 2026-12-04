package core

import "testing"

func TestDropIf(t *testing.T) {
	var c ttlCache[adminKey, bool]
	c.put(adminKey{1, 10}, true, adminTTL)
	c.put(adminKey{1, 11}, true, adminTTL)
	c.put(adminKey{2, 10}, true, adminTTL)
	c.dropIf(func(k adminKey) bool { return k.chat == 1 })
	if _, ok := c.get(adminKey{1, 10}); ok {
		t.Fatal("chat 1 entries should be gone")
	}
	if _, ok := c.get(adminKey{2, 10}); !ok {
		t.Fatal("chat 2 entry should stay")
	}
}

func TestRandomID(t *testing.T) {
	if RandomID() == RandomID() {
		t.Fatal("random ids collided")
	}
}
