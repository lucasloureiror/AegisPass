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
package secure

import "testing"

func TestWipeBytes(t *testing.T) {
	secret := []byte("hunter2")
	Wipe(secret)
	for i, b := range secret {
		if b != 0 {
			t.Errorf("byte %d was not wiped: %q", i, b)
		}
	}
}

func TestWipeInts(t *testing.T) {
	indexes := []int{4, 8, 15, 16, 23, 42}
	Wipe(indexes)
	for i, n := range indexes {
		if n != 0 {
			t.Errorf("int %d was not wiped: %d", i, n)
		}
	}
}
