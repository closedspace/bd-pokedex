package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	sync.RWMutex
	data map[string]cacheEntry

	reapInterval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		data:         make(map[string]cacheEntry),
		reapInterval: interval,
	}
	go c.reapLoop()
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.Lock()
	defer c.Unlock()
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.RLock()
	defer c.RUnlock()
	entry, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.reapInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.Reap()
		}
	}
}

func (c *Cache) Reap() {
	c.Lock()
	defer c.Unlock()
	for k, v := range c.data {
		if time.Since(v.createdAt) > c.reapInterval {
			delete(c.data, k)
		}
	}
}
