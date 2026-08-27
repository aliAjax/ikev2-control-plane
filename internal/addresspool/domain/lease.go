package domain

import (
	"net/netip"
	"time"
)

type Lease struct {
	Identity   string     `json:"identity"`
	Address    netip.Addr `json:"address"`
	IssuedAt   time.Time  `json:"issued_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	Generation uint64     `json:"generation"`
}

func (l Lease) Expired(now time.Time) bool { return !now.Before(l.ExpiresAt) }
