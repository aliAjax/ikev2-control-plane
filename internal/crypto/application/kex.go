package application

import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
)

type KeyExchange struct {
	private *ecdh.PrivateKey
	public  []byte
}

func Generate(group uint16) (*KeyExchange, error) {
	if group != cryptodomain.GroupP256 {
		return nil, fmt.Errorf("unsupported group %d", group)
	}
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ECDH key: %w", err)
	}
	return &KeyExchange{private: private, public: append([]byte(nil), private.PublicKey().Bytes()...)}, nil
}
func (k *KeyExchange) Public() []byte { return append([]byte(nil), k.public...) }
func (k *KeyExchange) Shared(peer []byte) (cryptodomain.Secret, error) {
	public, err := ecdh.P256().NewPublicKey(peer)
	if err != nil {
		return cryptodomain.Secret{}, fmt.Errorf("parse ECDH public: %w", err)
	}
	secret, err := k.private.ECDH(public)
	if err != nil {
		return cryptodomain.Secret{}, fmt.Errorf("ECDH: %w", err)
	}
	return cryptodomain.NewSecret(secret), nil
}
func (k *KeyExchange) Destroy() {
	if k.private != nil {
		raw := k.private.Bytes()
		for i := range raw {
			raw[i] = 0
		}
		k.private = nil
	}
	for i := range k.public {
		k.public[i] = 0
	}
	k.public = nil
}
