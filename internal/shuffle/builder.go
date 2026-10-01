/*
Copyright 2024 lucasloureiror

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
package shuffle

// This function builds a password with CSPRNG using the original charset and the length of the password.
// It returns a []byte instead of a string so the caller can wipe it after use.
func Build(arr []byte, length int) []byte {
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		j := randomInt(len(arr))
		result[i] = arr[j]
	}

	return result
}
