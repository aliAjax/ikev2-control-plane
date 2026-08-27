package adapter

import (
	"fmt"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
	"sync"
)

type PSKs struct {
	mu     sync.RWMutex
	values map[string][]byte
}

func NewPSKs(identity, psk string) *PSKs {
	return &PSKs{values: map[string][]byte{identity: []byte(psk)}}
}
func (p *PSKs) Lookup(identity string) (cryptodomain.Secret, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	value, ok := p.values[identity]
	if !ok {
		return cryptodomain.Secret{}, fmt.Errorf("PSK identity not found")
	}
	return cryptodomain.NewSecret(value), nil
}
func (p *PSKs) Put(identity string, value []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.values[identity] = append([]byte(nil), value...)
}
