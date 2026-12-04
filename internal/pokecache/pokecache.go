package pokecache

type Cache struct {
	data map[string][]byte
}

func NewCache() Cache {
	return Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.data[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	if val, ok := c.data[key]; ok {
		return val, true
	}
	return nil, false
}
