package application

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	pooladapter "github.com/enterprise-labs/ikev2-control-plane/internal/addresspool/adapter"
	poolapp "github.com/enterprise-labs/ikev2-control-plane/internal/addresspool/application"
	childadapter "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/adapter"
	childinfra "github.com/enterprise-labs/ikev2-control-plane/internal/childsa/infrastructure"
	dataplaneadapter "github.com/enterprise-labs/ikev2-control-plane/internal/dataplane/adapter"
	dataplaneapp "github.com/enterprise-labs/ikev2-control-plane/internal/dataplane/application"
	exchangeadapter "github.com/enterprise-labs/ikev2-control-plane/internal/exchange/adapter"
	exchangeapp "github.com/enterprise-labs/ikev2-control-plane/internal/exchange/application"
	identityadapter "github.com/enterprise-labs/ikev2-control-plane/internal/identity/adapter"
	platformadapter "github.com/enterprise-labs/ikev2-control-plane/internal/platform/adapter"
	platforminfra "github.com/enterprise-labs/ikev2-control-plane/internal/platform/infrastructure"
	replayadapter "github.com/enterprise-labs/ikev2-control-plane/internal/replay/adapter"
	saadapter "github.com/enterprise-labs/ikev2-control-plane/internal/sa/adapter"
	selectoradapter "github.com/enterprise-labs/ikev2-control-plane/internal/selector/adapter"
)

type Runtime struct {
	Config    Config
	Engine    *exchangeapp.Engine
	UDP       *exchangeadapter.UDPServer
	NATT      *exchangeadapter.UDPServer
	HTTP      *http.Server
	Ready     *platforminfra.Readiness
	Metrics   *Metrics
	Dataplane *dataplaneapp.Simulator
	Logger    *slog.Logger
}

func BuildRuntime(c Config, logger *slog.Logger) (*Runtime, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	engine := exchangeapp.NewEngine(c.MaxHalfOpen, c.ReplayWindow, c.PeerID, c.PSK, logger)
	metrics := &Metrics{}
	engine.OnPacket = func(kind string) {
		metrics.Packets.Add(1)
		switch kind {
		case "init":
			metrics.Init.Add(1)
		case "auth":
			metrics.Auth.Add(1)
		case "child":
			metrics.Child.Add(1)
		case "info":
			metrics.Info.Add(1)
		}
	}
	data := dataplaneapp.NewSimulator(engine.Replay)
	engine.InstallChild = data.Install
	pool, err := poolapp.NewPool(c.AddressPool, 24*time.Hour)
	if err != nil {
		return nil, err
	}
	ready := &platforminfra.Readiness{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !ready.Ready() {
			http.Error(w, "not ready", 503)
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		metrics.Write(w)
	})
	admin := http.NewServeMux()
	saHandler := saadapter.Handler{Manager: engine.SAs}
	childHandler := childadapter.Handler{Manager: engine.Children}
	identityHandler := identityadapter.Handler{Service: engine.Identities}
	selectorHandler := selectoradapter.Handler{Service: engine.Selectors}
	poolHandler := pooladapter.Handler{Pool: pool}
	replayHandler := replayadapter.Handler{Registry: engine.Replay}
	espHandler := dataplaneadapter.Handler{Simulator: data}
	rekeys := childinfra.NewCoordinator()
	admin.HandleFunc("GET /v1/sas", saHandler.List)
	admin.HandleFunc("GET /v1/child-sas", childHandler.List)
	admin.HandleFunc("GET /v1/peers", identityHandler.List)
	admin.HandleFunc("POST /v1/peers", identityHandler.Publish)
	admin.HandleFunc("GET /v1/policies/current", selectorHandler.Current)
	admin.HandleFunc("POST /v1/policies", selectorHandler.Publish)
	admin.HandleFunc("GET /v1/leases", poolHandler.List)
	admin.HandleFunc("POST /v1/replay/check", replayHandler.Check)
	admin.HandleFunc("POST /v1/esp/receive", espHandler.Receive)
	admin.HandleFunc("POST /v1/child-sas/{spi}/rekey", func(w http.ResponseWriter, r *http.Request) {
		old, err := strconv.ParseUint(r.PathValue("spi"), 10, 32)
		if err != nil {
			http.Error(w, "invalid SPI", 400)
			return
		}
		if err := rekeys.Begin(r.Context(), uint32(old)); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		defer rekeys.End(uint32(old))
		items := engine.Children.List(r.Context())
		var found bool
		for _, item := range items {
			if item.SPIIn == uint32(old) {
				found = true
				next, err := engine.Children.Create(r.Context(), item.TSi, item.TSr)
				if err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				if err := data.Install(r.Context(), next.SPIIn, next.SPIOut); err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				writeJSON(w, 201, next)
				return
			}
		}
		if !found {
			http.Error(w, "child SA not found", 404)
		}
	})
	mux.Handle("/v1/", platformadapter.Auth(c.AdminToken, http.MaxBytesHandler(admin, 1<<20)))
	limiter := platformadapter.NewLimiter(100)
	handler := platformadapter.WithRequestID(platformadapter.Recover(logger, limiter.Wrap(mux)))
	httpServer := &http.Server{Addr: c.AdminAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	runtime := &Runtime{Config: c, Engine: engine, UDP: &exchangeadapter.UDPServer{Addr: c.ListenAddr, Engine: engine, Logger: logger}, NATT: &exchangeadapter.UDPServer{Addr: c.NATAddr, NATT: true, Engine: engine, Logger: logger}, HTTP: httpServer, Ready: ready, Metrics: metrics, Dataplane: data, Logger: logger}
	return runtime, nil
}
func (r *Runtime) Start(ctx context.Context) error {
	if err := r.UDP.Start(ctx); err != nil {
		return err
	}
	if err := r.NATT.Start(ctx); err != nil {
		_ = r.UDP.Close()
		return err
	}
	r.Ready.Set(true)
	go func() {
		if err := r.HTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			r.Logger.Error("admin server", "error", err)
		}
	}()
	return nil
}
func (r *Runtime) Close(ctx context.Context) error {
	r.Ready.Set(false)
	_ = r.UDP.Close()
	_ = r.NATT.Close()
	return r.HTTP.Shutdown(ctx)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func DefaultLogger() *slog.Logger { return slog.New(slog.NewJSONHandler(os.Stdout, nil)) }
