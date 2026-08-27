package adapter

import (
	"encoding/json"
	saapp "github.com/enterprise-labs/ikev2-control-plane/internal/sa/application"
	"net/http"
)

type Handler struct{ Manager *saapp.Manager }

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(h.Manager.List(r.Context()))
}
