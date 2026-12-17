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
	memory map[string]cacheEntry
	mu     *sync.RWMutex
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.memory[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.memory[key]
	return entry.val, ok
}

func (c Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.reap(interval)
	}
}

func (c Cache) reap(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, entry := range c.memory {
		if now.Sub(entry.createdAt) > interval {
			delete(c.memory, key)
		}
	}
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		memory: map[string]cacheEntry{},
		mu:     &sync.RWMutex{},
	}

	go cache.reapLoop(interval)

	return cache
}
