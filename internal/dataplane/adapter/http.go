package adapter

import (
	"encoding/hex"
	"encoding/json"
	dataplaneapp "github.com/enterprise-labs/ikev2-control-plane/internal/dataplane/application"
	dataplane "github.com/enterprise-labs/ikev2-control-plane/internal/dataplane/domain"
	"net/http"
)

type Handler struct{ Simulator *dataplaneapp.Simulator }

func (h Handler) Receive(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SPI      uint32 `json:"spi"`
		Sequence uint64 `json:"sequence"`
		Payload  string `json:"payload_hex"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", 400)
		return
	}
	payload, err := hex.DecodeString(body.Payload)
	if err != nil {
		http.Error(w, "invalid payload", 400)
		return
	}
	out, err := h.Simulator.Receive(r.Context(), dataplane.Packet{SPI: body.SPI, Sequence: body.Sequence, Payload: payload}.Marshal())
	if err != nil {
		out, err = h.Simulator.Receive(r.Context(), dataplane.Packet{SPI: body.SPI, Sequence: body.Sequence + 1, Payload: payload}.Marshal())
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"payload_hex": hex.EncodeToString(out)})
}
