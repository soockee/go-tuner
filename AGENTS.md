# Agent instructions

## Project

`go-tuner` is a Windows audio tuner application that consumes the separately versioned `github.com/soockee/go-record` library. Keep the library boundary intact unless the issue explicitly changes it.

## Toolchain and validation

- Use Go 1.27.3. The `go.mod` toolchain directive and GitHub Actions workflow pin this version.
- Run `gofmt -w` on changed Go files.
- Run `go vet ./...`, `go test -shuffle=on -count=1 ./...`, and `go build ./...` before proposing a change.
- CI cannot verify behavior against a user's physical audio device. State clearly when device-level validation was unavailable; do not claim it passed based only on compilation.

## Agent task boundaries

- Work only on the issue's stated behavior and acceptance criteria.
- Keep device selection, sample rate, signal processing, and shutdown behavior within the requested scope. Do not add assumptions about a specific machine's audio devices.
- For changes that also require `go-record`, document the library API contract and expected release version/order. Do not edit or commit the other repository from this task unless the issue explicitly requests a coordinated change.
- Iterate against failing checks at most three focused repair rounds. If the same check still fails, stop, report the evidence, and leave a reviewable draft rather than weakening or deleting the check.
- Do not publish a release, merge a pull request, or deploy software. Prepare reviewable changes and report any required release steps.
