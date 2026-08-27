package infrastructure

import (
	"context"
	"fmt"
	"sync"
)

type Coordinator struct {
	mu     sync.Mutex
	active map[uint32]bool
}

func NewCoordinator() *Coordinator { return &Coordinator{active: map[uint32]bool{}} }
func (c *Coordinator) Begin(ctx context.Context, spi uint32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.active[spi] {
		return fmt.Errorf("rekey already in progress")
	}
	c.active[spi] = true
	return nil
}
func (c *Coordinator) End(spi uint32) { c.mu.Lock(); delete(c.active, spi); c.mu.Unlock() }
