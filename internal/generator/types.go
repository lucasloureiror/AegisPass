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
package generator

import (
	"fmt"
	"os"

	"github.com/lucasloureiror/AegisPass/internal/cli"
)

type PasswordGeneratorStrategy interface {
	generate(*cli.Input) ([]byte, int, error) //Passing the model for a password ande slice of strings with api generated numbers.
}

type passwordGenerator struct {
	mode      PasswordGeneratorStrategy
	data      cli.Input
	generated [][]byte
	credits   int
}

func (pwd *passwordGenerator) print() {
	if pwd.data.Flags.PrintCredits {
		fmt.Println("API credits remaining:", fmt.Sprint(pwd.credits))
	}
	// Write the bytes directly instead of going through fmt, which would copy them into its own buffer.
	for _, password := range pwd.generated {
		os.Stdout.Write(password)
		os.Stdout.Write([]byte{'\n'})
	}
}
