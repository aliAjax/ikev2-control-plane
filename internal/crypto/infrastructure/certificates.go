package infrastructure

import (
	"crypto"
	"crypto/x509"
	"fmt"
)

type CertificateVerifier struct{ Roots *x509.CertPool }

func (v CertificateVerifier) Verify(rawCerts [][]byte, identity string) (crypto.PublicKey, error) {
	if len(rawCerts) == 0 {
		return nil, fmt.Errorf("certificate chain empty")
	}
	leaf, err := x509.ParseCertificate(rawCerts[0])
	if err != nil {
		return nil, fmt.Errorf("parse leaf: %w", err)
	}
	pool := x509.NewCertPool()
	for _, raw := range rawCerts[1:] {
		cert, err := x509.ParseCertificate(raw)
		if err != nil {
			return nil, err
		}
		pool.AddCert(cert)
	}
	_, err = leaf.Verify(x509.VerifyOptions{Roots: v.Roots, Intermediates: pool, DNSName: identity, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}})
	if err != nil {
		return nil, fmt.Errorf("verify certificate: %w", err)
	}
	return leaf.PublicKey, nil
}
