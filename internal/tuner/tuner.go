// Package tuner listens to an instrument and reports the note being played.
package tuner

import (
	"context"
	"encoding/binary"
	"math"
	"slices"
	"time"

	"github.com/moutend/go-wca/pkg/wca"
	"github.com/soockee/go-record"
)

// InTuneCents is how far off a note may be and still count as in tune.
const InTuneCents = 5

// Reading is the note being played. Freq is 0 if there is none.
type Reading struct {
	Freq   float64 `json:"freq"`
	Note   string  `json:"note"`
	Octave int     `json:"octave"`
	Cents  float64 `json:"cents"` // -50 (flat) to +50 (sharp)
}

// ListenWASAPI reports readings from a Windows recording device until ctx is
// cancelled.
func ListenWASAPI(ctx context.Context, device string, onReading func(Reading)) error {
	stream := record.NewAudioStream()
	audioErr := make(chan error, 1)
	go func() { audioErr <- record.Capture(stream, device, 0, ctx) }()
	readNotes(stream, onReading)
	return <-audioErr
}

// ListenASIO is like ListenWASAPI, but also plays the instrument on the outputs
// of the ASIO driver. A bufferFrames of 0 keeps the driver's own setting.
func ListenASIO(ctx context.Context, driver string, bufferFrames int, onReading func(Reading)) error {
	stream := record.NewAudioStream()
	audioErr := make(chan error, 1)
	go func() { audioErr <- record.PassthroughASIO(driver, bufferFrames, stream, ctx) }()
	readNotes(stream, onReading)
	return <-audioErr
}

// readNotes reports 20 readings per second until the stream closes, which it
// does when the audio side ends.
func readNotes(stream *record.AudioStream, onReading func(Reading)) {
	select {
	case <-stream.Ready():
	case <-stream.Done():
		return
	}
	format := stream.Format()
	rate := float64(format.NSamplesPerSec)

	// Each update replaces the older half of the window.
	window := make([]float64, int(rate*windowSeconds))
	hop := window[len(window)/2:]
	data := make([]byte, len(hop)*int(format.NBlockAlign))
	var recent []float64

	for {
		for !stream.Read(data) {
			select {
			case <-stream.Done():
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
		copy(window, hop)
		toMono(hop, data, format)

		freq := detectPitch(window, rate)
		if freq == 0 {
			recent = recent[:0]
			onReading(Reading{})
			continue
		}
		// The median of the last readings hides single misreadings.
		recent = append(recent, freq)
		recent = recent[max(0, len(recent)-5):]
		sorted := slices.Sorted(slices.Values(recent))
		freq = sorted[len(sorted)/2]
		note, octave, cents := nearestNote(freq)
		onReading(Reading{Freq: freq, Note: note, Octave: octave, Cents: cents})
	}
}

// toMono adds up the channels of 32-bit audio: integers from ASIO, floats from
// the Windows mixer.
func toMono(dst []float64, data []byte, format wca.WAVEFORMATEX) {
	isInt := format.WFormatTag == 1 // WAVE_FORMAT_PCM
	for i := range dst {
		dst[i] = 0
		for range format.NChannels {
			bits := binary.LittleEndian.Uint32(data)
			data = data[4:]
			if isInt {
				dst[i] += float64(int32(bits)) / (1 << 31)
			} else {
				dst[i] += float64(math.Float32frombits(bits))
			}
		}
	}
}
