package tuner

import "math"

const (
	// 28 Hz is below the low B of a 5-string bass, 1400 Hz is above the 24th
	// fret of a guitar's high E string.
	minPitch = 28.0
	maxPitch = 1400.0

	minLevel      = 0.002 // RMS, about -54 dBFS: anything quieter is not a note
	yinThreshold  = 0.15  // highest aperiodicity that still counts as a note
	windowSeconds = 0.1
)

// detectPitch returns the fundamental frequency in Hz, or 0 if no note is
// playing. It uses the YIN algorithm, which compares the signal with a delayed
// copy of itself, so loud overtones do not mislead it.
func detectPitch(samples []float64, sampleRate float64) float64 {
	maxTau := int(sampleRate / minPitch)
	minTau := int(sampleRate / maxPitch)
	window := len(samples) - maxTau
	if window <= 0 {
		return 0
	}

	var energy float64
	for _, v := range samples {
		energy += v * v
	}
	if math.Sqrt(energy/float64(len(samples))) < minLevel {
		return 0
	}

	// Difference to the copy delayed by tau, relative to the mean so far.
	diff := make([]float64, maxTau+1)
	diff[0] = 1
	var total float64
	for tau := 1; tau <= maxTau; tau++ {
		var sum float64
		for i := range window {
			d := samples[i] - samples[i+tau]
			sum += d * d
		}
		total += sum
		diff[tau] = 1
		if total > 0 {
			diff[tau] = sum * float64(tau) / total
		}
	}

	// The first dip below the threshold is the period; go to its bottom.
	for tau := minTau; tau < maxTau; tau++ {
		if diff[tau] >= yinThreshold {
			continue
		}
		for tau+1 < maxTau && diff[tau+1] < diff[tau] {
			tau++
		}
		// Fit a parabola to find the period between two samples.
		a, b, c := diff[tau-1], diff[tau], diff[tau+1]
		period := float64(tau)
		if curve := a - 2*b + c; curve > 0 {
			period += (a - c) / (2 * curve)
		}
		return sampleRate / period
	}
	return 0
}

var noteNames = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// nearestNote returns the closest note at A4 = 440 Hz and how far off the
// frequency is in cents, from -50 (flat) to +50 (sharp).
func nearestNote(freq float64) (name string, octave int, cents float64) {
	midi := 69 + 12*math.Log2(freq/440)
	nearest := math.Round(midi)
	n := int(nearest)
	return noteNames[n%12], n/12 - 1, (midi - nearest) * 100
}
