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

func (p Peer) Clone() Peer { return p }
