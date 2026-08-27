package application

import (
	"context"
	"fmt"
	identity "github.com/enterprise-labs/ikev2-control-plane/internal/identity/domain"
	"sync"
	"time"
)

type Service struct {
	mu    sync.RWMutex
	peers map[string][]identity.Peer
}

func NewService(defaultID string) *Service {
	p := identity.Peer{ID: defaultID, AuthMethod: "psk", Enabled: true, MaxSAs: 8, Version: 1, CreatedAt: time.Now().UTC()}
	return &Service{peers: map[string][]identity.Peer{defaultID: {p.Clone()}}}
}
func (s *Service) Publish(ctx context.Context, p identity.Peer) (identity.Peer, error) {
	if err := ctx.Err(); err != nil {
		return p, err
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Clone the inbound peer so the service never stores the caller's slice
	// headers: subsequent requests would otherwise share one underlying array
	// and a later publish could mutate a historical version's Metadata.
	stored := p.Clone()
	stored.Version = int64(len(s.peers[p.ID]) + 1)
	stored.CreatedAt = time.Now().UTC()
	s.peers[p.ID] = append(s.peers[p.ID], stored)
	// Return an isolated copy so the caller mutating the response cannot
	// reach back into the stored version.
	return stored.Clone(), nil
}
func (s *Service) Get(id string) (identity.Peer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	versions := s.peers[id]
	if len(versions) == 0 {
		return identity.Peer{}, fmt.Errorf("peer not configured")
	}
	p := versions[len(versions)-1]
	if !p.Enabled {
		return p.Clone(), fmt.Errorf("peer disabled")
	}
	return p.Clone(), nil
}
func (s *Service) List() []identity.Peer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]identity.Peer, 0, len(s.peers))
	for _, v := range s.peers {
		out = append(out, v[len(v)-1].Clone())
	}
	return out
}
