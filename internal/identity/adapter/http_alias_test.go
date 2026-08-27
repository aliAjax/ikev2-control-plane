package adapter

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	identityapp "github.com/enterprise-labs/ikev2-control-plane/internal/identity/application"
	identity "github.com/enterprise-labs/ikev2-control-plane/internal/identity/domain"
)

func TestListResponseCannotPolluteService(t *testing.T) {
	svc := identityapp.NewService("peer-a")
	if _, err := svc.Publish(context.Background(), identity.Peer{
		ID: "peer-a", AuthMethod: "psk", Enabled: true, MaxSAs: 8, Metadata: []string{"tag"},
	}); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	Handler{Service: svc}.List(w, httptest.NewRequest("GET", "/peers", nil))
	var peers []identity.Peer
	if err := json.Unmarshal(w.Body.Bytes(), &peers); err != nil {
		t.Fatal(err)
	}
	if len(peers) != 1 {
		t.Fatalf("expected 1 peer, got %d", len(peers))
	}
	got, err := svc.Get("peer-a")
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata[0] != "tag" {
		t.Fatalf("HTTP list rendering polluted service state: %v", got.Metadata)
	}
}
