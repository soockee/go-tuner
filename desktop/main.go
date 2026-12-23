// Command desktop is an instrument tuner in a window.
package main

import (
	"context"
	"embed"
	"log/slog"
	"os"
	"sync"

	"github.com/soockee/go-record"
	"github.com/soockee/go-tuner/internal/tuner"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed index.html
var assets embed.FS

// Sources are the inputs the user can choose from.
type Sources struct {
	Devices []string `json:"devices"` // listen only
	Drivers []string `json:"drivers"` // ASIO, also plays the instrument
}

// App holds the methods the page can call.
type App struct {
	ctx  context.Context
	mu   sync.Mutex
	stop func() // ends the current source and waits until it let go of the device
}

func main() {
	app := &App{stop: func() {}}
	err := wails.Run(&options.App{
		Title:            "Tuner",
		Width:            860,
		Height:           560,
		MinWidth:         480,
		MinHeight:        360,
		BackgroundColour: options.NewRGB(8, 9, 10), // as the page, so it does not flash white
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		OnShutdown: func(context.Context) {
			app.mu.Lock()
			defer app.mu.Unlock()
			app.stop()
		},
		Bind: []any{app},
	})
	if err != nil {
		slog.Error("Window could not be opened", slog.Any("error", err))
		os.Exit(1)
	}
}

// GetSources lists the inputs that are available now.
func (a *App) GetSources() (Sources, error) {
	devices, err := record.CaptureDevices()
	if err != nil {
		return Sources{}, err
	}
	drivers, err := record.ASIODrivers()
	return Sources{Devices: devices, Drivers: drivers}, err
}

// Listen switches to another input. Readings and errors reach the page as events.
func (a *App) Listen(name string, asio bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stop()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	a.stop = func() { cancel(); <-done }
	go func() {
		defer close(done)
		show := func(r tuner.Reading) { runtime.EventsEmit(a.ctx, "reading", r) }
		var err error
		if asio {
			err = tuner.ListenASIO(ctx, name, 0, show)
		} else {
			err = tuner.ListenWASAPI(ctx, name, show)
		}
		if err != nil {
			runtime.EventsEmit(a.ctx, "audio-error", err.Error())
		}
	}()
}
