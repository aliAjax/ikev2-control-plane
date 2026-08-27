package application

import (
	"context"
	replay "github.com/enterprise-labs/ikev2-control-plane/internal/replay/domain"
	"sync"
)

type Registry struct {
	mu      sync.RWMutex
	size    uint64
	windows map[uint32]*replay.Window
}

func NewRegistry(size uint64) *Registry {
	return &Registry{size: size, windows: map[uint32]*replay.Window{}}
}
func (r *Registry) Register(spi uint32) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.windows[spi] = replay.NewWindow(r.size)
}
func (r *Registry) Remove(spi uint32) { r.mu.Lock(); delete(r.windows, spi); r.mu.Unlock() }
func (r *Registry) Accept(ctx context.Context, spi uint32, seq uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.RLock()
	window, ok := r.windows[spi]
	r.mu.RUnlock()
	if !ok {
		r.mu.Lock()
		window = replay.NewWindow(r.size)
		r.windows[spi] = window
		r.mu.Unlock()
	}
	return window.Accept(seq)
}
