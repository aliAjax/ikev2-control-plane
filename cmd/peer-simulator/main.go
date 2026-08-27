package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"time"

	codecadapter "github.com/enterprise-labs/ikev2-control-plane/internal/codec/adapter"
	codecapp "github.com/enterprise-labs/ikev2-control-plane/internal/codec/application"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	cryptoapp "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/application"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
	selector "github.com/enterprise-labs/ikev2-control-plane/internal/selector/domain"
)

type result struct {
	InitiatorSPI      string `json:"initiator_spi"`
	ResponderSPI      string `json:"responder_spi"`
	CookieChallenge   bool   `json:"cookie_challenge"`
	Authenticated     bool   `json:"authenticated"`
	ChildSPI          uint32 `json:"child_spi"`
	RekeyedSPI        uint32 `json:"rekeyed_spi"`
	DuplicateResponse bool   `json:"duplicate_response"`
	DPD               bool   `json:"dpd"`
}

func main() {
	target := flag.String("target", "127.0.0.1:18335", "IKE UDP target")
	pskValue := flag.String("psk", "change-me-strong-psk", "pre-shared key")
	identity := flag.String("identity", "peer-simulator", "peer identity")
	natt := flag.Bool("natt", false, "use UDP 4500 non-ESP encapsulation")
	flag.Parse()
	if err := run(*target, *identity, *pskValue, *natt); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(target, identity, pskValue string, natt bool) error {
	remote, err := net.ResolveUDPAddr("udp", target)
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp", nil, remote)
	if err != nil {
		return err
	}
	defer conn.Close()
	var spiI uint64
	if err := binary.Read(rand.Reader, binary.BigEndian, &spiI); err != nil {
		return err
	}
	if spiI == 0 {
		spiI = 1
	}
	kex, err := cryptoapp.Generate(cryptodomain.GroupP256)
	if err != nil {
		return err
	}
	defer kex.Destroy()
	nonceI := make([]byte, 32)
	_, _ = rand.Read(nonceI)
	proposal, err := codecapp.MarshalSA(codec.SecurityAssociation{Proposals: []codec.Proposal{{Number: 1, ProtocolID: 1, Transforms: []codec.Transform{{Type: 1, ID: cryptodomain.EncrAESGCM16}, {Type: 2, ID: cryptodomain.IntegritySHA256_128}, {Type: 3, ID: cryptodomain.PRFSHA256}, {Type: 4, ID: cryptodomain.GroupP256}}}}})
	if err != nil {
		return err
	}
	initPayloads := []codec.Payload{{Type: codec.PayloadSA, Data: proposal}, {Type: codec.PayloadKE, Data: codecapp.MarshalKE(codec.KeyExchange{Group: cryptodomain.GroupP256, KeyData: kex.Public()})}, {Type: codec.PayloadNonce, Data: nonceI}}
	init := codec.Message{Header: codec.Header{InitiatorSPI: spiI, Exchange: codec.IKESAINIT, Flags: codec.FlagInitiator | codec.FlagVersion, MessageID: 0}, Payloads: initPayloads}
	challenge, rawChallenge, err := exchange(conn, init, natt)
	if err != nil {
		return err
	}
	notifyPayload, ok := challenge.Find(codec.PayloadNotify)
	if !ok {
		return fmt.Errorf("cookie challenge missing")
	}
	notify, err := codecapp.ParseNotify(notifyPayload.Data)
	if err != nil || notify.MessageType != codec.NotifyCookie {
		return fmt.Errorf("invalid cookie challenge")
	}
	init.Payloads = append(init.Payloads, codec.Payload{Type: codec.PayloadNotify, Data: codecapp.MarshalNotify(codec.Notify{MessageType: codec.NotifyCookie, Data: notify.Data})})
	initResponse, _, err := exchange(conn, init, natt)
	if err != nil {
		return err
	}
	if initResponse.Header.ResponderSPI == 0 {
		return fmt.Errorf("responder SPI missing")
	}
	noncePayload, ok := initResponse.Find(codec.PayloadNonce)
	if !ok {
		return fmt.Errorf("responder nonce missing")
	}
	psk := cryptodomain.NewSecret([]byte(pskValue))
	authData, err := cryptoapp.ComputePSKAuth(psk, append(append([]byte(nil), nonceI...), noncePayload.Data...))
	psk.Destroy()
	if err != nil {
		return err
	}
	authRequest := codec.Message{Header: codec.Header{InitiatorSPI: spiI, ResponderSPI: initResponse.Header.ResponderSPI, Exchange: codec.IKEAUTH, Flags: codec.FlagInitiator | codec.FlagVersion, MessageID: 1}, Payloads: []codec.Payload{{Type: codec.PayloadIDi, Data: codecapp.MarshalIdentity(codec.Identity{Type: 2, Data: []byte(identity)})}, {Type: codec.PayloadAuth, Data: codecapp.MarshalAuth(codec.Authentication{Method: 2, Data: authData})}}}
	authResponse, _, err := exchange(conn, authRequest, natt)
	if err != nil {
		return err
	}
	if _, ok := authResponse.Find(codec.PayloadAuth); !ok {
		return fmt.Errorf("authentication response missing")
	}
	ts := []codec.TrafficSelector{selector.IPv4Any()}
	childRequest := codec.Message{Header: codec.Header{InitiatorSPI: spiI, ResponderSPI: initResponse.Header.ResponderSPI, Exchange: codec.CreateChildSA, Flags: codec.FlagInitiator | codec.FlagVersion, MessageID: 2}, Payloads: []codec.Payload{{Type: codec.PayloadTSi, Data: mustTS(ts)}, {Type: codec.PayloadTSr, Data: mustTS(ts)}}}
	childResponse, rawChild, err := exchange(conn, childRequest, natt)
	if err != nil {
		return err
	}
	childSPI, err := parseChildSPI(childResponse)
	if err != nil {
		return err
	}
	duplicate, rawDuplicate, err := exchange(conn, childRequest, natt)
	if err != nil {
		return err
	}
	_ = duplicate
	rekeyRequest := childRequest
	rekeyRequest.Header.MessageID = 3
	rekeyRequest.Payloads = append(rekeyRequest.Payloads, codec.Payload{Type: codec.PayloadNotify, Data: codecapp.MarshalNotify(codec.Notify{ProtocolID: 3, SPI: uint32Bytes(childSPI), MessageType: codec.NotifyRekeySA})})
	rekeyResponse, _, err := exchange(conn, rekeyRequest, natt)
	if err != nil {
		return err
	}
	rekeySPI, err := parseChildSPI(rekeyResponse)
	if err != nil {
		return err
	}
	dpd := codec.Message{Header: codec.Header{InitiatorSPI: spiI, ResponderSPI: initResponse.Header.ResponderSPI, Exchange: codec.Informational, Flags: codec.FlagInitiator | codec.FlagVersion, MessageID: 4}}
	dpdResponse, _, err := exchange(conn, dpd, natt)
	if err != nil {
		return err
	}
	out := result{InitiatorSPI: fmt.Sprintf("%016x", spiI), ResponderSPI: fmt.Sprintf("%016x", initResponse.Header.ResponderSPI), CookieChallenge: len(rawChallenge) > 0, Authenticated: true, ChildSPI: childSPI, RekeyedSPI: rekeySPI, DuplicateResponse: bytes.Equal(rawChild, rawDuplicate), DPD: dpdResponse.Header.Exchange == codec.Informational}
	return json.NewEncoder(os.Stdout).Encode(out)
}
func exchange(conn *net.UDPConn, m codec.Message, natt bool) (codec.Message, []byte, error) {
	raw, err := codecapp.MarshalMessage(m)
	if err != nil {
		return codec.Message{}, nil, err
	}
	if natt {
		raw = codecadapter.Encapsulate(raw)
	}
	buf := make([]byte, 65535)
	for attempt := 0; attempt < 3; attempt++ {
		if _, err := conn.Write(raw); err != nil {
			return codec.Message{}, nil, err
		}
		_ = conn.SetReadDeadline(time.Now().Add(750 * time.Millisecond))
		n, err := conn.Read(buf)
		if err == nil {
			response := append([]byte(nil), buf[:n]...)
			if natt {
				response, err = codecadapter.Decapsulate(response)
				if err != nil {
					return codec.Message{}, nil, err
				}
			}
			parsed, err := codecapp.UnmarshalMessage(response)
			return parsed, response, err
		}
	}
	return codec.Message{}, nil, fmt.Errorf("exchange %d timed out", m.Header.Exchange)
}
func mustTS(ts []codec.TrafficSelector) []byte {
	out, err := codecapp.MarshalTS(ts)
	if err != nil {
		panic(err)
	}
	return out
}
func parseChildSPI(m codec.Message) (uint32, error) {
	payload, ok := m.Find(codec.PayloadSA)
	if !ok {
		return 0, fmt.Errorf("child SA proposal missing")
	}
	sa, err := codecapp.ParseSA(payload.Data)
	if err != nil {
		return 0, err
	}
	if len(sa.Proposals) != 1 || len(sa.Proposals[0].SPI) != 4 {
		return 0, fmt.Errorf("child SPI invalid")
	}
	return binary.BigEndian.Uint32(sa.Proposals[0].SPI), nil
}
func uint32Bytes(value uint32) []byte {
	out := make([]byte, 4)
	binary.BigEndian.PutUint32(out, value)
	return out
}
