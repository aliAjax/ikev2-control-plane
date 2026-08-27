package application

import (
	"context"
	"net/netip"
	"sync"
	"testing"

	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
)

func TestManagerConcurrentCreateList(t *testing.T) {
	m := NewManager()
	selector := codec.TrafficSelector{Start: netip.MustParseAddr("10.1.0.1"), End: netip.MustParseAddr("10.1.0.2")}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			input := []codec.TrafficSelector{selector}
			child, err := m.Create(context.Background(), input, input)
			if err != nil {
				t.Errorf("create: %v", err)
				return
			}
			input[0].StartPort = 4500
			if child.Snapshot().TSi[0].StartPort != 0 {
				t.Error("manager retained caller selector storage")
			}
		}()
	}
	close(start)
	wg.Wait()
	if len(m.List(context.Background())) != 12 {
		t.Fatalf("created %d Child SAs, want 12", len(m.List(context.Background())))
	}
}
