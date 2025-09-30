package cache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	lock sync.RWMutex
	data map[string][]byte
}

func New() *Cache {
	return &Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Has(key []byte) bool {
	c.lock.RLock()
	defer c.lock.RUnlock()

	_, exists := c.data[string(key)]
	return exists
}

func (c *Cache) Delete(key []byte) error {
	c.lock.Lock()
	defer c.lock.Unlock()

	ketyStr := string(key)

	if _, exists := c.data[ketyStr]; !exists {
		return fmt.Errorf("key (%s) not found", ketyStr)
	}

	delete(c.data, ketyStr)
	return nil
}

func (c *Cache) Get(key []byte) ([]byte, error) {
	c.lock.RLock()
	defer c.lock.RUnlock()

	ketyStr := string(key)

	value, exists := c.data[ketyStr]
	if !exists {
		return nil, fmt.Errorf("key (%s) not found", ketyStr)
	}

	return value, nil
}

func (c *Cache) Set(key, value []byte, ttl time.Duration) error {
	c.lock.Lock()
	defer c.lock.Unlock()

	c.data[string(key)] = value
	// Note: TTL handling is not implemented in this simple example.
	return nil
}
