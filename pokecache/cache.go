package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt      time.Time
	expirationTime time.Time
	val            []byte
}
type Cache struct {
	mu      sync.Mutex
	Content map[string]cacheEntry
}

func NewCache(interval time.Duration) *Cache {

	cache := Cache{
		Content: map[string]cacheEntry{},
	}

	ticker := time.NewTicker(interval)
	go reapLoop(&cache, ticker)
	return &cache
}

func (c *Cache) Add(key string, val []byte, cacheDuration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.Content[key] = cacheEntry{
		val:            val,
		createdAt:      now,
		expirationTime: now.Add(cacheDuration),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.Content[key]
	if ok && value.expirationTime.After(time.Now()) {
		return value.val, true
	}
	return nil, false
}

func reapLoop(cache *Cache, ticker *time.Ticker) {
	for c := range ticker.C {
		cache.mu.Lock()
		for key, value := range cache.Content {
			if value.expirationTime.Compare(c) == -1 {
				delete(cache.Content, key)
			}
		}
		cache.mu.Unlock()
	}
}
