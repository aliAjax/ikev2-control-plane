package application

import (
	"context"
	"testing"

	sa "github.com/enterprise-labs/ikev2-control-plane/internal/sa/domain"
)

func TestCompleteKeepsHalfOpenOnFailedTransition(t *testing.T) {
	m := NewManager(4)
	s, err := m.New(context.Background(), 11, "peer-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Transition(sa.Deleted); err != nil {
		t.Fatal(err)
	}
	if err := m.Complete(context.Background(), s); err == nil {
		t.Fatal("completion accepted a deleted SA")
	}
	if m.halfOpen != 1 {
		t.Fatalf("failed completion changed half-open count to %d", m.halfOpen)
	}
}

func TestDeleteTransitionVisibleBeforeRemoval(t *testing.T) {
	m := NewManager(4)
	if _, err := m.New(context.Background(), 12, "peer-b"); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(context.Background(), 12); err != nil {
		t.Fatal(err)
	}
	got := m.List(context.Background())
	if len(got) != 1 || got[0].State != sa.Deleted {
		t.Fatalf("delete was not observable as deleted: %#v", got)
	}
}
