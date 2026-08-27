package domain

import (
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	"sync"
	"time"
)

type State string

const (
	Installing State = "installing"
	Active     State = "active"
	Rekeying   State = "rekeying"
	Removed    State = "removed"
)

type ChildSA struct {
	mu         sync.RWMutex
	SPIIn      uint32
	SPIOut     uint32
	Protocol   uint8
	State      State
	TSi        []codec.TrafficSelector
	TSr        []codec.TrafficSelector
	CreatedAt  time.Time
	RekeyAt    time.Time
	Generation uint64
}
type Snapshot struct {
	SPIIn      uint32                  `json:"spi_in"`
	SPIOut     uint32                  `json:"spi_out"`
	Protocol   uint8                   `json:"protocol"`
	State      State                   `json:"state"`
	TSi        []codec.TrafficSelector `json:"tsi"`
	TSr        []codec.TrafficSelector `json:"tsr"`
	CreatedAt  time.Time               `json:"created_at"`
	RekeyAt    time.Time               `json:"rekey_at"`
	Generation uint64                  `json:"generation"`
}

func (c *ChildSA) Transition(next State) { c.mu.Lock(); defer c.mu.Unlock(); c.State = next }
func (c *ChildSA) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return Snapshot{SPIIn: c.SPIIn, SPIOut: c.SPIOut, Protocol: c.Protocol, State: c.State, TSi: append([]codec.TrafficSelector(nil), c.TSi...), TSr: append([]codec.TrafficSelector(nil), c.TSr...), CreatedAt: c.CreatedAt, RekeyAt: c.RekeyAt, Generation: c.Generation}
}
