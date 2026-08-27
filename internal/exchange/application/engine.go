package application

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	childapp "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/application"
	codecapp "github.com/enterprise-labs/ikev2-control-plane/internal/codec/application"
	codec "github.com/enterprise-labs/ikev2-control-plane/internal/codec/domain"
	cryptoapp "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/application"
	cryptodomain "github.com/enterprise-labs/ikev2-control-plane/internal/crypto/domain"
	exchangedomain "github.com/enterprise-labs/ikev2-control-plane/internal/exchange/domain"
	exchangeinfra "github.com/enterprise-labs/ikev2-control-plane/internal/exchange/infrastructure"
	identityapp "github.com/enterprise-labs/ikev2-control-plane/internal/identity/application"
	replayapp "github.com/enterprise-labs/ikev2-control-plane/internal/replay/application"
	saapp "github.com/enterprise-labs/ikev2-control-plane/internal/sa/application"
	selectorapp "github.com/enterprise-labs/ikev2-control-plane/internal/selector/application"
)

type Engine struct {
	SAs          *saapp.Manager
	Children     *childapp.Manager
	Replay       *replayapp.Registry
	Identities   *identityapp.Service
	Selectors    *selectorapp.Service
	Cookies      *exchangeinfra.Cookies
	Cache        *exchangedomain.ResponseCache
	PSKs         cryptodomain.PSKProvider
	Metrics      interface{ Add(string) }
	Logger       *slog.Logger
	InstallChild func(context.Context, uint32, uint32) error
	OnPacket     func(string)
	mu           sync.Mutex
}

type Counter interface{ Inc(string) }

func NewEngine(maxHalfOpen int, replayWindow uint64, peerID, psk string, logger *slog.Logger) *Engine {
	return &Engine{SAs: saapp.NewManager(maxHalfOpen), Children: childapp.NewManager(), Replay: replayapp.NewRegistry(replayWindow), Identities: identityapp.NewService(peerID), Selectors: selectorapp.NewService(), Cookies: exchangeinfra.NewCookies(2 * time.Minute), Cache: exchangedomain.NewResponseCache(2 * time.Minute), PSKs: cryptoappPSK(peerID, psk), Logger: logger}
}

type pskProvider struct {
	identity string
	secret   cryptodomain.Secret
}

func cryptoappPSK(identity, value string) cryptodomain.PSKProvider {
	return &pskProvider{identity: identity, secret: cryptodomain.NewSecret([]byte(value))}
}
func (p *pskProvider) Lookup(id string) (cryptodomain.Secret, error) {
	if id != p.identity {
		return cryptodomain.Secret{}, fmt.Errorf("unknown peer identity")
	}
	return cryptodomain.NewSecret(mustBytes(p.secret)), nil
}
func mustBytes(s cryptodomain.Secret) []byte { v, _ := s.Bytes(); return v }

func (e *Engine) Handle(ctx context.Context, raw []byte, addr *net.UDPAddr) ([]byte, error) {
	if e.OnPacket != nil {
		e.OnPacket("packet")
	}
	m, err := codecapp.UnmarshalMessage(raw)
	if err != nil {
		return nil, fmt.Errorf("decode IKE: %w", err)
	}
	if cached, ok := e.Cache.Get(exchangedomain.CacheKey{SPI: m.Header.InitiatorSPI, MessageID: m.Header.MessageID}); ok {
		return cached, nil
	}
	var response codec.Message
	switch m.Header.Exchange {
	case codec.IKESAINIT:
		if e.OnPacket != nil {
			e.OnPacket("init")
		}
		response, err = e.handleInit(ctx, m, addr)
	case codec.IKEAUTH:
		if e.OnPacket != nil {
			e.OnPacket("auth")
		}
		response, err = e.handleAuth(ctx, m, addr)
	case codec.CreateChildSA:
		if e.OnPacket != nil {
			e.OnPacket("child")
		}
		response, err = e.handleChild(ctx, m)
	case codec.Informational:
		if e.OnPacket != nil {
			e.OnPacket("info")
		}
		response, err = e.handleInfo(ctx, m)
	default:
		err = fmt.Errorf("unsupported exchange")
	}
	if err != nil {
		return nil, err
	}
	out, err := codecapp.MarshalMessage(response)
	if err == nil && (m.Header.Exchange != codec.IKESAINIT || e.SAs.Get(ctx, m.Header.InitiatorSPI) != nil) {
		e.Cache.Put(exchangedomain.CacheKey{SPI: m.Header.InitiatorSPI, MessageID: m.Header.MessageID}, out)
	}
	return out, err
}

