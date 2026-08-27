package infrastructure

import (
	"context"
	"testing"

	identity "github.com/enterprise-labs/ikev2-control-plane/internal/identity/domain"
)

func TestRepositorySaveDoesNotAliasHistory(t *testing.T) {
	r := NewRepository()
	p := identity.Peer{ID: "peer-a", Metadata: []string{"tag"}}
	if err := r.Save(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	p.Metadata[0] = "mutated"
	if r.items["peer-a"][0].Metadata[0] == "mutated" {
		t.Fatal("repository retained caller-owned metadata storage")
	}
}
