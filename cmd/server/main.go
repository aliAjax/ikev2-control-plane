package main

import (
	"context"
	"flag"
	platform "github.com/enterprise-labs/ikev2-control-plane/internal/platform/application"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	config := flag.String("config", "configs/config.yaml", "configuration path")
	flag.Parse()
	logger := platform.DefaultLogger()
	c, err := platform.Load(*config)
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}
	runtime, err := platform.BuildRuntime(c, logger)
	if err != nil {
		logger.Error("build runtime", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := runtime.Start(ctx); err != nil {
		logger.Error("start runtime", "error", err)
		os.Exit(1)
	}
	logger.Info("IKEv2 service started", "ike", c.ListenAddr, "natt", c.NATAddr, "admin", c.AdminAddr)
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), c.ShutdownTimeout)
	defer cancel()
	if err := runtime.Close(shutdown); err != nil {
		logger.Error("shutdown", "error", err)
	}
}
