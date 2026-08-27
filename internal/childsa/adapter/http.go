package adapter

import (
	"encoding/json"
	childapp "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/application"
	"net/http"
)

type Handler struct{ Manager *childapp.Manager }

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(h.Manager.List(r.Context()))
}
