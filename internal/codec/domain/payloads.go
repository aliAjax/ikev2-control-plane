package domain

import "net/netip"

type Transform struct {
	Type      uint8
	ID        uint16
	KeyLength uint16
}
type Proposal struct {
	Number     uint8
	ProtocolID uint8
	SPI        []byte
	Transforms []Transform
}
type SecurityAssociation struct{ Proposals []Proposal }
type KeyExchange struct {
	Group   uint16
	KeyData []byte
}
type Notify struct {
	ProtocolID  uint8
	SPI         []byte
	MessageType uint16
	Data        []byte
}
type Delete struct {
	ProtocolID uint8
	SPISize    uint8
	SPIs       [][]byte
}
type Identity struct {
	Type uint8
	Data []byte
}
type Authentication struct {
	Method uint8
	Data   []byte
}
type TrafficSelector struct {
	Type      uint8
	Protocol  uint8
	StartPort uint16
	EndPort   uint16
	Start     netip.Addr
	End       netip.Addr
}
type ConfigurationAttribute struct {
	Type  uint16
	Value []byte
}
type Configuration struct {
	Type       uint8
	Attributes []ConfigurationAttribute
}

const (
	NotifyInvalidSyntax  uint16 = 7
	NotifyNoProposal     uint16 = 14
	NotifyAuthFailed     uint16 = 24
	NotifyTSUnacceptable uint16 = 38
	NotifyCookie         uint16 = 16390
	NotifyNATSource      uint16 = 16388
	NotifyNATDestination uint16 = 16389
	NotifyRekeySA        uint16 = 16393
	NotifyInitialContact uint16 = 16384
)
