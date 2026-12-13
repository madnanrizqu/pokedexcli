package pokecache

import (
	"sync"
)

type Cache struct {
	memory map[string][]byte
	mu *sync.RWMutex
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.memory[key] = val
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, ok := c.memory[key]
	return val, ok
}

func NewCache() Cache {
	return Cache{
		memory: map[string][]byte{},
		mu: &sync.RWMutex{},
	}
}