package domain

import "testing"

func TestWindowRejectsReplayAndOld(t *testing.T) {
	w := NewWindow(8)
	for _, seq := range []uint64{1, 3, 2, 10} {
		if err := w.Accept(seq); err != nil {
			t.Fatalf("accept %d: %v", seq, err)
		}
	}
	if err := w.Accept(3); err == nil {
		t.Fatal("expected replay rejection")
	}
	if err := w.Accept(1); err == nil {
		t.Fatal("expected old rejection")
	}
}
