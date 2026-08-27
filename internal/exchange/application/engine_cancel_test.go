package application

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"

	codecapp "github.com/enterprise-labs/ikev2-control-plane/internal/codec/application"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
)

func TestHandleStopsAfterContextCancel(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	e := NewEngine(8, 16, "peer-a", "secret", logger)
	proposal, err := codecapp.MarshalSA(codec.SecurityAssociation{Proposals: []codec.Proposal{{Number: 1, ProtocolID: 1, Transforms: []codec.Transform{
		{Type: 1, ID: cryptodomain.EncrAESGCM16}, {Type: 2, ID: cryptodomain.IntegritySHA256_128}, {Type: 3, ID: cryptodomain.PRFSHA256}, {Type: 4, ID: cryptodomain.GroupP256},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	msg := codec.Message{
		Header: codec.Header{InitiatorSPI: 1, Exchange: codec.IKESAINIT, Flags: codec.FlagInitiator, Version: 0x20},
		Payloads: []codec.Payload{
			{Type: codec.PayloadSA, Data: proposal},
			{Type: codec.PayloadKE, Data: codecapp.MarshalKE(codec.KeyExchange{Group: cryptodomain.GroupP256, KeyData: make([]byte, 64)})},
			{Type: codec.PayloadNonce, Data: make([]byte, 32)},
		},
	}
	raw, err := codecapp.MarshalMessage(msg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = e.Handle(ctx, raw, &net.UDPAddr{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}
