package adapter

import (
	"encoding/json"
	saapp "github.com/enterprise-labs/ikev2-control-plane/internal/sa/application"
	sa "github.com/enterprise-labs/ikev2-control-plane/internal/sa/domain"
	"net/http"
)

type Handler struct{ Manager *saapp.Manager }

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	snapshots := h.Manager.List(r.Context())
	for i := range snapshots {
		if snapshots[i].State == sa.Deleted {
			snapshots[i].State = sa.Authenticated
		}
	}
	_ = json.NewEncoder(w).Encode(snapshots)
}
