# go-tuner

## Overview
`go-tuner` is a Go-based audio tuner application that listens to an instrument and shows the note being played in the terminal, and how far it is out of tune. It detects the pitch with the YIN algorithm.

## Features
- Note, octave, cents and frequency, updated 20 times per second
- Range from 28 Hz to 1400 Hz, which covers bass and guitar
- Capture using WASAPI, or ASIO to hear the instrument while tuning
- Signal handling for graceful shutdown

## Requirements
- Go 1.27.3 (the module declares Go 1.27.0 and pins the Go 1.27.3 toolchain)
- A compatible audio input device

## Installation
1. Clone the repository:
    ```sh
    git clone https://github.com/yourusername/go-tuner.git
    cd go-tuner
    ```

2. Install dependencies:
    ```sh
    go mod tidy
    ```

## Usage

Play one string at a time. The display shows flat or sharp and turns green within 5 cents of the note (A4 = 440 Hz).

### Terminal

```sh
go run .            # listen only
go run . -asio 32   # also hear the instrument on the headphones
go run . -list      # show the available devices and ASIO drivers
```

Choose another input with `-device "name"`, or with `-asio 32 -driver "name"`. Stop with Ctrl+C.

### Desktop app

```sh
go run -tags desktop,production ./desktop
```

Choose the input at the bottom of the window. *Hear yourself* plays the instrument on an interface with an ASIO driver, with the buffer size set in the driver's control panel. It uses the inputs of that same interface. The app remembers both choices.

The window uses [Wails](https://wails.io) and needs the WebView2 Runtime, which is part of Windows 11.

## Releases

Every pull request builds both programs and keeps them as a workflow artifact. Pushing a version tag also publishes them as a GitHub release:

```sh
git tag v0.1.0
git push origin v0.1.0
```

To build them locally:

```sh
go build -trimpath -ldflags "-s -w" -o dist/go-tuner.exe .
go build -trimpath -tags desktop,production -ldflags "-s -w -H windowsgui" -o dist/go-tuner-desktop.exe ./desktop
```

The app icon is `desktop/icon.png`. After changing it, run this in `desktop`:

```sh
go run github.com/tc-hib/go-winres@latest make --in winres.json --arch amd64 --out rsrc
```

Both run on Windows only, because `go-record` uses WASAPI and ASIO.

## License
This project is licensed under the MIT License.
