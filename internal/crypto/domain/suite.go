package domain

import (
	"crypto"
	"fmt"
)

const (
	GroupP256           uint16 = 19
	EncrAESGCM16        uint16 = 20
	PRFSHA256           uint16 = 5
	IntegritySHA256_128 uint16 = 12
)

type Suite struct {
	DHGroup    uint16
	Encryption uint16
	PRF        uint16
	Integrity  uint16
	KeyBits    uint16
}

func DefaultSuite() Suite {
	return Suite{DHGroup: GroupP256, Encryption: EncrAESGCM16, PRF: PRFSHA256, Integrity: IntegritySHA256_128, KeyBits: 256}
}
func (s Suite) Validate() error {
	if s.DHGroup != GroupP256 {
		return fmt.Errorf("unsupported DH group %d", s.DHGroup)
	}
	if s.Encryption != EncrAESGCM16 || s.PRF != PRFSHA256 {
		return fmt.Errorf("unsupported cipher suite")
	}
	if s.KeyBits != 128 && s.KeyBits != 256 {
		return fmt.Errorf("invalid AES key bits")
	}
	return nil
}

type CertificateVerifier interface {
	Verify(rawCerts [][]byte, identity string) (crypto.PublicKey, error)
}
type PSKProvider interface {
	Lookup(identity string) (Secret, error)
}
