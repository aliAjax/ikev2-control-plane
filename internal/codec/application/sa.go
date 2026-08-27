package application

import (
	"encoding/binary"
	"fmt"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
)

func MarshalSA(sa codec.SecurityAssociation) ([]byte, error) {
	var out []byte
	for pi, p := range sa.Proposals {
		start := len(out)
		out = append(out, 0, 0, 0, 0, p.Number, p.ProtocolID, byte(len(p.SPI)), byte(len(p.Transforms)))
		out = append(out, p.SPI...)
		for ti, t := range p.Transforms {
			more := byte(3)
			if ti == len(p.Transforms)-1 {
				more = 0
			}
			length := 8
			if t.KeyLength > 0 {
				length = 12
			}
			b := make([]byte, length)
			b[0] = more
			binary.BigEndian.PutUint16(b[2:4], uint16(length))
			b[4] = t.Type
			binary.BigEndian.PutUint16(b[6:8], t.ID)
			if length == 12 {
				binary.BigEndian.PutUint16(b[8:10], 0x800e)
				binary.BigEndian.PutUint16(b[10:12], t.KeyLength)
			}
			out = append(out, b...)
		}
		if len(out)-start > 65535 {
			return nil, fmt.Errorf("proposal too large")
		}
		if pi < len(sa.Proposals)-1 {
			out[start] = 2
		}
		binary.BigEndian.PutUint16(out[start+2:start+4], uint16(len(out)-start))
	}
	return out, nil
}
func ParseSA(data []byte) (codec.SecurityAssociation, error) {
	var sa codec.SecurityAssociation
	offset := 0
	for {
		if offset == len(data) {
			break
		}
		if offset+8 > len(data) {
			return sa, fmt.Errorf("proposal truncated")
		}
		more := data[offset]
		length := int(binary.BigEndian.Uint16(data[offset+2 : offset+4]))
		if length < 8 || offset+length > len(data) {
			return sa, fmt.Errorf("proposal length invalid")
		}
		spiSize := int(data[offset+6])
		transformCount := int(data[offset+7])
		cursor := offset + 8
		if cursor+spiSize > offset+length {
			return sa, fmt.Errorf("proposal SPI truncated")
		}
		p := codec.Proposal{Number: data[offset+4], ProtocolID: data[offset+5], SPI: append([]byte(nil), data[cursor:cursor+spiSize]...)}
		cursor += spiSize
		for i := 0; i < transformCount; i++ {
			if cursor+8 > offset+length {
				return sa, fmt.Errorf("transform truncated")
			}
			tlen := int(binary.BigEndian.Uint16(data[cursor+2 : cursor+4]))
			if tlen != 8 && tlen != 12 || cursor+tlen > offset+length {
				return sa, fmt.Errorf("transform length invalid")
			}
			t := codec.Transform{Type: data[cursor+4], ID: binary.BigEndian.Uint16(data[cursor+6 : cursor+8])}
			if tlen == 12 {
				t.KeyLength = binary.BigEndian.Uint16(data[cursor+10 : cursor+12])
			}
			p.Transforms = append(p.Transforms, t)
			cursor += tlen
		}
		if cursor != offset+length {
			return sa, fmt.Errorf("proposal transform count mismatch")
		}
		sa.Proposals = append(sa.Proposals, p)
		offset += length
		if more == 0 {
			if offset != len(data) {
				return sa, fmt.Errorf("SA trailing proposals")
			}
			break
		}
		if more != 2 {
			return sa, fmt.Errorf("invalid proposal chaining")
		}
	}
	if len(sa.Proposals) == 0 {
		return sa, fmt.Errorf("SA empty")
	}
	return sa, nil
}
