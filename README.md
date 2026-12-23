<div align="center">

<img src="desktop/icon.png" alt="" height="96">

# go-tuner

[![CI](https://img.shields.io/github/actions/workflow/status/soockee/go-tuner/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/soockee/go-tuner/actions/workflows/ci.yml)
![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![Windows](https://img.shields.io/badge/Platform-Windows-0078D4?style=flat-square)

A free bass and guitar tuner for Windows, as a desktop app and for the terminal.

[Features](#features) • [Get started](#get-started) • [Hear yourself](#hear-yourself) • [Development](#development)

<img src="docs/desktop.png" alt="The desktop app showing the note A1 in green, in tune, 2 cents flat" width="640">

</div>

## Features

- **Readable from a distance**: a large note and a light bar that shrinks toward the center as you get in tune
- **Accurate on low notes**: covers 28 Hz to 1400 Hz, from the low B of a 5-string bass to the top frets of a guitar
- **Not fooled by overtones**: uses the [YIN](https://en.wikipedia.org/wiki/Pitch_detection_algorithm) pitch detection algorithm
- **Play while you tune**: hear your instrument through an audio interface with an ASIO driver
- **Two small programs**: each is a single `.exe` with nothing to install

## Get started

Download a program from the [latest release](https://github.com/soockee/go-tuner/releases/latest):

| Program | File |
| --- | --- |
| Desktop app | [`go-tuner-desktop.exe`](https://github.com/soockee/go-tuner/releases/latest/download/go-tuner-desktop.exe) |
| Terminal | [`go-tuner.exe`](https://github.com/soockee/go-tuner/releases/latest/download/go-tuner.exe) |

> [!NOTE]
> The files are not signed, so Windows may show a warning the first time you start them. The desktop app needs the WebView2 Runtime, which is part of Windows 11.

Play one string at a time. The display turns green when the note is within 5 cents, relative to A4 = 440 Hz.

### Desktop app

Choose your microphone or audio interface under **Input**. The app remembers your choice.

### Terminal

```
  E1   flat -----------------●--|-------------------- sharp   -6 cents    41.06 Hz  tune up
```

| Option | Description |
| --- | --- |
| `-list` | Show the available devices and ASIO drivers |
| `-device "name"` | Listen to this recording device |
| `-asio 32` | Also play the instrument, with this buffer size in frames |
| `-driver "name"` | Use this ASIO driver together with `-asio` |

The defaults are the names of a Focusrite USB interface. Use `-list` to find yours, and stop with <kbd>Ctrl</kbd>+<kbd>C</kbd>.

## Hear yourself

Both programs can play your instrument on your headphones while you tune. This needs an audio interface with its own ASIO driver, and headphones connected to that interface.

- **Desktop app**: choose the driver under **Hear yourself**
- **Terminal**: add `-asio 32`, or a larger number such as `64` or `128` if you hear clicks

> [!WARNING]
> All inputs of the interface are mixed and played. Turn the volume down first, and do not use this with loopback inputs enabled, because they feed back.

> [!TIP]
> The desktop app uses the buffer size set in the driver's control panel. A smaller buffer means less delay. With `-asio`, the size you choose may also stay in effect for other applications.

## Development

You need [Go 1.27.3](https://go.dev/dl/) on Windows.

```sh
go run . -list                                 # terminal
go run -tags desktop,production ./desktop      # desktop app
go test ./...
```

```text
main.go           terminal program
desktop/          desktop app, built with Wails
internal/tuner/   audio input and pitch detection, used by both
```

Capture and playback come from [go-record](https://github.com/soockee/go-record), which supports Windows only.

<details>
<summary>Change the app icon</summary>

Replace `desktop/icon.png`, then run this in `desktop`:

```sh
go run github.com/tc-hib/go-winres@latest make --in winres.json --arch amd64 --out rsrc
```

</details>

### Release

Every pull request builds both programs and keeps them as a workflow artifact. Pushing a version tag also publishes them as a GitHub release:

```sh
git tag v0.1.0
git push origin v0.1.0
```
