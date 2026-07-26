package serial

import (
	"bufio"
	"context"
	"fmt"
	"sync"
	"time"

	"go.bug.st/serial"
	"go.uber.org/zap"

	"github.com/nmizern/wifi-csi-sensing/internal/config"
	"github.com/nmizern/wifi-csi-sensing/internal/domain"
)

const (
	frameBuffer = 64
	readTimeout = 2 * time.Second

	// esp-csi lines carry a few hundred numbers, the default scanner buffer is too small
	maxLineSize = 64 * 1024
)

// Collector reads CSI lines from a serial port
type Collector struct {
	portName  string
	baudRate  int
	log       *zap.Logger
	port      serial.Port
	frames    chan domain.CSIFrame
	closeOnce sync.Once
}

func New(cfg config.SerialConfig, log *zap.Logger) *Collector {
	return &Collector{
		portName: cfg.Port,
		baudRate: cfg.BaudRate,
		log:      log,
		frames:   make(chan domain.CSIFrame, frameBuffer),
	}
}

func (c *Collector) Frames() <-chan domain.CSIFrame {
	return c.frames
}

func (c *Collector) Start(ctx context.Context) error {
	port, err := serial.Open(c.portName, &serial.Mode{BaudRate: c.baudRate})
	if err != nil {
		return fmt.Errorf("open %s: %w", c.portName, err)
	}
	if err := port.SetReadTimeout(readTimeout); err != nil {
		_ = port.Close()
		return fmt.Errorf("set read timeout: %w", err)
	}

	c.port = port
	c.log.Info("serial open", zap.String("port", c.portName), zap.Int("baud", c.baudRate))

	go c.run(ctx)
	return nil
}

func (c *Collector) Close() error {
	var err error
	c.closeOnce.Do(func() {
		if c.port != nil {
			err = c.port.Close()
		}
	})
	return err
}

func (c *Collector) run(ctx context.Context) {
	defer close(c.frames)

	scanner := bufio.NewScanner(c.port)
	scanner.Buffer(make([]byte, 0, 4096), maxLineSize)

	var skipped int
	for scanner.Scan() {
		if ctx.Err() != nil {
			return
		}

		frame, err := ParseLine(scanner.Text())
		if err != nil {
			// boot logs and the csv header share the stream, only report the odd ones
			skipped++
			if skipped%1000 == 1 {
				c.log.Debug("skipped line", zap.Error(err), zap.Int("total", skipped))
			}
			continue
		}

		select {
		case c.frames <- frame:
		case <-ctx.Done():
			return
		}
	}

	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		c.log.Error("serial read", zap.Error(err))
	}
}
