package dedupe

import (
	"sync"
	"time"
)

type Cache struct {
	mu       sync.Mutex
	capacity int
	ttl      time.Duration
	items    map[string]time.Time
}

func New(capacity int, ttl time.Duration) *Cache {
	return &Cache{capacity: capacity, ttl: ttl, items: make(map[string]time.Time)}
}

func (c *Cache) Seen(key string) bool {
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	for item, at := range c.items {
		if now.Sub(at) >= c.ttl {
			delete(c.items, item)
		}
	}
	if _, ok := c.items[key]; ok {
		return true
	}
	if len(c.items) >= c.capacity {
		var oldest string
		var oldestAt time.Time
		for item, at := range c.items {
			if oldest == "" || at.Before(oldestAt) {
				oldest, oldestAt = item, at
			}
		}
		delete(c.items, oldest)
	}
	c.items[key] = now
	return false
}
