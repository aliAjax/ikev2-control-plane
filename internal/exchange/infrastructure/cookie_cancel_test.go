package infrastructure

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestCookieVerificationHasIndependentLifetime(t *testing.T) {
	c := NewCookies(time.Minute)
	addr := &net.UDPAddr{IP: net.IPv4(1, 1, 1, 1), Port: 500}
	cookie := c.Mint(addr, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if c.Verify(ctx, addr, 1, cookie) {
		t.Fatal("canceled context accepted cookie")
	}
}
