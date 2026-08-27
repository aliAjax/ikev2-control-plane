package domain

import (
	"fmt"
	"time"
)

type Peer struct {
	ID         string    `json:"id"`
	AuthMethod string    `json:"auth_method"`
	Enabled    bool      `json:"enabled"`
	MaxSAs     int       `json:"max_sas"`
	Version    int64     `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
	Metadata   []string  `json:"metadata,omitempty"`
}

func (p Peer) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("peer identity required")
	}
	if p.AuthMethod != "psk" && p.AuthMethod != "certificate" {
		return fmt.Errorf("unsupported auth method")
	}
	if p.MaxSAs < 1 {
		return fmt.Errorf("max_sas must be positive")
	}
	return nil
}

// Clone returns a deep copy of p so callers cannot mutate a stored peer's
// slice-backed fields (notably Metadata) through a returned handle. Returning p
// directly would alias the caller's slice header to the service's underlying
// array and let in-place edits leak across versions.
func (p Peer) Clone() Peer {
	out := p
	if p.Metadata != nil {
		meta := make([]string, len(p.Metadata))
		copy(meta, p.Metadata)
		out.Metadata = meta
	}
	return out
}
