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
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/lucasloureiror/AegisPass/v3/internal/generator"
	"github.com/lucasloureiror/AegisPass/v3/internal/secure"
)

// Run returns a process exit code after all password buffers have been wiped.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := parse(args, stdout)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "Error:", err)
		return 2
	}

	bits := generator.Entropy(opts.length, opts.mode)
	if opts.entropy {
		fmt.Fprintf(stderr, "Theoretical entropy: %.2f bits per password\n", bits)
	}
	if bits < 64 {
		fmt.Fprintln(stderr, "Warning: fewer than 64 bits of entropy. Use a longer password when possible.")
	}

	for i := 0; i < opts.count; i++ {
		if err := writePassword(stdout, opts); err != nil {
			fmt.Fprintln(stderr, "Error:", err)
			return 1
		}
	}
	return 0
}

func writePassword(out io.Writer, opts options) error {
	line := make([]byte, opts.length+1)
	defer secure.Wipe(line)
	if err := generator.Generate(line[:opts.length], opts.mode); err != nil {
		return fmt.Errorf("cannot generate password: %w", err)
	}
	line[opts.length] = '\n'
	n, err := out.Write(line)
	if err != nil {
		return fmt.Errorf("cannot write password: %w", err)
	}
	if n != len(line) {
		return io.ErrShortWrite
	}
	return nil
}
