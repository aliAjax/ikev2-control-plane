package infrastructure

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"net"
	"time"
)

type Cookies struct {
	key      [32]byte
	validFor time.Duration
}

func NewCookies(valid time.Duration) *Cookies {
	c := &Cookies{validFor: valid}
	_, _ = rand.Read(c.key[:])
	return c
}
func (c *Cookies) Mint(addr *net.UDPAddr, spi uint64) []byte {
	bucket := time.Now().Unix() / int64(c.validFor.Seconds())
	return c.compute(addr, spi, bucket)
}
func (c *Cookies) Verify(addr *net.UDPAddr, spi uint64, cookie []byte) bool {
	bucket := time.Now().Unix() / int64(c.validFor.Seconds())
	return hmac.Equal(cookie, c.compute(addr, spi, bucket)) || hmac.Equal(cookie, c.compute(addr, spi, bucket-1))
}
func (c *Cookies) compute(addr *net.UDPAddr, spi uint64, bucket int64) []byte {
	h := hmac.New(sha256.New, c.key[:])
	h.Write(addr.IP)
	var b [24]byte
	binary.BigEndian.PutUint64(b[:8], spi)
	binary.BigEndian.PutUint64(b[8:16], uint64(bucket))
	binary.BigEndian.PutUint64(b[16:24], uint64(addr.Port))
	h.Write(b[:])
	return h.Sum(nil)[:20]
}
