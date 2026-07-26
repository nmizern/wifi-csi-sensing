package serial

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/nmizern/wifi-csi-sensing/internal/domain"
)

// Field layout printed by the esp-csi examples on ESP32 / S2 / S3 / C3
const (
	fieldType = iota
	fieldID
	fieldMAC
	fieldRSSI
	fieldRate
	fieldSigMode
	fieldMCS
	fieldBandwidth
	fieldSmoothing
	fieldNotSounding
	fieldAggregation
	fieldSTBC
	fieldFECCoding
	fieldSGI
	fieldNoiseFloor
	fieldAmpduCnt
	fieldChannel
	fieldSecondaryChannel
	fieldLocalTimestamp
	fieldAnt
	fieldSigLen
	fieldRxFormat
	fieldLen
	fieldFirstWord
	fieldCount
)

const (
	linePrefix = "CSI_DATA"

	// the chip may return garbage in the first four bytes, which is two subcarriers
	invalidLeadingSubcarriers = 2
)

// ParseLine turns one CSI_DATA line into a frame
func ParseLine(line string) (domain.CSIFrame, error) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, linePrefix) {
		return domain.CSIFrame{}, fmt.Errorf("not a %s line", linePrefix)
	}

	open := strings.IndexByte(line, '[')
	if open < 0 {
		return domain.CSIFrame{}, fmt.Errorf("missing csi array")
	}

	// the board wraps the array in quotes, so the head ends with a stray comma and quote
	head := strings.Split(strings.TrimRight(line[:open], `,"`), ",")
	if len(head) != fieldCount {
		return domain.CSIFrame{}, fmt.Errorf("got %d fields, want %d", len(head), fieldCount)
	}

	raw, err := parseArray(line[open:])
	if err != nil {
		return domain.CSIFrame{}, err
	}

	frame := domain.CSIFrame{
		Timestamp:   time.Now(),
		MAC:         head[fieldMAC],
		RSSI:        int8(atoiDefault(head[fieldRSSI])),
		NoiseFloor:  int8(atoiDefault(head[fieldNoiseFloor])),
		Channel:     uint8(atoiDefault(head[fieldChannel])),
		Raw:         raw,
		Subcarriers: toSubcarriers(raw, atoiDefault(head[fieldFirstWord]) != 0),
	}
	return frame, nil
}

func parseArray(s string) ([]int16, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "[") {
		return nil, fmt.Errorf("csi array does not start with [")
	}
	end := strings.IndexByte(s, ']')
	if end < 0 {
		return nil, fmt.Errorf("csi array is not closed")
	}

	body := strings.TrimSpace(s[1:end])
	if body == "" {
		return nil, fmt.Errorf("csi array is empty")
	}

	parts := strings.Split(body, ",")
	values := make([]int16, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseInt(strings.TrimSpace(p), 10, 16)
		if err != nil {
			return nil, fmt.Errorf("bad csi value %q: %w", p, err)
		}
		values = append(values, int16(v))
	}
	return values, nil
}

// toSubcarriers folds the raw stream of imaginary and real pairs into complex numbers
func toSubcarriers(raw []int16, firstWordInvalid bool) []complex128 {
	pairs := raw
	if firstWordInvalid && len(pairs) >= invalidLeadingSubcarriers*2 {
		pairs = pairs[invalidLeadingSubcarriers*2:]
	}

	subs := make([]complex128, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		subs = append(subs, complex(float64(pairs[i+1]), float64(pairs[i])))
	}
	return subs
}

func atoiDefault(s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return v
}
