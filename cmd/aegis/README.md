# AegisPass

[![Go Reference](https://pkg.go.dev/badge/github.com/lucasloureiror/AegisPass/v3/cmd/aegis.svg)](https://pkg.go.dev/github.com/lucasloureiror/AegisPass/v3/cmd/aegis)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/lucasloureiror/AegisPass?style=flat-square)
[![Go Report Card](https://goreportcard.com/badge/github.com/lucasloureiror/AegisPass)](https://goreportcard.com/report/github.com/lucasloureiror/AegisPass)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/lucasloureiror/AegisPass)
![GitHub](https://img.shields.io/github/license/lucasloureiror/AegisPass)

AegisPass is an offline password generator written in Go. It draws each
character with `crypto/rand.Int` using the operating system's secure random
source. The default password has 24 characters from an 82-character alphabet.

```sh
aegis
aegis --standard 32
aegis --entropy --bulk 3 24
aegis --help
```

Use `--numeric` for a digits-only field. During generation only passwords go
to stdout. Diagnostics and entropy estimates go to stderr. Always check the
exit status before accepting the output.

See the [usage guide](https://aegis.loureiro.tech/usage/) and
[security model](https://aegis.loureiro.tech/why/).
