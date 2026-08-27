package infrastructure

import (
	"context"
	pool "github.com/enterprise-labs/ikev2-control-plane/internal/addresspool/domain"
	"sync"
)

type Repository struct {
	mu     sync.RWMutex
	leases map[string]pool.Lease
}

func NewRepository() *Repository { return &Repository{leases: map[string]pool.Lease{}} }
func (r *Repository) Save(ctx context.Context, l pool.Lease) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	r.leases[l.Identity] = l
	r.mu.Unlock()
	return nil
}
