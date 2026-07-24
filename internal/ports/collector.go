package ports

import (
	"context"

	"github.com/nmizern/wifi-csi-sensing/internal/domain"
)

// CSICollector is any source of CSI frames, real serial or synthetic
type CSICollector interface {
	Start(ctx context.Context) error
	Frames() <-chan domain.CSIFrame
	Close() error
}
