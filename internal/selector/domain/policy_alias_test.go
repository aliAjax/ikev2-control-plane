package domain

import (
	"testing"

	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
)

func TestPolicyCloneBreaksSelectorAlias(t *testing.T) {
	p := Policy{
		Local:  []codec.TrafficSelector{{StartPort: 10}},
		Remote: []codec.TrafficSelector{{EndPort: 20}},
	}
	clone := p.Clone()
	clone.Local[0].StartPort = 99
	clone.Remote[0].EndPort = 88
	if p.Local[0].StartPort != 10 || p.Remote[0].EndPort != 20 {
		t.Fatal("clone shares selector backing arrays with source")
	}
}
