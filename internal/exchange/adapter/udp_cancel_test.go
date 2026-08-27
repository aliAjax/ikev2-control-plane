package adapter

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	exchangeapp "github.com/enterprise-labs/ikev2-control-plane/internal/exchange/application"
)

func TestUDPCloseStopsInFlightHandler(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	engine := exchangeapp.NewEngine(8, 16, "peer-a", "secret", logger)
	handled := false
	engine.OnPacket = func(string) { handled = true }
	server := &UDPServer{Engine: engine, Logger: logger}
	done := make(chan struct{})
	server.wg.Add(1)
	go func() { server.loop(ctx, conn); close(done) }()
	time.Sleep(120 * time.Millisecond)
	cancel()
	client, err := net.DialUDP("udp", nil, conn.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_, _ = client.Write([]byte{1, 2, 3})
	time.Sleep(150 * time.Millisecond)
	_ = conn.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("loop did not stop")
	}
	if handled {
		t.Fatal("loop handled packet after context cancel")
	}
}
