package infrastructure

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

func TestCoordinatorBeginEndLinearizable(t *testing.T) {
	c := NewCoordinator()
	start := make(chan struct{})
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if c.Begin(context.Background(), 0x7070) == nil {
				accepted.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := accepted.Load(); got != 1 {
		t.Fatalf("concurrent begin accepted %d owners", got)
	}
	c.End(0x7070)
	if err := c.Begin(context.Background(), 0x7070); err != nil {
		t.Fatalf("begin after end: %v", err)
	}
}
