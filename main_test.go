package main

import (
	"strings"
	"testing"

	"github.com/soockee/go-tuner/internal/tuner"
)

func TestRender(t *testing.T) {
	for cents, want := range map[float64]string{-50: "tune up", -5: "in tune", 0: "in tune", 5: "in tune", 50: "tune down"} {
		// At 50 cents the needle sits at the very end of the meter.
		if got := render(tuner.Reading{Freq: 440, Note: "A", Octave: 4, Cents: cents}); !strings.Contains(got, want) {
			t.Errorf("%v cents: got %q, want %q", cents, got, want)
		}
	}
	if got := render(tuner.Reading{}); !strings.Contains(got, "play a note") {
		t.Errorf("no note: got %q", got)
	}
}
