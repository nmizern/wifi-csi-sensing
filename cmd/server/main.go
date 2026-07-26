package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"go.uber.org/zap"

	"github.com/nmizern/wifi-csi-sensing/internal/adapters/api"
	"github.com/nmizern/wifi-csi-sensing/internal/adapters/serial"
	"github.com/nmizern/wifi-csi-sensing/internal/adapters/synthetic"
	"github.com/nmizern/wifi-csi-sensing/internal/app"
	"github.com/nmizern/wifi-csi-sensing/internal/config"
	"github.com/nmizern/wifi-csi-sensing/internal/ports"
)

const shutdownTimeout = 5 * time.Second

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		panic(err)
	}

	logger, err := newLogger(cfg.Logging.Level)
	if err != nil {
		panic(err)
	}
	defer func() { _ = logger.Sync() }()

	collector, err := newCollector(cfg, logger)
	if err != nil {
		logger.Fatal("collector", zap.Error(err))
	}

	service := app.New(collector, logger)
	server := api.NewServer(service, cfg.Server, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		if err := service.Run(ctx); err != nil {
			logger.Error("service stopped", zap.Error(err))
			stop()
		}
	}()

	go func() {
		logger.Info("http listening", zap.String("addr", server.Addr()))
		if err := server.Start(); err != nil {
			logger.Error("http server", zap.Error(err))
			stop()
		}
	}()

	logger.Info("running", zap.String("source", cfg.Source))
	<-ctx.Done()

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", zap.Error(err))
	}
}

func newCollector(cfg *config.Config, log *zap.Logger) (ports.CSICollector, error) {
	switch cfg.Source {
	case "synthetic":
		return synthetic.New(), nil
	case "serial":
		return serial.New(cfg.Serial, log), nil
	default:
		return nil, fmt.Errorf("unknown source %q", cfg.Source)
	}
}

func newLogger(level string) (*zap.Logger, error) {
	parsed, err := zap.ParseAtomicLevel(level)
	if err != nil {
		return nil, err
	}
	cfg := zap.NewDevelopmentConfig()
	cfg.Level = parsed
	return cfg.Build()
}
