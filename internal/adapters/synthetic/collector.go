package synthetic

import (
	"context"
	"math"
	"math/cmplx"
	"math/rand"
	"sync"
	"time"

	"github.com/nmizern/wifi-csi-sensing/internal/domain"
)

const (
	subcarriers   = 52
	frameInterval = 100 * time.Millisecond
)

// Collector produces synthetic CSI frames for development without hardware
type Collector struct {
	frames    chan domain.CSIFrame
	done      chan struct{}
	closeOnce sync.Once
}

func New() *Collector {
	return &Collector{
		frames: make(chan domain.CSIFrame),
		done:   make(chan struct{}),
	}
}

func (c *Collector) Frames() <-chan domain.CSIFrame {
	return c.frames
}

func (c *Collector) Start(ctx context.Context) error {
	go c.run(ctx)
	return nil
}

func (c *Collector) Close() error {
	c.closeOnce.Do(func() { close(c.done) })
	return nil
}

func (c *Collector) run(ctx context.Context) {
	defer close(c.frames)
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	var t float64
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.done:
			return
		case now := <-ticker.C:
			frame := makeFrame(now, t)
			t += frameInterval.Seconds()
			select {
			case c.frames <- frame:
			case <-ctx.Done():
				return
			case <-c.done:
				return
			}
		}
	}
}

func makeFrame(now time.Time, t float64) domain.CSIFrame {
	subs := make([]complex128, subcarriers)
	for i := range subs {
		// bell-shaped baseline across subcarriers with slow drift and noise
		base := 20 + 10*math.Exp(-math.Pow(float64(i-subcarriers/2)/12, 2))
		drift := 2 * math.Sin(t+float64(i)/8)
		amp := base + drift + rand.NormFloat64()
		phase := rand.Float64() * 2 * math.Pi
		subs[i] = cmplx.Rect(amp, phase)
	}
	return domain.CSIFrame{
		Timestamp:   now,
		MAC:         "00:11:22:33:44:55",
		RSSI:        -50,
		NoiseFloor:  -90,
		Channel:     6,
		Subcarriers: subs,
	}
}
