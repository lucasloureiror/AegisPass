# Home
[![Go Reference](https://pkg.go.dev/badge/github.com/lucasloureiror/AegisPass/v3/cmd/aegis.svg)](https://pkg.go.dev/github.com/lucasloureiror/AegisPass/v3/cmd/aegis)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/lucasloureiror/AegisPass?style=flat-square)
[![Go Report Card](https://goreportcard.com/badge/github.com/lucasloureiror/AegisPass)](https://goreportcard.com/report/github.com/lucasloureiror/AegisPass)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/lucasloureiror/AegisPass)
![GitHub](https://img.shields.io/github/license/lucasloureiror/AegisPass)

![AegisGif](static/normal.gif)

AegisPass is a command-line password generator for Linux, macOS and Windows.
Once the executable is on your machine, you can disconnect the network and
use every feature. AegisPass uses only the Go standard library.

The default is 24 random characters drawn from 82 letters, digits and symbols.
That gives about **152.58 bits** of theoretical entropy. The password appears
on your terminal, where it may remain in scrollback.

See the [usage guide](usage.md) for examples and the
[security model](why.md) for how AegisPass generates passwords.

AegisPass is available under the Apache License 2.0. The
[source repository](https://github.com/lucasloureiror/AegisPass) includes
this manual in the `docs` directory.
