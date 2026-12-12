# Installation

## Build on a disconnected machine

Bring a reviewed copy of the source tree and a trusted, supported Go toolchain
for the target OS and architecture. Verify the source and tools using your
usual trusted channel before transferring them. The CLI has no third-party Go
modules. Python and MkDocs are only used to render the documentation site.

From the repository root on macOS or Linux:

```sh
make test
make build
./build/bin/aegis.exe --help
```

The Makefile uses the installed toolchain, disables the Go module proxy and
ignores surrounding Go workspaces. It checks imports before running tests and
building. The output name is `aegis.exe` on every platform when using Make.

### Build with Go alone

On macOS or Linux:

```sh
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off CGO_ENABLED=0
go test ./...
go vet ./...
go build -trimpath -o ./aegis ./cmd/aegis
./aegis --help
```

On Windows with PowerShell:

```powershell
$env:GOPROXY = "off"
$env:GOTOOLCHAIN = "local"
$env:GOWORK = "off"
$env:CGO_ENABLED = "0"
go test ./...
go vet ./...
go build -trimpath -o aegis.exe ./cmd/aegis
.\aegis.exe --help
```

Move the executable to a directory on your PATH if you want to invoke it as
`aegis` from other directories. Keep the `docs` folder for offline reference.

## Download on a connected machine

The following channels require network access during installation. Check
the version and provenance of the artifact before transferring it to another
machine. Use version 3.0.0 or later for offline-only generation.

- [Release archives](https://github.com/lucasloureiror/AegisPass/releases)
- Homebrew on macOS and Linux: `brew install lucasloureiror/tools/aegis`
- Go: `go install github.com/lucasloureiror/AegisPass/v3/cmd/aegis@v3.0.0`

Run `aegis --help` to check the installed version. Version 3.0.0 shows a default
length of 24 and supports `--entropy`. Older releases can have different
defaults and options.
