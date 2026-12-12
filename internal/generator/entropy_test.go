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
	"math"
	"testing"
)

func TestEntropy(t *testing.T) {
	// At length four the extra character is lowercase (24 orders) or repeats
	// one required class (12 orders for each choice of repeated class).
	const validFour = 26 * 10 * 20 * (24*26 + 12*(26+10+20))
	for _, tc := range []struct {
		mode   Mode
		length int
		want   float64
	}{
		{Standard, 4, math.Log2(validFour)},
		{Random, 24, 24 * math.Log2(82)},
		{Numeric, 6, math.Log2(1e6)},
	} {
		if got := Entropy(tc.length, tc.mode); !(math.Abs(got-tc.want) < 1e-10) {
			t.Errorf("got %f bits, want %f", got, tc.want)
		}
	}
	for length := MinLength; length <= MaxLength; length++ {
		if bits := Entropy(length, Standard); !(bits > 0 && bits <= Entropy(length, Random)) {
			t.Errorf("invalid standard entropy at length %d", length)
		}
	}
}
