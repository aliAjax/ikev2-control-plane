package application

import "testing"

func TestUnmarshalTruncatedPayloadDoesNotPanic(t *testing.T) {
	if _, err := UnmarshalMessage([]byte{0, 1}); err == nil {
		t.Fatal("truncated message was accepted")
	}
}

func TestParseTSTruncatedSelectorDoesNotPanic(t *testing.T) {
	if _, err := ParseTS([]byte{1, 0, 0, 0, 7}); err == nil {
		t.Fatal("truncated selector was accepted")
	}
}
