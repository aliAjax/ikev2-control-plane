package application

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
)

type KeyMaterial struct{ SKd, SKai, SKar, SKei, SKer, SKpi, SKpr cryptodomain.Secret }

func PRF(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write(data)
	return h.Sum(nil)
}
func PRFPlus(key, seed []byte, size int) []byte {
	result := make([]byte, 0, size)
	var previous []byte
	for counter := byte(1); len(result) < size; counter++ {
		input := append(append(append([]byte(nil), previous...), seed...), counter)
		previous = PRF(key, input)
		result = append(result, previous...)
	}
	return result[:size]
}
func Derive(shared cryptodomain.Secret, ni, nr []byte, spiI, spiR uint64, suite cryptodomain.Suite) (KeyMaterial, error) {
	secret, err := shared.Bytes()
	if err != nil {
		return KeyMaterial{}, err
	}
	defer zero(secret)
	skeyseed := PRF(append(append([]byte(nil), ni...), nr...), secret)
	seed := append(append([]byte(nil), ni...), nr...)
	var spi [16]byte
	binary.BigEndian.PutUint64(spi[:8], spiI)
	binary.BigEndian.PutUint64(spi[8:], spiR)
	seed = append(seed, spi[:]...)
	encBytes := int(suite.KeyBits / 8)
	stream := PRFPlus(skeyseed, seed, 32*5+encBytes*2)
	take := func(n int) cryptodomain.Secret {
		out := cryptodomain.NewSecret(stream[:n])
		stream = stream[n:]
		return out
	}
	return KeyMaterial{SKd: take(32), SKai: take(32), SKar: take(32), SKei: take(encBytes), SKer: take(encBytes), SKpi: take(32), SKpr: take(32)}, nil
}
func (k *KeyMaterial) Destroy() {
	for _, s := range []*cryptodomain.Secret{&k.SKd, &k.SKai, &k.SKar, &k.SKei, &k.SKer, &k.SKpi, &k.SKpr} {
		s.Destroy()
	}
}
func ComputePSKAuth(psk cryptodomain.Secret, signedOctets []byte) ([]byte, error) {
	key, err := psk.Bytes()
	if err != nil {
		return nil, fmt.Errorf("read PSK: %w", err)
	}
	defer zero(key)
	pad := PRF(key, []byte("Key Pad for IKEv2"))
	return PRF(pad, signedOctets), nil
}
func VerifyPSKAuth(psk cryptodomain.Secret, signedOctets, received []byte) error {
	expected, err := ComputePSKAuth(psk, signedOctets)
	if err != nil {
		return err
	}
	if !hmac.Equal(expected, received) {
		return fmt.Errorf("authentication failed")
	}
	return nil
}
func zero(v []byte) {
	for i := range v {
		v[i] = 0
	}
}
