package adapter

import "testing"

func TestDecapsulateShortMarkerDoesNotPanic(t *testing.T) {
	if _, err := Decapsulate([]byte{0}); err == nil {
		t.Fatal("short NAT-T marker was accepted")
	}
}
