package application

import (
	"encoding/binary"
	"fmt"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	"net/netip"
)

func MarshalKE(k codec.KeyExchange) []byte {
	out := make([]byte, 4+len(k.KeyData))
	binary.BigEndian.PutUint16(out, k.Group)
	copy(out[4:], k.KeyData)
	return out
}
func ParseKE(data []byte) (codec.KeyExchange, error) {
	if len(data) < 4 {
		return codec.KeyExchange{}, fmt.Errorf("KE truncated")
	}
	if len(data) > 4096 {
		return codec.KeyExchange{}, fmt.Errorf("KE too large")
	}
	return codec.KeyExchange{Group: binary.BigEndian.Uint16(data), KeyData: append([]byte(nil), data[4:]...)}, nil
}
func MarshalNotify(n codec.Notify) []byte {
	out := make([]byte, 4+len(n.SPI)+len(n.Data))
	out[0] = n.ProtocolID
	out[1] = byte(len(n.SPI))
	binary.BigEndian.PutUint16(out[2:4], n.MessageType)
	copy(out[4:], n.SPI)
	copy(out[4+len(n.SPI):], n.Data)
	return out
}
func ParseNotify(data []byte) (codec.Notify, error) {
	if len(data) < 4 {
		return codec.Notify{}, fmt.Errorf("notify truncated")
	}
	size := int(data[1])
	if 4+size > len(data) {
		return codec.Notify{}, fmt.Errorf("notify SPI truncated")
	}
	return codec.Notify{ProtocolID: data[0], SPI: append([]byte(nil), data[4:4+size]...), MessageType: binary.BigEndian.Uint16(data[2:4]), Data: append([]byte(nil), data[4+size:]...)}, nil
}
func MarshalDelete(d codec.Delete) ([]byte, error) {
	if len(d.SPIs) > 65535 {
		return nil, fmt.Errorf("too many SPIs")
	}
	out := make([]byte, 4)
	out[0] = d.ProtocolID
	out[1] = d.SPISize
	binary.BigEndian.PutUint16(out[2:4], uint16(len(d.SPIs)))
	for _, spi := range d.SPIs {
		if len(spi) != int(d.SPISize) {
			return nil, fmt.Errorf("SPI size mismatch")
		}
		out = append(out, spi...)
	}
	return out, nil
}
func ParseDelete(data []byte) (codec.Delete, error) {
	if len(data) < 4 {
		return codec.Delete{}, fmt.Errorf("delete truncated")
	}
	size := int(data[1])
	count := int(binary.BigEndian.Uint16(data[2:4]))
	if size == 0 && count > 0 || 4+size*count != len(data) {
		return codec.Delete{}, fmt.Errorf("delete sizes invalid")
	}
	d := codec.Delete{ProtocolID: data[0], SPISize: data[1]}
	for i := 0; i < count; i++ {
		start := 4 + i*size
		d.SPIs = append(d.SPIs, append([]byte(nil), data[start:start+size]...))
	}
	return d, nil
}
func MarshalIdentity(i codec.Identity) []byte { return append([]byte{i.Type, 0, 0, 0}, i.Data...) }
func ParseIdentity(data []byte) (codec.Identity, error) {
	if len(data) < 4 {
		return codec.Identity{}, fmt.Errorf("identity truncated")
	}
	if data[0] < 1 || data[0] > 11 {
		return codec.Identity{}, fmt.Errorf("identity type unsupported")
	}
	return codec.Identity{Type: data[0], Data: append([]byte(nil), data[4:]...)}, nil
}
func MarshalAuth(a codec.Authentication) []byte { return append([]byte{a.Method, 0, 0, 0}, a.Data...) }
func ParseAuth(data []byte) (codec.Authentication, error) {
	if len(data) < 4 {
		return codec.Authentication{}, fmt.Errorf("auth truncated")
	}
	return codec.Authentication{Method: data[0], Data: append([]byte(nil), data[4:]...)}, nil
}
func MarshalTS(selectors []codec.TrafficSelector) ([]byte, error) {
	if len(selectors) > 255 {
		return nil, fmt.Errorf("too many traffic selectors")
	}
	out := []byte{byte(len(selectors)), 0, 0, 0}
	for _, ts := range selectors {
		addrLen := 4
		if ts.Start.Is6() {
			addrLen = 16
		}
		size := 8 + 2*addrLen
		b := make([]byte, size)
		b[0] = ts.Type
		b[1] = ts.Protocol
		binary.BigEndian.PutUint16(b[2:4], uint16(size))
		binary.BigEndian.PutUint16(b[4:6], ts.StartPort)
		binary.BigEndian.PutUint16(b[6:8], ts.EndPort)
		copy(b[8:8+addrLen], ts.Start.AsSlice())
		copy(b[8+addrLen:], ts.End.AsSlice())
		out = append(out, b...)
	}
	return out, nil
}
func ParseTS(data []byte) ([]codec.TrafficSelector, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("TS truncated")
	}
	count := int(data[0])
	offset := 4
	out := make([]codec.TrafficSelector, 0, count)
	for i := 0; i < count; i++ {
		typ := data[offset]
		size := int(binary.BigEndian.Uint16(data[offset+2 : offset+4]))
		if offset+8 > len(data) {
			return nil, fmt.Errorf("selector header truncated")
		}
		addrLen := 4
		if typ == 8 {
			addrLen = 16
		}
		if size != 8+2*addrLen || offset+size > len(data) {
			return nil, fmt.Errorf("selector size invalid")
		}
		start, ok := netip.AddrFromSlice(data[offset+8 : offset+8+addrLen])
		if !ok {
			return nil, fmt.Errorf("invalid start address")
		}
		end, _ := netip.AddrFromSlice(data[offset+8+addrLen : offset+size])
		out = append(out, codec.TrafficSelector{Type: typ, Protocol: data[offset+1], StartPort: binary.BigEndian.Uint16(data[offset+4 : offset+6]), EndPort: binary.BigEndian.Uint16(data[offset+6 : offset+8]), Start: start.Unmap(), End: end.Unmap()})
		offset += size
	}
	if offset != len(data) {
		return nil, fmt.Errorf("TS trailing bytes")
	}
	return out, nil
}
