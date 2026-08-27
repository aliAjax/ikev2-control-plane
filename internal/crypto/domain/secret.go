package domain

import (
	"errors"
	"runtime"
)

type Secret struct {
	bytes     []byte
	destroyed bool
}

func NewSecret(v []byte) Secret { return Secret{bytes: append([]byte(nil), v...)} }
func (s *Secret) Bytes() ([]byte, error) {
	if s.destroyed {
		return nil, errors.New("secret destroyed")
	}
	out := append([]byte(nil), s.bytes...)
	runtime.KeepAlive(s)
	return out, nil
}
func (s *Secret) Destroy() {
	for i := range s.bytes {
		s.bytes[i] = 0
	}
	s.bytes = nil
	s.destroyed = true
	runtime.KeepAlive(s)
}
func (s *Secret) Destroyed() bool { return s.destroyed }
