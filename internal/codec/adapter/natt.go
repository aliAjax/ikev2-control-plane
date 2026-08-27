package adapter

import (
	"bytes"
	"fmt"
)

var marker = []byte{0, 0, 0, 0}

func Encapsulate(packet []byte) []byte { return append(append([]byte(nil), marker...), packet...) }
func Decapsulate(packet []byte) ([]byte, error) {
	if len(packet) < 4 || !bytes.Equal(packet[:4], marker) {
		return nil, fmt.Errorf("NAT-T non-ESP marker missing")
	}
	return packet[4:], nil
}
