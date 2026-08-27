package domain

import (
	"context"
	"testing"
	"time"
)

func TestCacheDoesNotReuseCanceledResponse(t *testing.T) {
	c := NewResponseCache(time.Minute)
	c.Put(CacheKey{SPI: 1, MessageID: 1}, []byte("response"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok := c.Get(ctx, CacheKey{SPI: 1, MessageID: 1}); ok {
		t.Fatal("canceled context reused cached response")
	}
}
