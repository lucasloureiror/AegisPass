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
package generator

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestAlphabet(t *testing.T) {
	if len(alphabet) != 82 || len(digits) != 10 || len(symbols) != 20 {
		t.Fatal("unexpected alphabet size")
	}
	for i, c := range []byte(alphabet) {
		if c < '!' || c > '~' || strings.IndexByte(alphabet, c) != i {
			t.Fatalf("invalid or duplicate character %q", c)
		}
	}
}

func TestModes(t *testing.T) {
	for _, length := range []int{MinLength, DefaultLength, MaxLength} {
		for _, mode := range []Mode{Random, Standard, Numeric} {
			password := make([]byte, length)
			if err := Generate(password, mode); err != nil {
				t.Fatal(err)
			}
			for _, c := range password {
				if strings.IndexByte(alphabet, c) < 0 || mode == Numeric && (c < '0' || c > '9') {
					t.Fatal("character outside allowed alphabet")
				}
			}
			if mode == Standard && (!bytes.ContainsAny(password, digits) ||
				!bytes.ContainsAny(password, upper) || !bytes.ContainsAny(password, symbols)) {
				t.Fatal("missing a required category")
			}
		}
	}
}

func TestStandardPolicy(t *testing.T) {
	for _, invalid := range []string{"Abc?", "a1b?", "A1bc"} {
		if meetsStandard([]byte(invalid)) {
			t.Fatal("accepted candidate missing a required category")
		}
	}
	for _, symbol := range []byte(symbols) {
		if !meetsStandard([]byte{'A', '1', 'A', symbol}) {
			t.Fatalf("rejected valid symbol %q", symbol)
		}
	}
}

func TestStandardResamplesWholeCandidate(t *testing.T) {
	// First candidate is all digits. The next uses the last symbol in the alphabet.
	source := bytes.NewReader([]byte{1, 2, 3, 4, 36, 0, 81, 10})
	dst := make([]byte, 4)
	if err := generate(dst, Standard, source); err != nil || string(dst) != "A0?a" {
		t.Fatal("did not return the complete second candidate", err)
	}
}

func TestRepeatedIndicesAndLeadingZeros(t *testing.T) {
	dst := make([]byte, 4)
	for _, mode := range []Mode{Random, Numeric} {
		if err := generate(dst, mode, bytes.NewReader([]byte{0, 0, 0, 9})); err != nil || string(dst) != "0009" {
			t.Fatal("repeated indices and leading zeros must be preserved", err)
		}
	}
}

func TestPartialFailureWipesBuffer(t *testing.T) {
	dst := bytes.Repeat([]byte{1}, 4)
	err := generate(dst, Random, bytes.NewReader([]byte{1, 2}))
	if !errors.Is(err, io.EOF) || !bytes.Equal(dst, make([]byte, 4)) {
		t.Fatal("expected failure and a cleared buffer")
	}
}

func TestInvalidParameters(t *testing.T) {
	for _, length := range []int{0, MinLength - 1, MaxLength + 1} {
		if Generate(make([]byte, length), Standard) == nil {
			t.Fatal("accepted invalid password length")
		}
	}
	if Generate(make([]byte, DefaultLength), Mode(-1)) == nil {
		t.Fatal("accepted invalid mode")
	}
}
