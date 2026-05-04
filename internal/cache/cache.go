package cache

import (
	"fmt"
	"sync"
	"time"
)

type Object struct {
	Value   any
	Created time.Time
	TTL     time.Duration
}

type Cache struct {
	store      map[string]Object
	mu         sync.RWMutex
	defaultTTL time.Duration
}

func New() *Cache {
	cache := &Cache{
		store:      make(map[string]Object),
		mu:         sync.RWMutex{},
		defaultTTL: 1 * time.Hour,
	}

	// Start a background goroutine to periodically clean up expired entries
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cache.GarbageCollect()
		}
	}()

	return cache
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	object, exists := c.store[key]
	if !exists {
		return nil, false
	}

	if object.TTL > 0 && time.Since(object.Created) > object.TTL {
		delete(c.store, key)
		return nil, false
	}

	return object.Value, true
}

func (c *Cache) Set(key string, value any) {
	c.SetWithTTL(key, value, c.defaultTTL)
}

func (c *Cache) SetWithTTL(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = Object{
		Value:   value,
		Created: time.Now(),
		TTL:     ttl,
	}
}

func (c *Cache) Increment(key string) (int, error) {
	return c.IncrementWithTTL(key, c.defaultTTL)
}

func (c *Cache) IncrementWithTTL(key string, ttl time.Duration) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	object, exists := c.store[key]
	if !exists || object.TTL > 0 && time.Since(object.Created) > object.TTL {
		c.store[key] = Object{
			Value:   1,
			Created: time.Now(),
			TTL:     ttl,
		}
		return 1, nil
	}

	value, ok := object.Value.(int)
	if !ok {
		return 0, fmt.Errorf("value for key %s is not an integer", key)
	}

	value++
	c.store[key] = Object{
		Value:   value,
		Created: time.Now(),
		TTL:     ttl,
	}

	return value, nil
}

func (c *Cache) GarbageCollect() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, object := range c.store {
		if object.TTL > 0 && time.Since(object.Created) > object.TTL {
			delete(c.store, key)
		}
	}
}
