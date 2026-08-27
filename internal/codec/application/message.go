package application

import (
	"encoding/binary"
	"fmt"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
)

func MarshalMessage(m codec.Message) ([]byte, error) {
	if len(m.Payloads) > 0 {
		m.Header.NextPayload = m.Payloads[0].Type
	} else {
		m.Header.NextPayload = codec.PayloadNone
	}
	body := make([]byte, 0)
	for i, p := range m.Payloads {
		next := codec.PayloadNone
		if i+1 < len(m.Payloads) {
			next = m.Payloads[i+1].Type
		}
		if len(p.Data) > 65531 {
			return nil, fmt.Errorf("payload %d too large", p.Type)
		}
		flags := byte(0)
		if p.Critical {
			flags = 0x80
		}
		header := []byte{byte(next), flags, 0, 0}
		binary.BigEndian.PutUint16(header[2:], uint16(4+len(p.Data)))
		body = append(body, header...)
		body = append(body, p.Data...)
	}
	m.Header.Length = uint32(codec.HeaderLength + len(body))
	out := make([]byte, codec.HeaderLength)
	binary.BigEndian.PutUint64(out[0:8], m.Header.InitiatorSPI)
	binary.BigEndian.PutUint64(out[8:16], m.Header.ResponderSPI)
	out[16] = byte(m.Header.NextPayload)
	out[17] = m.Header.Version
	if out[17] == 0 {
		out[17] = 0x20
	}
	out[18] = byte(m.Header.Exchange)
	out[19] = m.Header.Flags
	binary.BigEndian.PutUint32(out[20:24], m.Header.MessageID)
	binary.BigEndian.PutUint32(out[24:28], m.Header.Length)
	return append(out, body...), nil
}
func UnmarshalMessage(data []byte) (codec.Message, error) {
	nextByte := data[16]
	if len(data) < codec.HeaderLength {
		return codec.Message{}, fmt.Errorf("IKE header truncated: %d", len(data))
	}
	h := codec.Header{InitiatorSPI: binary.BigEndian.Uint64(data[:8]), ResponderSPI: binary.BigEndian.Uint64(data[8:16]), NextPayload: codec.PayloadType(data[16]), Version: data[17], Exchange: codec.Exchange(data[18]), Flags: data[19], MessageID: binary.BigEndian.Uint32(data[20:24]), Length: binary.BigEndian.Uint32(data[24:28])}
	if err := h.Validate(); err != nil {
		return codec.Message{}, err
	}
	if int(h.Length) != len(data) {
		return codec.Message{}, fmt.Errorf("declared length %d differs from datagram %d", h.Length, len(data))
	}
	next := codec.PayloadType(nextByte)
	offset := codec.HeaderLength
	payloads := make([]codec.Payload, 0, 8)
	for next != codec.PayloadNone {
		if offset+4 > len(data) {
			return codec.Message{}, fmt.Errorf("payload header truncated")
		}
		following := codec.PayloadType(data[offset])
		critical := data[offset+1]&0x80 != 0
		length := int(binary.BigEndian.Uint16(data[offset+2 : offset+4]))
		if length < 4 || offset+length > len(data) {
			return codec.Message{}, fmt.Errorf("invalid payload length %d", length)
		}
		if !KnownPayload(next) && critical {
			return codec.Message{}, fmt.Errorf("unsupported critical payload %d", next)
		}
		payloads = append(payloads, codec.Payload{Type: next, Critical: critical, Data: append([]byte(nil), data[offset+4:offset+length]...)})
		offset += length
		next = following
		if len(payloads) > 64 {
			return codec.Message{}, fmt.Errorf("too many payloads")
		}
	}
	if offset != len(data) {
		return codec.Message{}, fmt.Errorf("trailing %d bytes", len(data)-offset)
	}
	return codec.Message{Header: h, Payloads: payloads, Raw: append([]byte(nil), data...)}, nil
}
func KnownPayload(t codec.PayloadType) bool {
	return t == codec.PayloadSA || t == codec.PayloadKE || t == codec.PayloadIDi || t == codec.PayloadIDr || t == codec.PayloadCert || t == codec.PayloadCertReq || t == codec.PayloadAuth || t == codec.PayloadNonce || t == codec.PayloadNotify || t == codec.PayloadDelete || t == codec.PayloadVendor || t == codec.PayloadTSi || t == codec.PayloadTSr || t == codec.PayloadSK || t == codec.PayloadCP
}
