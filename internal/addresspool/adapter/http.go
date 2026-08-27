package adapter

import (
	"encoding/json"
	poolapp "github.com/enterprise-labs/ikev2-control-plane/internal/addresspool/application"
	"net/http"
)

type Handler struct{ Pool *poolapp.Pool }

func (h Handler) List(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(h.Pool.List())
}
