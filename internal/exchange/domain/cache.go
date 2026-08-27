package domain

import (
	"sync"
	"time"
)

type CacheKey struct {
	SPI       uint64
	MessageID uint32
}
type Response struct {
	Bytes     []byte
	ExpiresAt time.Time
}
type ResponseCache struct {
	mu    sync.Mutex
	items map[CacheKey]Response
	ttl   time.Duration
}

func NewResponseCache(ttl time.Duration) *ResponseCache {
	return &ResponseCache{items: map[CacheKey]Response{}, ttl: ttl}
}
func (c *ResponseCache) Get(key CacheKey) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.items[key]
	if !ok || time.Now().After(item.ExpiresAt) {
		delete(c.items, key)
		return nil, false
	}
	return append([]byte(nil), item.Bytes...), true
}
func (c *ResponseCache) Put(key CacheKey, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = Response{Bytes: append([]byte(nil), value...), ExpiresAt: time.Now().Add(c.ttl)}
}
