package domain

import "testing"

func TestRequireOnZeroMessageDoesNotPanic(t *testing.T) {
	if err := (Message{}).Require(PayloadSA); err == nil {
		t.Fatal("zero message unexpectedly satisfied required payload")
	}
}
