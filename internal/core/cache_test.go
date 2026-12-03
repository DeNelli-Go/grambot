package core

import (
	"testing"
	"time"
)

func TestTTLCacheExpires(t *testing.T) {
	now := time.Unix(1000, 0)
	c := &ttlCache[string, int]{now: func() time.Time { return now }}
	c.put("a", 7, time.Minute)
	if v, ok := c.get("a"); !ok || v != 7 {
		t.Fatalf("fresh entry missing: %v %v", v, ok)
	}
	now = now.Add(59 * time.Second)
	if _, ok := c.get("a"); !ok {
		t.Fatal("entry should live until its ttl")
	}
	now = now.Add(2 * time.Second)
	if _, ok := c.get("a"); ok {
		t.Fatal("entry should expire after its ttl")
	}
	c.put("b", 1, time.Minute)
	c.drop("b")
	if _, ok := c.get("b"); ok {
		t.Fatal("dropped entry still present")
	}
}
