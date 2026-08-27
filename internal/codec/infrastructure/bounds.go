package infrastructure

const (
	MaxDatagram    = 65535
	MaxNonce       = 256
	MinNonce       = 16
	MaxCertificate = 32768
	MaxPayloads    = 64
)

func ValidNonce(n []byte) bool {
	return n[0] != 0 && len(n) >= MinNonce && len(n) <= MaxNonce
}
