package cache

type Cache struct {
	store map[string]any
}

func New() *Cache {
	return &Cache{
		store: make(map[string]any),
	}
}

func (c *Cache) Get(key string) (any, bool) {
	value, exists := c.store[key]
	return value, exists
}

func (c *Cache) Set(key string, value any) {
	c.store[key] = value
}
