package application

import (
	"context"
	"testing"

	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	selector "github.com/enterprise-labs/ikev2-control-plane/internal/selector/domain"
)

func TestPublishedPolicyHistoryIsImmutable(t *testing.T) {
	svc := NewService()
	any := selector.IPv4Any()
	published, err := svc.Publish(context.Background(), selector.Policy{
		Name: "branch", Local: []codec.TrafficSelector{any}, Remote: []codec.TrafficSelector{any}, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	published.Local[0].StartPort = 444
	if got := svc.Current().Local[0].StartPort; got == 444 {
		t.Fatal("published result aliases stored policy")
	}
}
