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

import "math"

// Entropy reports log2 of the number of possible passwords for a validated request.
func Entropy(length int, mode Mode) float64 {
	n := float64(length)
	if mode == Numeric {
		return n * math.Log2(float64(len(digits)))
	}
	size := float64(len(alphabet))
	bits := n * math.Log2(size)
	if mode != Standard {
		return bits
	}

	// Inclusion-exclusion gives the fraction containing all three required classes.
	missing := func(excluded int) float64 {
		return math.Pow(1-float64(excluded)/size, n)
	}
	d, u, s := len(digits), len(upper), len(symbols)
	fraction := 1 - missing(d) - missing(u) - missing(s) +
		missing(d+u) + missing(d+s) + missing(u+s) - missing(d+u+s)
	return bits + math.Log2(fraction)
}
