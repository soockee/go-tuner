// Command go-tuner is an instrument tuner for the terminal.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"os"
	"os/signal"
	"strings"

	"github.com/soockee/go-record"
	"github.com/soockee/go-tuner/internal/tuner"
)

const meterSide = 20 // characters left and right of the center

func main() {
	list := flag.Bool("list", false, "list the available devices and ASIO drivers")
	device := flag.String("device", "Analogue 1 + 2 (Focusrite USB Audio)", "recording device to listen to")
	asioFrames := flag.Int("asio", 0, "also play the instrument on the headphones, with this ASIO buffer size such as 32")
	driver := flag.String("driver", "Focusrite USB ASIO", "ASIO driver to use with -asio")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	show := func(r tuner.Reading) { fmt.Print("\r" + render(r) + "\x1b[K") }
	var err error
	switch {
	case *list:
		err = printDevices()
	case *asioFrames != 0:
		err = tuner.ListenASIO(ctx, *driver, *asioFrames, show)
	default:
		err = tuner.ListenWASAPI(ctx, *device, show)
	}
	fmt.Println()
	if err != nil {
		slog.Error("Tuner stopped, use -list to see the available devices", slog.Any("error", err))
		os.Exit(1)
	}
}

func printDevices() error {
	devices, err := record.CaptureDevices()
	if err != nil {
		return err
	}
	drivers, err := record.ASIODrivers()
	if err != nil {
		return err
	}
	fmt.Printf("Recording devices (-device):\n  %s\n\nASIO drivers (-driver, with -asio):\n  %s\n",
		strings.Join(devices, "\n  "), strings.Join(drivers, "\n  "))
	return nil
}

// render draws one line: note, needle between flat and sharp, cents, frequency.
func render(r tuner.Reading) string {
	meter := []rune(strings.Repeat("-", meterSide) + "|" + strings.Repeat("-", meterSide))
	if r.Freq == 0 {
		return fmt.Sprintf("  %-4s flat %s sharp   play a note", "--", string(meter))
	}
	meter[meterSide+int(math.Round(r.Cents*meterSide/50))] = '●'

	color, hint := "\x1b[33m", "tune up" // yellow
	switch {
	case math.Abs(r.Cents) <= tuner.InTuneCents:
		color, hint = "\x1b[32m", "in tune" // green
	case r.Cents > 0:
		hint = "tune down"
	}
	return fmt.Sprintf("  %s%-4s\x1b[0m flat %s%s\x1b[0m sharp  %+3.0f cents  %7.2f Hz  %s",
		color, fmt.Sprint(r.Note, r.Octave), color, string(meter), r.Cents, r.Freq, hint)
}
