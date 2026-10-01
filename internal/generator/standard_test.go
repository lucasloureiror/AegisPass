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
	"testing"

	"github.com/lucasloureiror/AegisPass/internal/charsets"
	"github.com/lucasloureiror/AegisPass/internal/cli"
)

func TestGenerateStandardPassHasRequirements(t *testing.T) {
	pwd := cli.Input{
		Size: 10,
	}

	charsets.Create(&pwd)
	password, _, _ := standard{}.generate(&pwd)

	if len(password) != pwd.Size {
		t.Errorf("GeneratePass received %d, but returned pass with size %d", pwd.Size, len(password))
	}
	if !bytes.ContainsAny(password, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		t.Errorf("password %q has no upper case letter", password)
	}
	if !bytes.ContainsAny(password, "!@#$%&*-_") {
		t.Errorf("password %q has no special character", password)
	}
	if !bytes.ContainsAny(password, "0123456789") {
		t.Errorf("password %q has no digit", password)
	}
}
