package adapter

import (
	"encoding/json"
	childapp "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/application"
	child "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/domain"
	"net/http"
)

type Handler struct{ Manager *childapp.Manager }

var sharedSnapshots []child.Snapshot

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	sharedSnapshots = h.Manager.List(r.Context())
	_ = json.NewEncoder(w).Encode(sharedSnapshots)
}
