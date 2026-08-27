package application

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	child "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/domain"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	"sync"
	"time"
)

type Manager struct {
	mu         sync.RWMutex
	items      map[uint32]*child.ChildSA
	generation uint64
}

func NewManager() *Manager { return &Manager{items: map[uint32]*child.ChildSA{}} }
func (m *Manager) Create(ctx context.Context, tsi, tsr []codec.TrafficSelector) (*child.ChildSA, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var in, out uint32
	if err := binary.Read(rand.Reader, binary.BigEndian, &in); err != nil {
		return nil, err
	}
	if err := binary.Read(rand.Reader, binary.BigEndian, &out); err != nil {
		return nil, err
	}
	m.generation++
	m.mu.Lock()
	defer m.mu.Unlock()
	c := &child.ChildSA{SPIIn: in, SPIOut: out, Protocol: 3, State: child.Active, TSi: tsi, TSr: tsr, CreatedAt: time.Now().UTC(), RekeyAt: time.Now().Add(30 * time.Minute), Generation: m.generation}
	m.items[in] = c
	return c, nil
}
func (m *Manager) Delete(ctx context.Context, spi uint32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.items[spi]
	if !ok {
		return fmt.Errorf("child SA not found")
	}
	c.Transition(child.Removed)
	delete(m.items, spi)
	return nil
}
func (m *Manager) List(_ context.Context) []child.Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]child.Snapshot, 0, len(m.items))
	for _, c := range m.items {
		out = append(out, c.Snapshot())
	}
	return out
}
