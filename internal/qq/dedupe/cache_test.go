package dedupe

import (
	"testing"
	"time"
)

func TestCacheSuppressesUntilTTL(t *testing.T) {
	cache := New(2, 20*time.Millisecond)
	if cache.Seen("one") {
		t.Fatal("first value was considered a duplicate")
	}
	if !cache.Seen("one") {
		t.Fatal("second value was not considered a duplicate")
	}
	time.Sleep(25 * time.Millisecond)
	if cache.Seen("one") {
		t.Fatal("expired value was considered a duplicate")
	}
}
