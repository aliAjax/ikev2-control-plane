package application

import (
	"context"
	"testing"

	identity "github.com/enterprise-labs/ikev2-control-plane/internal/identity/domain"
)

func TestPublishKeepsVersionHistoryIsolated(t *testing.T) {
	svc := NewService("peer-a")
	input := identity.Peer{ID: "peer-a", AuthMethod: "psk", Enabled: true, MaxSAs: 8, Metadata: []string{"tag"}}
	if _, err := svc.Publish(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	input.Metadata[0] = "mutated"
	got, err := svc.Get("peer-a")
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata[0] == "mutated" {
		t.Fatal("published version history aliases caller-owned metadata")
	}
}
