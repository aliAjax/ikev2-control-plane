package domain

import "testing"

func TestPeerCloneSeparatesMetadata(t *testing.T) {
	p := Peer{ID: "peer-a", Metadata: []string{"tag"}}
	clone := p.Clone()
	clone.Metadata[0] = "mutated"
	if p.Metadata[0] == "mutated" {
		t.Fatal("clone shares metadata backing array with source")
	}
}
