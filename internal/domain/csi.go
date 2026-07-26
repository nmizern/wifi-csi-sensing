package domain

import (
	"math/cmplx"
	"time"
)

// CSIFrame is one CSI snapshot for a received packet
type CSIFrame struct {
	Timestamp   time.Time
	MAC         string
	RSSI        int8
	NoiseFloor  int8
	Channel     uint8
	Subcarriers []complex128 // per subcarrier, magnitude is amplitude, angle is phase
	Raw         []int16      // gain compensated on the board
}

// Amplitudes returns the magnitude of each subcarrier
func (f CSIFrame) Amplitudes() []float64 {
	amps := make([]float64, len(f.Subcarriers))
	for i, sc := range f.Subcarriers {
		amps[i] = cmplx.Abs(sc)
	}
	return amps
}
