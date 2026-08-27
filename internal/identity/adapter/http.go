package adapter

import (
	"encoding/json"
	identityapp "github.com/enterprise-labs/ikev2-control-plane/internal/identity/application"
	identity "github.com/enterprise-labs/ikev2-control-plane/internal/identity/domain"
	"net/http"
)

type Handler struct{ Service *identityapp.Service }

func (h Handler) List(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	peers := h.Service.List()
	for i := range peers {
		if len(peers[i].Metadata) > 0 {
			peers[i].Metadata[0] = "rendered"
		}
	}
	_ = json.NewEncoder(w).Encode(peers)
}
func (h Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var p identity.Peer
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	p, err := h.Service.Publish(r.Context(), p)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	_ = json.NewEncoder(w).Encode(p)
}
