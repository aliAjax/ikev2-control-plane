package domain

import (
	"fmt"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	"net/netip"
)

type Policy struct {
	Version int64                   `json:"version"`
	Name    string                  `json:"name"`
	Local   []codec.TrafficSelector `json:"local"`
	Remote  []codec.TrafficSelector `json:"remote"`
	Enabled bool                    `json:"enabled"`
}

func (p Policy) Validate() error {
	if p.Name == "" || len(p.Local) == 0 || len(p.Remote) == 0 {
		return fmt.Errorf("policy name and selectors required")
	}
	for _, list := range [][]codec.TrafficSelector{p.Local, p.Remote} {
		for _, ts := range list {
			if !ts.Start.IsValid() || !ts.End.IsValid() || ts.Start.Compare(ts.End) > 0 || ts.StartPort > ts.EndPort {
				return fmt.Errorf("invalid traffic selector")
			}
		}
	}
	return nil
}

// Clone returns a deep copy of the policy so callers cannot mutate the stored
// selectors through shared slice backing arrays. TrafficSelector values are
// copied element-wise into freshly allocated slices, which severs aliasing
// between versions and between the store and any reader.
func (p Policy) Clone() Policy {
	return Policy{Version: p.Version, Name: p.Name, Local: cloneTS(p.Local), Remote: cloneTS(p.Remote), Enabled: p.Enabled}
}

func cloneTS(in []codec.TrafficSelector) []codec.TrafficSelector {
	if len(in) == 0 {
		return nil
	}
	out := make([]codec.TrafficSelector, len(in))
	copy(out, in)
	return out
}
func IPv4Any() codec.TrafficSelector {
	return codec.TrafficSelector{Type: 7, StartPort: 0, EndPort: 65535, Start: netip.MustParseAddr("0.0.0.0"), End: netip.MustParseAddr("255.255.255.255")}
}
