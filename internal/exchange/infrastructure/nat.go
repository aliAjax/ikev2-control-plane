package infrastructure

import (
	"crypto/sha1"
	"encoding/binary"
	"net"
)

func NATDetection(spiI, spiR uint64, addr *net.UDPAddr) []byte {
	h := sha1.New()
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], spiI)
	binary.BigEndian.PutUint64(b[8:], spiR)
	h.Write(b[:])
	h.Write(addr.IP)
	var port [2]byte
	binary.BigEndian.PutUint16(port[:], uint16(addr.Port))
	h.Write(port[:])
	return h.Sum(nil)
}
