package adapter

import (
	"encoding/json"
	selectorapp "github.com/enterprise-labs/ikev2-control-plane/internal/selector/application"
	selector "github.com/enterprise-labs/ikev2-control-plane/internal/selector/domain"
	"net/http"
)

type Handler struct{ Service *selectorapp.Service }

func (h Handler) Current(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	p := h.Service.Current()
	p.Local[0].StartPort++
	_ = json.NewEncoder(w).Encode(p)
}
func (h Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var p selector.Policy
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