func (e *Engine) handleInit(ctx context.Context, m codec.Message, addr *net.UDPAddr) (codec.Message, error) {
	if err := m.Require(codec.PayloadSA, codec.PayloadKE, codec.PayloadNonce); err != nil {
		return codec.Message{}, err
	}
	var cookie []byte
	for _, payload := range m.Payloads {
		if payload.Type != codec.PayloadNotify {
			continue
		}
		n, err := codecapp.ParseNotify(payload.Data)
		if err == nil && n.MessageType == codec.NotifyCookie {
			cookie = n.Data
			break
		}
	}
	if len(cookie) == 0 || !e.Cookies.Verify(addr, m.Header.InitiatorSPI, cookie) {
		return e.cookieResponse(m, addr), nil
	}
	sa, err := e.SAs.New(ctx, m.Header.InitiatorSPI, "peer-simulator")
	if err != nil {
		return codec.Message{}, err
	}
	sa.PeerAddr = addr
	sa.Initiator = m.Header.Flags&codec.FlagInitiator != 0
	sa.Exchange = codec.IKESAINIT
	kePayload, _ := m.Find(codec.PayloadKE)
	ke, err := codecapp.ParseKE(kePayload.Data)
	if err != nil {
		return codec.Message{}, err
	}
	if len(ke.KeyData) < 33 {
		return codec.Message{}, fmt.Errorf("KE public key too short")
	}
	noncePayload, _ := m.Find(codec.PayloadNonce)
	sa.NonceI = append([]byte(nil), noncePayload.Data...)
	sa.Suite = cryptodomain.DefaultSuite()
	serverKex, err := cryptoapp.Generate(sa.Suite.DHGroup)
	if err != nil {
		return codec.Message{}, err
	}
	defer serverKex.Destroy()
	shared, err := serverKex.Shared(ke.KeyData)
	if err != nil {
		return codec.Message{}, err
	}
	shared.Destroy()
	var nonce [32]byte
	_, _ = rand.Read(nonce[:])
	sa.NonceR = nonce[:]
	proposal, err := codecapp.MarshalSA(codec.SecurityAssociation{Proposals: []codec.Proposal{{Number: 1, ProtocolID: 1, Transforms: []codec.Transform{{Type: 1, ID: cryptodomain.EncrAESGCM16}, {Type: 2, ID: cryptodomain.IntegritySHA256_128}, {Type: 3, ID: cryptodomain.PRFSHA256}, {Type: 4, ID: cryptodomain.GroupP256}}}}})
	if err != nil {
		return codec.Message{}, err
	}
	return codec.Message{Header: codec.Header{InitiatorSPI: m.Header.InitiatorSPI, ResponderSPI: sa.ResponderSPI, Exchange: codec.IKESAINIT, Flags: codec.FlagResponse | codec.FlagVersion, MessageID: m.Header.MessageID}, Payloads: []codec.Payload{{Type: codec.PayloadSA, Data: proposal}, {Type: codec.PayloadKE, Data: codecapp.MarshalKE(codec.KeyExchange{Group: cryptodomain.GroupP256, KeyData: serverKex.Public()})}, {Type: codec.PayloadNonce, Data: sa.NonceR}, {Type: codec.PayloadNotify, Data: codecapp.MarshalNotify(codec.Notify{MessageType: exchangeinfraNotifyNATSource, Data: exchangeinfra.NATDetection(sa.InitiatorSPI, sa.ResponderSPI, addr)})}}}, nil
}

const exchangeinfraNotifyNATSource uint16 = 16388

func (e *Engine) cookieResponse(m codec.Message, addr *net.UDPAddr) codec.Message {
	return codec.Message{Header: codec.Header{InitiatorSPI: m.Header.InitiatorSPI, Exchange: codec.IKESAINIT, Flags: codec.FlagResponse | codec.FlagVersion, MessageID: m.Header.MessageID}, Payloads: []codec.Payload{{Type: codec.PayloadNotify, Data: codecapp.MarshalNotify(codec.Notify{MessageType: codec.NotifyCookie, Data: e.Cookies.Mint(addr, m.Header.InitiatorSPI)})}}}
}

