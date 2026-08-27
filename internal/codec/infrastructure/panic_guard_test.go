package infrastructure

import "testing"

func TestValidNonceZeroValueDoesNotPanic(t *testing.T) {
	if ValidNonce(nil) {
		t.Fatal("nil nonce was accepted")
	}
}
