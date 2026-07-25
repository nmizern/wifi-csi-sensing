package app

import (
	"context"
	"sync"

	"go.uber.org/zap"

	"github.com/nmizern/wifi-csi-sensing/internal/domain"
	"github.com/nmizern/wifi-csi-sensing/internal/ports"
)

const subscriberBuffer = 32

// Service pulls frames from the collector and fans them out to subscribers
type Service struct {
	collector ports.CSICollector
	log       *zap.Logger

	mu   sync.RWMutex
	subs map[chan domain.CSIFrame]struct{}
}

func New(collector ports.CSICollector, log *zap.Logger) *Service {
	return &Service{
		collector: collector,
		log:       log,
		subs:      make(map[chan domain.CSIFrame]struct{}),
	}
}

// Subscribe returns a frame stream and the function that releases it
func (s *Service) Subscribe() (<-chan domain.CSIFrame, func()) {
	ch := make(chan domain.CSIFrame, subscriberBuffer)

	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()

	var once sync.Once
	return ch, func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.subs, ch)
			s.mu.Unlock()
			close(ch)
		})
	}
}

func (s *Service) Run(ctx context.Context) error {
	if err := s.collector.Start(ctx); err != nil {
		return err
	}
	defer s.collector.Close()

	for {
		select {
		case <-ctx.Done():
			return nil
		case frame, ok := <-s.collector.Frames():
			if !ok {
				return nil
			}
			s.broadcast(frame)
		}
	}
}

func (s *Service) broadcast(frame domain.CSIFrame) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for ch := range s.subs {
		select {
		case ch <- frame:
		default:
			// a stalled viewer must not stall the pipeline, drop instead
		}
	}
}