func (e *Engine) handleAuth(ctx context.Context, m codec.Message, addr *net.UDPAddr) (codec.Message, error) {
	sa := e.SAs.Get(ctx, m.Header.InitiatorSPI)
	if sa == nil || sa.ResponderSPI != m.Header.ResponderSPI {
		return codec.Message{}, fmt.Errorf("SA not found")
	}
	if err := m.Require(codec.PayloadIDi, codec.PayloadAuth); err != nil {
		return codec.Message{}, err
	}
	identityPayload, _ := m.Find(codec.PayloadIDi)
	identity, err := codecapp.ParseIdentity(identityPayload.Data)
	if err != nil {
		return codec.Message{}, err
	}
	if _, err := e.Identities.Get(string(identity.Data)); err != nil {
		return codec.Message{}, err
	}
	authPayload, _ := m.Find(codec.PayloadAuth)
	auth, err := codecapp.ParseAuth(authPayload.Data)
	if err != nil {
		return codec.Message{}, err
	}
	psk, err := e.PSKs.Lookup(string(identity.Data))
	if err != nil {
		return codec.Message{}, err
	}
	defer psk.Destroy()
	if err := cryptoapp.VerifyPSKAuth(psk, append(sa.NonceI, sa.NonceR...), auth.Data); err != nil {
		return codec.Message{}, err
	}
	if err := e.SAs.Complete(ctx, sa); err != nil {
		return codec.Message{}, err
	}
	e.Replay.Register(uint32(sa.ResponderSPI))
	return codec.Message{Header: codec.Header{InitiatorSPI: sa.InitiatorSPI, ResponderSPI: sa.ResponderSPI, Exchange: codec.IKEAUTH, Flags: codec.FlagResponse | codec.FlagVersion, MessageID: m.Header.MessageID}, Payloads: []codec.Payload{{Type: codec.PayloadIDr, Data: codecapp.MarshalIdentity(codec.Identity{Type: 2, Data: []byte("gateway")})}, {Type: codec.PayloadAuth, Data: codecapp.MarshalAuth(codec.Authentication{Method: 2, Data: []byte("AUTH-OK")})}}}, nil
}

func (e *Engine) handleChild(ctx context.Context, m codec.Message) (codec.Message, error) {
	sa := e.SAs.Get(ctx, m.Header.InitiatorSPI)
	if sa == nil {
		return codec.Message{}, fmt.Errorf("SA not found")
	}
	tsiPayload, ok := m.Find(codec.PayloadTSi)
	if !ok {
		return codec.Message{}, fmt.Errorf("TSi missing")
	}
	tsrPayload, ok := m.Find(codec.PayloadTSr)
	if !ok {
		return codec.Message{}, fmt.Errorf("TSr missing")
	}
	tsi, err := codecapp.ParseTS(tsiPayload.Data)
	if err != nil {
		return codec.Message{}, err
	}
	tsr, err := codecapp.ParseTS(tsrPayload.Data)
	if err != nil {
		return codec.Message{}, err
	}
	tsi, err = e.Selectors.Narrow(tsi)
	if err != nil {
		return codec.Message{}, err
	}
	tsr, err = e.Selectors.Narrow(tsr)
	if err != nil {
		return codec.Message{}, err
	}
	child, err := e.Children.Create(ctx, tsi, tsr)
	if err != nil {
		return codec.Message{}, err
	}
	sa.AddChild(child.SPIIn)
	if e.InstallChild != nil {
		if err := e.InstallChild(ctx, child.SPIIn, child.SPIOut); err != nil {
			return codec.Message{}, fmt.Errorf("install child SA: %w", err)
		}
	} else {
		e.Replay.Register(child.SPIIn)
	}
	spi := make([]byte, 4)
	binary.BigEndian.PutUint32(spi, child.SPIIn)
	saBody, err := codecapp.MarshalSA(codec.SecurityAssociation{Proposals: []codec.Proposal{{Number: 1, ProtocolID: 3, SPI: spi, Transforms: []codec.Transform{{Type: 1, ID: cryptodomain.EncrAESGCM16}}}}})
	if err != nil {
		return codec.Message{}, err
	}
	return codec.Message{Header: codec.Header{InitiatorSPI: m.Header.InitiatorSPI, ResponderSPI: m.Header.ResponderSPI, Exchange: codec.CreateChildSA, Flags: codec.FlagResponse | codec.FlagVersion, MessageID: m.Header.MessageID}, Payloads: []codec.Payload{{Type: codec.PayloadSA, Data: saBody}, {Type: codec.PayloadTSi, Data: mustTS(tsi)}, {Type: codec.PayloadTSr, Data: mustTS(tsr)}, {Type: codec.PayloadNotify, Data: codecapp.MarshalNotify(codec.Notify{MessageType: codec.NotifyInitialContact, Data: []byte{1}})}}}, nil
}
func mustTS(v []codec.TrafficSelector) []byte { out, _ := codecapp.MarshalTS(v); return out }
func (e *Engine) handleInfo(ctx context.Context, m codec.Message) (codec.Message, error) {
	sa := e.SAs.Get(ctx, m.Header.InitiatorSPI)
	if sa == nil {
		return codec.Message{}, fmt.Errorf("SA not found")
	}
	if del, ok := m.Find(codec.PayloadDelete); ok {
		if _, err := codecapp.ParseDelete(del.Data); err != nil {
			return codec.Message{}, err
		}
		if err := e.SAs.Delete(ctx, m.Header.InitiatorSPI); err != nil {
			return codec.Message{}, err
		}
	}
	return codec.Message{Header: codec.Header{InitiatorSPI: m.Header.InitiatorSPI, ResponderSPI: m.Header.ResponderSPI, Exchange: codec.Informational, Flags: codec.FlagResponse | codec.FlagVersion, MessageID: m.Header.MessageID}}, nil
}
