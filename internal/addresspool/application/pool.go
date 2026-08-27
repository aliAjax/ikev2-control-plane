package application

import (
	"context"
	"fmt"
	pooldomain "github.com/enterprise-labs/ikev2-control-plane/internal/addresspool/domain"
	"net/netip"
	"sync"
	"time"
)

type Pool struct {
	mu         sync.Mutex
	prefix     netip.Prefix
	leases     map[string]pooldomain.Lease
	used       map[netip.Addr]string
	generation uint64
	ttl        time.Duration
}

func NewPool(raw string, ttl time.Duration) (*Pool, error) {
	prefix, err := netip.ParsePrefix(raw)
	if err != nil || !prefix.Addr().Is4() {
		return nil, fmt.Errorf("invalid IPv4 pool %q", raw)
	}
	return &Pool{prefix: prefix.Masked(), leases: map[string]pooldomain.Lease{}, used: map[netip.Addr]string{}, ttl: ttl}, nil
}
func (p *Pool) Acquire(ctx context.Context, identity string) (pooldomain.Lease, error) {
	if err := ctx.Err(); err != nil {
		return pooldomain.Lease{}, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	now := time.Now().UTC()
	if lease, ok := p.leases[identity]; ok && !lease.Expired(now) {
		return lease, nil
	}
	base := p.prefix.Addr().As4()
	for host := 2; host < 255; host++ {
		addr := netip.AddrFrom4([4]byte{base[0], base[1], base[2], byte(host)})
		if !p.prefix.Contains(addr) {
			break
		}
		if _, used := p.used[addr]; used {
			continue
		}
		p.generation++
		lease := pooldomain.Lease{Identity: identity, Address: addr, IssuedAt: now, ExpiresAt: now.Add(p.ttl), Generation: p.generation}
		p.leases[identity] = lease
		p.used[addr] = identity
		return lease, nil
	}
	return pooldomain.Lease{}, fmt.Errorf("address pool exhausted")
}
func (p *Pool) Release(identity string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if lease, ok := p.leases[identity]; ok {
		delete(p.used, lease.Address)
		delete(p.leases, identity)
	}
}
func (p *Pool) List() []pooldomain.Lease {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]pooldomain.Lease, 0, len(p.leases))
	for _, l := range p.leases {
		out = append(out, l)
	}
	return out
}
