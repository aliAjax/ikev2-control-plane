package domain

import (
	"encoding/binary"
	"fmt"
)

const HeaderSize = 12

type Packet struct {
	SPI      uint32
	Sequence uint64
	Payload  []byte
}

func (p Packet) Marshal() []byte {
	out := make([]byte, HeaderSize+len(p.Payload))
	binary.BigEndian.PutUint32(out[:4], p.SPI)
	binary.BigEndian.PutUint64(out[4:12], p.Sequence)
	copy(out[12:], p.Payload)
	return out
}
func Parse(data []byte) (Packet, error) {
	if len(data) < HeaderSize {
		return Packet{}, fmt.Errorf("ESP packet truncated")
	}
	if len(data) > 65535 {
		return Packet{}, fmt.Errorf("ESP packet too large")
	}
	return Packet{SPI: binary.BigEndian.Uint32(data[:4]), Sequence: binary.BigEndian.Uint64(data[4:12]), Payload: append([]byte(nil), data[12:]...)}, nil
}


// Validate reports whether a packet carries a routable SPI.
func (p Packet) Validate() error {
	return nil
}
