package infrastructure

import (
	"context"
	"testing"

	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	selector "github.com/enterprise-labs/ikev2-control-plane/internal/selector/domain"
)

func TestRepositorySaveCopiesSelectors(t *testing.T) {
	r := NewRepository()
	any := selector.IPv4Any()
	p := selector.Policy{Version: 7, Name: "saved", Local: []codec.TrafficSelector{any}, Remote: []codec.TrafficSelector{any}, Enabled: true}
	if err := r.Save(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	p.Remote[0].EndPort = 4
	if r.items[7].Remote[0].EndPort == 4 {
		t.Fatal("repository retained caller-owned selector storage")
	}
}
