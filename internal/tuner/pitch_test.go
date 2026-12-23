package tuner

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/moutend/go-wca/pkg/wca"
)

const testRate = 48000.0

func signalOf(f func(t float64) float64) []float64 {
	s := make([]float64, int(testRate*windowSeconds))
	for i := range s {
		s[i] = f(float64(i) / testRate)
	}
	return s
}

func TestDetectPitch(t *testing.T) {
	// Bass B0, E1, A1, D2, G2, guitar E2 to E4, and the top of the range.
	for _, want := range []float64{30.87, 41.20, 55.00, 73.42, 98.00, 82.41, 110, 146.83, 196, 246.94, 329.63, 1318.51} {
		// Like a plucked string: the overtone is louder than the fundamental.
		got := detectPitch(signalOf(func(t float64) float64 {
			w := 2 * math.Pi * want * t
			return 0.05*math.Sin(w) + 0.1*math.Sin(2*w+1) + 0.04*math.Sin(3*w+2)
		}), testRate)
		if got == 0 || math.Abs(1200*math.Log2(got/want)) > 2 {
			t.Errorf("got %.2f Hz, want %.2f Hz within 2 cents", got, want)
		}
	}
}

func TestDetectPitchIgnoresSilenceAndNoise(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for name, s := range map[string][]float64{
		"silence":    signalOf(func(float64) float64 { return 0 }),
		"faint hum":  signalOf(func(t float64) float64 { return 0.001 * math.Sin(2*math.Pi*50*t) }),
		"loud noise": signalOf(func(float64) float64 { return r.Float64() - 0.5 }),
	} {
		if got := detectPitch(s, testRate); got != 0 {
			t.Errorf("%s: got %.2f Hz, want no note", name, got)
		}
	}
}

func TestNearestNote(t *testing.T) {
	for _, c := range []struct {
		freq   float64
		name   string
		octave int
		cents  float64
	}{
		{440, "A", 4, 0},
		{41.20, "E", 1, 0},
		{43.65, "F", 1, 0},
		{30.87, "B", 0, 0},
		{261.63, "C", 4, 0},
		{440 * math.Pow(2, 0.2/12), "A", 4, 20},
		{440 * math.Pow(2, -0.3/12), "A", 4, -30},
	} {
		name, octave, cents := nearestNote(c.freq)
		if name != c.name || octave != c.octave || math.Abs(cents-c.cents) > 0.5 {
			t.Errorf("%.2f Hz: got %s%d %+.1f, want %s%d %+.1f", c.freq, name, octave, cents, c.name, c.octave, c.cents)
		}
	}
}

func TestToMono(t *testing.T) {
	dst := make([]float64, 1)
	pcm := binary.LittleEndian.AppendUint32(nil, 1<<30)
	toMono(dst, pcm, wca.WAVEFORMATEX{WFormatTag: 1, NChannels: 1})
	if dst[0] != 0.5 {
		t.Errorf("PCM: got %v, want 0.5", dst[0])
	}
	float := binary.LittleEndian.AppendUint32(nil, math.Float32bits(0.25))
	float = binary.LittleEndian.AppendUint32(float, math.Float32bits(0.5))
	toMono(dst, float, wca.WAVEFORMATEX{WFormatTag: 0xfffe, NChannels: 2})
	if dst[0] != 0.75 {
		t.Errorf("stereo float: got %v, want 0.75", dst[0])
	}
}

func BenchmarkDetectPitch(b *testing.B) {
	s := signalOf(func(t float64) float64 { return 0.1 * math.Sin(2*math.Pi*41.2*t) })
	for b.Loop() {
		detectPitch(s, testRate)
	}
}
