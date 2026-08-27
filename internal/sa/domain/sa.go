package domain

import (
	"fmt"
	"net"
	"sync"
	"time"

	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
)

type State string

const (
	Init          State = "init"
	Authenticated State = "authenticated"
	Deleting      State = "deleting"
	Deleted       State = "deleted"
)

type SA struct {
	mu           sync.RWMutex
	InitiatorSPI uint64
	ResponderSPI uint64
	Initiator    bool
	State        State
	Exchange     codec.Exchange
	LastMessage  uint32
	CreatedAt    time.Time
	UpdatedAt    time.Time
	PeerID       string
	LocalID      string
	PeerAddr     *net.UDPAddr
	NATDetected  bool
	Suite        cryptodomain.Suite
	NonceI       []byte
	NonceR       []byte
	Children     map[uint32]struct{}
}

type Snapshot struct {
	InitiatorSPI uint64    `json:"initiator_spi"`
	ResponderSPI uint64    `json:"responder_spi"`
	State        State     `json:"state"`
	LastMessage  uint32    `json:"last_message"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	PeerID       string    `json:"peer_id"`
	LocalID      string    `json:"local_id"`
	PeerAddress  string    `json:"peer_address"`
	NATDetected  bool      `json:"nat_detected"`
	ChildSPIs    []uint32  `json:"child_spis"`
}

func (s *SA) Transition(next State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.State == Deleted || next == Authenticated && s.State != Init {
		return fmt.Errorf("invalid SA transition %s -> %s", s.State, next)
	}
	s.State = next
	s.UpdatedAt = time.Now().UTC()
	return nil
}
func (s *SA) Touch(id uint32) {
	s.mu.Lock()
	s.LastMessage = id
	s.UpdatedAt = time.Now().UTC()
	s.mu.Unlock()
}
func (s *SA) AddChild(spi uint32) {
	s.mu.Lock()
	s.Children[spi] = struct{}{}
	s.UpdatedAt = time.Now().UTC()
	s.mu.Unlock()
}
func (s *SA) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := Snapshot{InitiatorSPI: s.InitiatorSPI, ResponderSPI: s.ResponderSPI, State: s.State, LastMessage: s.LastMessage, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt, PeerID: s.PeerID, LocalID: s.LocalID, NATDetected: s.NATDetected}
	if s.PeerAddr != nil {
		out.PeerAddress = s.PeerAddr.String()
	}
	for spi := range s.Children {
		out.ChildSPIs = append(out.ChildSPIs, spi)
	}
	return out
}
