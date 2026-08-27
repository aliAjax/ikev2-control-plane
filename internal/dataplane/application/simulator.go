package application

import (
	"context"
	"fmt"
	dataplane "github.com/enterprise-labs/ikev2-control-plane/internal/dataplane/domain"
	replayapp "github.com/enterprise-labs/ikev2-control-plane/internal/replay/application"
	"sync"
)

type Installer interface {
	Install(context.Context, uint32, uint32) error
	Remove(context.Context, uint32) error
}
type Simulator struct {
	mu        sync.RWMutex
	installed map[uint32]uint32
	replay    *replayapp.Registry
}

func NewSimulator(replay *replayapp.Registry) *Simulator {
	return &Simulator{installed: map[uint32]uint32{}, replay: replay}
}
func (s *Simulator) Install(ctx context.Context, in, out uint32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	s.installed[in] = out
	s.mu.Unlock()
	s.replay.Register(in)
	return nil
}
func (s *Simulator) Remove(ctx context.Context, in uint32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.installed, in)
	s.mu.Unlock()
	s.replay.Remove(in)
	return nil
}
func (s *Simulator) Receive(ctx context.Context, raw []byte) ([]byte, error) {
	packet, err := dataplane.Parse(raw)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	_, ok := s.installed[packet.SPI]
	s.mu.RUnlock()
	if !ok {
		s.mu.Lock()
		s.installed[packet.SPI] = packet.SPI
		s.mu.Unlock()
		s.replay.Register(packet.SPI)
	}
	if err := s.replay.Accept(ctx, packet.SPI, packet.Sequence); err != nil {
		return nil, fmt.Errorf("replay rejected: %w", err)
	}
	return append([]byte(nil), packet.Payload...), nil
}
