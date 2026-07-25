package api

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"go.uber.org/zap"

	"github.com/nmizern/wifi-csi-sensing/internal/domain"
)

const writeTimeout = 5 * time.Second

// FrameSource is whatever can hand out a live stream of frames
type FrameSource interface {
	Subscribe() (<-chan domain.CSIFrame, func())
}

type frameMessage struct {
	Timestamp int64     `json:"ts"`
	RSSI      int8      `json:"rssi"`
	Channel   uint8     `json:"channel"`
	Amps      []float64 `json:"amps"`
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		s.log.Warn("websocket accept", zap.Error(err))
		return
	}
	defer conn.CloseNow()

	// CloseRead drains incoming messages and cancels the context when the peer leaves
	ctx := conn.CloseRead(r.Context())

	frames, unsubscribe := s.source.Subscribe()
	defer unsubscribe()

	s.log.Info("viewer connected", zap.String("remote", r.RemoteAddr))
	defer s.log.Info("viewer disconnected", zap.String("remote", r.RemoteAddr))

	for {
		select {
		case <-ctx.Done():
			return
		case frame, ok := <-frames:
			if !ok {
				conn.Close(websocket.StatusNormalClosure, "")
				return
			}
			if err := writeFrame(ctx, conn, frame); err != nil {
				return
			}
		}
	}
}

func writeFrame(ctx context.Context, conn *websocket.Conn, frame domain.CSIFrame) error {
	msg := frameMessage{
		Timestamp: frame.Timestamp.UnixMilli(),
		RSSI:      frame.RSSI,
		Channel:   frame.Channel,
		Amps:      frame.Amplitudes(),
	}

	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return wsjson.Write(ctx, conn, msg)
}
