package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	Data map[string]cacheEntry
	mu   sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		Data: make(map[string]cacheEntry),
	}
	go c.reapLoop(interval)

	return c
}

func (c *Cache) reapLoop(interval time.Duration) {
	if interval > 0 {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			c.mu.Lock()
			for k, v := range c.Data {
				if time.Since(v.createdAt) > interval {
					delete(c.Data, k)
				}
			}
			c.mu.Unlock()
		}
	} else {
		fmt.Println("interval must be greater than zero")
	}

}
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Data[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if val, ok := c.Data[key]; ok {
		return val.val, true
	}
	return nil, false
}
