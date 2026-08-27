package domain

import (
	"net/netip"
	"sync"
	"testing"

	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
)

func TestSnapshotConcurrentSelectorIsolation(t *testing.T) {
	selector := codec.TrafficSelector{Start: netip.MustParseAddr("10.0.0.1"), End: netip.MustParseAddr("10.0.0.10")}
	c := &ChildSA{TSi: []codec.TrafficSelector{selector}, TSr: []codec.TrafficSelector{selector}}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(port uint16) {
			defer wg.Done()
			<-start
			snap := c.Snapshot()
			snap.TSi[0].StartPort = port
		}(uint16(i + 1))
	}
	close(start)
	wg.Wait()
	if got := c.Snapshot().TSi[0].StartPort; got != 0 {
		t.Fatalf("snapshot mutation changed Child SA selector: %d", got)
	}
}
