package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	codecadapter "github.com/enterprise-labs/ikev2-control-plane/internal/codec/adapter"
	exchangeapp "github.com/enterprise-labs/ikev2-control-plane/internal/exchange/application"
)

type UDPServer struct {
	Addr   string
	NATT   bool
	Engine *exchangeapp.Engine
	Logger *slog.Logger
	mu     sync.Mutex
	conn   *net.UDPConn
	wg     sync.WaitGroup
}

func (s *UDPServer) Start(ctx context.Context) error {
	addr, err := net.ResolveUDPAddr("udp", s.Addr)
	if err != nil {
		return fmt.Errorf("resolve UDP: %w", err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("listen UDP %s: %w", s.Addr, err)
	}
	s.mu.Lock()
	s.conn = conn
	s.mu.Unlock()
	s.wg.Add(1)
	go s.loop(ctx, conn)
	return nil
}
func (s *UDPServer) loop(ctx context.Context, conn *net.UDPConn) {
	defer s.wg.Done()
	buf := make([]byte, 65535)
	for {
		_ = conn.SetReadDeadline(time.Now().Add(time.Second))
		n, peer, err := conn.ReadFromUDP(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			s.Logger.Error("UDP read", "error", err)
			continue
		}
		packet := append([]byte(nil), buf[:n]...)
		if s.NATT {
			packet, err = codecadapter.Decapsulate(packet)
			if err != nil {
				s.Logger.Warn("invalid NAT-T packet", "peer", peer.String(), "error", err)
				continue
			}
		}
		response, err := s.Engine.Handle(ctx, packet, peer)
		if err != nil {
			s.Logger.Warn("IKE exchange rejected", "peer", peer.String(), "error", err)
			continue
		}
		if s.NATT {
			response = codecadapter.Encapsulate(response)
		}
		if _, err := conn.WriteToUDP(response, peer); err != nil {
			s.Logger.Error("UDP write", "peer", peer.String(), "error", err)
		}
	}
}
func (s *UDPServer) Close() error {
	s.mu.Lock()
	conn := s.conn
	s.conn = nil
	s.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
	s.wg.Wait()
	return nil
}
