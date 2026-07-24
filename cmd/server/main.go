package main

import (
	"context"
	"os"
	"os/signal"

	"go.uber.org/zap"

	"github.com/nmizern/wifi-csi-sensing/internal/adapters/synthetic"
	"github.com/nmizern/wifi-csi-sensing/internal/config"
	"github.com/nmizern/wifi-csi-sensing/internal/ports"
)

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	defer func() { _ = logger.Sync() }()

	cfg, err := config.Load("config.yaml")
	if err != nil {
		logger.Fatal("load config", zap.Error(err))
	}

	var collector ports.CSICollector
	switch cfg.Source {
	case "synthetic":
		collector = synthetic.New()
	default:
		logger.Fatal("unknown source", zap.String("source", cfg.Source))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := collector.Start(ctx); err != nil {
		logger.Fatal("start collector", zap.Error(err))
	}
	defer collector.Close()

	logger.Info("collector started", zap.String("source", cfg.Source))

	n := 0
	for {
		select {
		case <-ctx.Done():
			logger.Info("shutting down")
			return
		case frame, ok := <-collector.Frames():
			if !ok {
				return
			}
			n++
			amps := frame.Amplitudes()
			logger.Info("frame",
				zap.Int("n", n),
				zap.Int("subcarriers", len(amps)),
				zap.Float64("amp0", amps[0]),
			)
		}
	}
}
