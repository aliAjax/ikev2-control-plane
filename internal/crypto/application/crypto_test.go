package application

import (
	"bytes"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
	"testing"
)

func TestECDHAndAEAD(t *testing.T) {
	a, _ := Generate(cryptodomain.GroupP256)
	b, _ := Generate(cryptodomain.GroupP256)
	defer a.Destroy()
	defer b.Destroy()
	sa, err := a.Shared(b.Public())
	if err != nil {
		t.Fatal(err)
	}
	sb, err := b.Shared(a.Public())
	if err != nil {
		t.Fatal(err)
	}
	ab, _ := sa.Bytes()
	bb, _ := sb.Bytes()
	if !bytes.Equal(ab, bb) {
		t.Fatal("ECDH mismatch")
	}
	key := cryptodomain.NewSecret(ab)
	ciphertext, err := Encrypt(key, []byte("payload"), []byte("aad"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Decrypt(key, ciphertext, []byte("aad"))
	if err != nil || string(plain) != "payload" {
		t.Fatalf("decrypt %q %v", plain, err)
	}
	key.Destroy()
	sa.Destroy()
	sb.Destroy()
}
