package application

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
	"io"
)

func Encrypt(key cryptodomain.Secret, plaintext, aad []byte) ([]byte, error) {
	raw, err := key.Bytes()
	if err != nil {
		return nil, err
	}
	defer zero(raw)
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, fmt.Errorf("AES key: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("GCM: %w", err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	return append(nonce, aead.Seal(nil, nonce, plaintext, aad)...), nil
}
func Decrypt(key cryptodomain.Secret, ciphertext, aad []byte) ([]byte, error) {
	raw, err := key.Bytes()
	if err != nil {
		return nil, err
	}
	defer zero(raw)
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < aead.NonceSize()+aead.Overhead() {
		return nil, fmt.Errorf("ciphertext truncated")
	}
	nonce := ciphertext[:aead.NonceSize()]
	plaintext, err := aead.Open(nil, nonce, ciphertext[aead.NonceSize():], aad)
	if err != nil {
		return nil, fmt.Errorf("GCM authentication: %w", err)
	}
	return plaintext, nil
}
