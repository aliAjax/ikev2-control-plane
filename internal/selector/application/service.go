package application

import (
	"context"
	"fmt"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	selector "github.com/enterprise-labs/ikev2-control-plane/internal/selector/domain"
	"sync"
)

type Service struct {
	mu       sync.RWMutex
	versions map[int64]selector.Policy
	current  int64
}

func NewService() *Service {
	p := selector.Policy{Version: 1, Name: "default", Local: []codec.TrafficSelector{selector.IPv4Any()}, Remote: []codec.TrafficSelector{selector.IPv4Any()}, Enabled: true}
	return &Service{versions: map[int64]selector.Policy{1: p.Clone()}, current: 1}
}
func (s *Service) Publish(ctx context.Context, p selector.Policy) (selector.Policy, error) {
	if err := ctx.Err(); err != nil {
		return p, err
	}
	if err := p.Validate(); err != nil {
		return p, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current++
	p.Version = s.current
	stored := p.Clone()
	s.versions[p.Version] = stored
	return stored.Clone(), nil
}
func (s *Service) Current() selector.Policy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.versions[s.current]
	if !ok {
		return selector.Policy{}
	}
	return p.Clone()
}
func (s *Service) Narrow(offered []codec.TrafficSelector) ([]codec.TrafficSelector, error) {
	policy := s.Current()
	var out []codec.TrafficSelector
	for _, candidate := range offered {
		for _, allowed := range policy.Remote {
			start := candidate.Start
			if allowed.Start.Compare(start) > 0 {
				start = allowed.Start
			}
			end := candidate.End
			if allowed.End.Compare(end) < 0 {
				end = allowed.End
			}
			if start.Compare(end) <= 0 {
				candidate.Start = start
				candidate.End = end
				out = append(out, candidate)
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("traffic selectors unacceptable")
	}
	return out, nil
}
