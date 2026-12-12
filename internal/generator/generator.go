/*
Copyright 2026 lucasloureiror

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package generator samples passwords from the operating system's secure random source.
package generator

import (
	"crypto/rand"
	"errors"
	"io"
	"math/big"
	"strings"

	"github.com/lucasloureiror/AegisPass/v3/internal/secure"
)

const (
	MinLength     = 4
	MaxLength     = 128
	DefaultLength = 24

	digits   = "0123456789"
	lower    = "abcdefghijklmnopqrstuvwxyz"
	upper    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	symbols  = "!@#$%&*-_)(+={}[]<>?"
	alphabet = digits + lower + upper + symbols
)

type Mode int

const (
	Random Mode = iota
	Numeric
	Standard
)

// Generate fills dst with one password. The caller must wipe dst after use.
func Generate(dst []byte, mode Mode) error {
	return generate(dst, mode, rand.Reader)
}

func generate(dst []byte, mode Mode, source io.Reader) error {
	if len(dst) < MinLength || len(dst) > MaxLength {
		return errors.New("invalid password length")
	}
	chars := alphabet
	switch mode {
	case Numeric:
		chars = digits
	case Random, Standard:
	default:
		return errors.New("unknown password mode")
	}

	limit := big.NewInt(int64(len(chars)))
	for {
		for i := range dst {
			index, err := rand.Int(source, limit)
			if err != nil {
				secure.Wipe(dst)
				return err
			}
			dst[i] = chars[index.Int64()]
		}
		// Reject the whole candidate to keep all policy-compliant strings equiprobable.
		if mode != Standard || meetsStandard(dst) {
			return nil
		}
		secure.Wipe(dst)
	}
}

func meetsStandard(password []byte) bool {
	var hasDigit, hasUpper, hasSymbol bool
	for _, c := range password {
		switch {
		case strings.IndexByte(digits, c) >= 0:
			hasDigit = true
		case strings.IndexByte(upper, c) >= 0:
			hasUpper = true
		case strings.IndexByte(symbols, c) >= 0:
			hasSymbol = true
		}
	}
	return hasDigit && hasUpper && hasSymbol
}
