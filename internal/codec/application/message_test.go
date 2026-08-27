package application

import (
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	"testing"
)

func TestMessageRoundTrip(t *testing.T) {
	m := codec.Message{Header: codec.Header{InitiatorSPI: 1, Exchange: codec.IKESAINIT, Flags: codec.FlagInitiator | codec.FlagVersion}, Payloads: []codec.Payload{{Type: codec.PayloadNonce, Data: []byte("0123456789abcdef")}, {Type: codec.PayloadNotify, Data: MarshalNotify(codec.Notify{MessageType: codec.NotifyCookie, Data: []byte("cookie")})}}}
	raw, err := MarshalMessage(m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := UnmarshalMessage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Payloads) != 2 || got.Payloads[1].Type != codec.PayloadNotify {
		t.Fatalf("unexpected payloads %#v", got.Payloads)
	}
}
func TestRejectLengthMismatch(t *testing.T) {
	m := codec.Message{Header: codec.Header{InitiatorSPI: 1, Exchange: codec.IKESAINIT, Flags: codec.FlagInitiator | codec.FlagVersion}}
	raw, _ := MarshalMessage(m)
	raw = append(raw, 0)
	if _, err := UnmarshalMessage(raw); err == nil {
		t.Fatal("expected length rejection")
	}
}
