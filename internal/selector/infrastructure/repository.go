package infrastructure

import (
	"context"
	selector "github.com/enterprise-labs/ikev2-control-plane/internal/selector/domain"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[int64]selector.Policy
}

func NewRepository() *Repository { return &Repository{items: map[int64]selector.Policy{}} }
func (r *Repository) Save(ctx context.Context, p selector.Policy) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	r.items[p.Version] = p.Clone()
	r.mu.Unlock()
	return nil
}
