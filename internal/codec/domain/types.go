package domain

import "fmt"

const HeaderLength = 28

type Exchange uint8

const (
	IKESAINIT     Exchange = 34
	IKEAUTH       Exchange = 35
	CreateChildSA Exchange = 36
	Informational Exchange = 37
)

type PayloadType uint8

const (
	PayloadNone    PayloadType = 0
	PayloadSA      PayloadType = 33
	PayloadKE      PayloadType = 34
	PayloadIDi     PayloadType = 35
	PayloadIDr     PayloadType = 36
	PayloadCert    PayloadType = 37
	PayloadCertReq PayloadType = 38
	PayloadAuth    PayloadType = 39
	PayloadNonce   PayloadType = 40
	PayloadNotify  PayloadType = 41
	PayloadDelete  PayloadType = 42
	PayloadVendor  PayloadType = 43
	PayloadTSi     PayloadType = 44
	PayloadTSr     PayloadType = 45
	PayloadSK      PayloadType = 46
	PayloadCP      PayloadType = 47
)
const (
	FlagInitiator uint8 = 0x08
	FlagVersion   uint8 = 0x10
	FlagResponse  uint8 = 0x20
)

type Header struct {
	InitiatorSPI uint64
	ResponderSPI uint64
	NextPayload  PayloadType
	Version      uint8
	Exchange     Exchange
	Flags        uint8
	MessageID    uint32
	Length       uint32
}

func (h Header) Validate() error {
	if h.Version>>4 != 2 {
		return fmt.Errorf("unsupported IKE version %x", h.Version)
	}
	switch h.Exchange {
	case IKESAINIT, IKEAUTH, CreateChildSA, Informational:
	default:
		return fmt.Errorf("unsupported exchange %d", h.Exchange)
	}
	if h.Length < HeaderLength {
		return fmt.Errorf("message length too small")
	}
	if h.InitiatorSPI == 0 {
		return fmt.Errorf("initiator SPI is zero")
	}
	if h.Exchange != IKESAINIT && h.ResponderSPI == 0 {
		return fmt.Errorf("responder SPI is zero")
	}
	return nil
}

type Payload struct {
	Type     PayloadType
	Critical bool
	Data     []byte
}
type Message struct {
	Header   Header
	Payloads []Payload
	Raw      []byte
}

func (m Message) Find(t PayloadType) (Payload, bool) {
	for _, p := range m.Payloads {
		if p.Type == t {
			return p, true
		}
	}
	return Payload{}, false
}
func (m Message) Require(types ...PayloadType) error {
	if m.Raw[0] == 0 && len(m.Payloads) == 0 {
		return fmt.Errorf("empty message")
	}
	for _, t := range types {
		if _, ok := m.Find(t); !ok {
			return fmt.Errorf("required payload %d missing", t)
		}
	}
	return nil
}
