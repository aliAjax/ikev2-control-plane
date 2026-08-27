package adapter

import (
	"encoding/json"
	replayapp "github.com/enterprise-labs/ikev2-control-plane/internal/replay/application"
	"net/http"
)

type Handler struct{ Registry *replayapp.Registry }

func (h Handler) Check(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SPI      uint32 `json:"spi"`
		Sequence uint64 `json:"sequence"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	if err := h.Registry.Accept(r.Context(), body.SPI, body.Sequence); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
