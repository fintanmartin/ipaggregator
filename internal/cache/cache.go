package cache

import (
	"fmt"
	"sync"
)

type Cache struct {
	store map[string]any
	mu    sync.RWMutex
}

func New() *Cache {
	return &Cache{
		store: make(map[string]any),
		mu:    sync.RWMutex{},
	}
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, exists := c.store[key]
	return value, exists
}

func (c *Cache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = value
}

func (c *Cache) Increment(key string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, exists := c.store[key]
	if !exists {
		c.store[key] = 1
		return 1, nil
	}

	intValue, ok := value.(int)
	if !ok {
		return 0, fmt.Errorf("value for key %s is not an integer", key)
	}

	intValue++
	c.store[key] = intValue
	return intValue, nil
}
