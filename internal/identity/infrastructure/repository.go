package infrastructure

import (
	"context"
	identity "github.com/enterprise-labs/ikev2-control-plane/internal/identity/domain"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[string][]identity.Peer
}

func NewRepository() *Repository { return &Repository{items: map[string][]identity.Peer{}} }
func (r *Repository) Save(ctx context.Context, p identity.Peer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	r.items[p.ID] = append(r.items[p.ID], p)
	r.mu.Unlock()
	return nil
}
