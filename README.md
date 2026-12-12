# AegisPass

[![Go Reference](https://pkg.go.dev/badge/github.com/lucasloureiror/AegisPass/v3/cmd/aegis.svg)](https://pkg.go.dev/github.com/lucasloureiror/AegisPass/v3/cmd/aegis)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/lucasloureiror/AegisPass?style=flat-square)
[![Go Report Card](https://goreportcard.com/badge/github.com/lucasloureiror/AegisPass)](https://goreportcard.com/report/github.com/lucasloureiror/AegisPass)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/lucasloureiror/AegisPass)
![GitHub](https://img.shields.io/github/license/lucasloureiror/AegisPass)

<p align="center">
  <img src="docs/static/normal.gif" />
</p>

AegisPass generates passwords locally on Linux, macOS and Windows. It uses
Go's `crypto/rand` and the operating system's secure random source. The CLI
has no network mode, telemetry, third-party Go modules or service credentials.

## Quick start

Install the v3 release with Go on a connected machine:

```sh
go install github.com/lucasloureiror/AegisPass/v3/cmd/aegis@v3.0.1
```

For an isolated machine, follow the [offline build steps](#build-and-test-offline).

```sh
aegis                       # 24 characters, about 152.58 bits
aegis --standard 32         # include an uppercase letter, a digit and a symbol
aegis --bulk 3 24           # one password per line
aegis --numeric 8           # digits only, for a constrained PIN field
aegis 30 --entropy          # report theoretical entropy on stderr
aegis --help
```

Options can go before or after the length (4–128). During generation, stdout
contains only passwords. Treat the output as sensitive and check the exit
status before using it. A terminal, a log collector or a receiving program
can retain a copy.

## Build and test offline

With this source tree, Make and a supported Go toolchain already installed:

```sh
make test
make build
./build/bin/aegis.exe --help
```

The Makefile disables Go module and toolchain downloads. Both targets run
`make check-offline` to check the dependency graph for network packages and
third-party code. See [installation](docs/install.md) for a Go-only build.

## Upgrading from v2.1

Remove `--online` and `--credits` from scripts. They now fail with exit code 2.
The default length changed from 15 to 24. Use an explicit length when a
receiving system has a limit. See [CLI usage and migration](docs/usage.md).

## Documentation

Read the [security model](docs/why.md), [FAQ](docs/faq.md) and
[usage guide](docs/usage.md) directly from this checkout, or visit the
[documentation site](https://aegis.loureiro.tech). The Markdown files describe
the code in this revision. Older releases may behave differently.

With the documentation tools from [requirements.txt](requirements.txt)
installed, run `mkdocs build --strict` for the hosted site. For a manual that
opens directly from disk, run:

```sh
mkdocs build --strict -f mkdocs.offline.yml -d dist/manual
```

Copy the entire `dist/manual` folder to the offline machine and open
`index.html`. Rendering the manual is independent of the Go build.

## License

[Apache License 2.0](LICENSE)
