package application

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	sa "github.com/enterprise-labs/ikev2-control-plane/internal/sa/domain"
)

type Manager struct {
	mu          sync.RWMutex
	items       map[uint64]*sa.SA
	maxHalfOpen int
	halfOpen    int
}

func NewManager(max int) *Manager { return &Manager{items: make(map[uint64]*sa.SA), maxHalfOpen: max} }
func (m *Manager) New(ctx context.Context, spiI uint64, peer string) (*sa.SA, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.halfOpen >= m.maxHalfOpen {
		return nil, fmt.Errorf("half-open SA quota exceeded")
	}
	var spiR uint64
	if err := binary.Read(rand.Reader, binary.BigEndian, &spiR); err != nil {
		return nil, fmt.Errorf("responder SPI: %w", err)
	}
	if spiR == 0 {
		spiR = 1
	}
	s := &sa.SA{InitiatorSPI: spiI, ResponderSPI: spiR, State: sa.Init, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), PeerID: peer, Children: map[uint32]struct{}{}}
	m.items[spiI] = s
	m.halfOpen++
	return s, nil
}
func (m *Manager) Get(_ context.Context, spiI uint64) *sa.SA {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.items[spiI]
}
func (m *Manager) Complete(_ context.Context, s *sa.SA) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.halfOpen > 0 {
		m.halfOpen--
	}
	return s.Transition(sa.Authenticated)
}
func (m *Manager) Delete(ctx context.Context, spiI uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.items[spiI]
	if !ok {
		return fmt.Errorf("SA not found")
	}
	_ = s.Transition(sa.Deleted)
	delete(m.items, spiI)
	return nil
}
func (m *Manager) List(_ context.Context) []sa.Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]sa.Snapshot, 0, len(m.items))
	for _, s := range m.items {
		out = append(out, s.Snapshot())
	}
	return out
}
