package domain

import "testing"

func TestTransitionRejectsDeletedAuthentication(t *testing.T) {
	s := &SA{State: Deleted}
	if err := s.Transition(Authenticated); err == nil {
		t.Fatal("deleted SA transitioned back to authenticated")
	}
	if s.State != Deleted {
		t.Fatalf("failed transition changed state to %s", s.State)
	}
}
