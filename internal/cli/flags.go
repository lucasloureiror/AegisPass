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
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/lucasloureiror/AegisPass/v3/internal/generator"
)

const maxBulk = 10

type options struct {
	length  int
	count   int
	mode    generator.Mode
	entropy bool
}

func parse(args []string, stdout io.Writer) (options, error) {
	var opts options
	flags := flag.NewFlagSet("aegis", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	numeric := flags.Bool("numeric", false, "Use digits only")
	standard := flags.Bool("standard", false, "Require an uppercase letter, a digit and a symbol")
	flags.BoolVar(&opts.entropy, "entropy", false, "Report theoretical bits per password on stderr")
	flags.IntVar(&opts.count, "bulk", 1, fmt.Sprintf("Generate 1 to %d passwords", maxBulk))
	length, err := parseLength(flags, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(stdout)
			fmt.Fprintf(stdout, "AegisPass v3.0.1 — offline password generator\nUsage: aegis [options] [length] [options]\nLength: %d to %d (default %d)\n\n", generator.MinLength, generator.MaxLength, generator.DefaultLength)
			flags.PrintDefaults()
			fmt.Fprintln(stdout, "  --help, -h\n    \tShow this help")
		}
		return opts, err
	}
	opts.length = length
	if opts.count < 1 || opts.count > maxBulk {
		return opts, fmt.Errorf("--bulk must be between 1 and %d", maxBulk)
	}
	switch {
	case *numeric && *standard:
		return opts, errors.New("--numeric and --standard cannot be used together")
	case *numeric:
		opts.mode = generator.Numeric
	case *standard:
		opts.mode = generator.Standard
	}
	return opts, nil
}

// FlagSet stops at the first positional argument. Parse the remaining options
// with the same set so values such as the count in --bulk 2 stay with their flag.
func parseLength(flags *flag.FlagSet, args []string) (int, error) {
	if err := flags.Parse(args); err != nil {
		return 0, err
	}
	if flags.NArg() == 0 {
		return generator.DefaultLength, nil
	}
	length, err := strconv.Atoi(flags.Arg(0))
	if err != nil || length < generator.MinLength || length > generator.MaxLength {
		return 0, fmt.Errorf("length must be an integer between %d and %d", generator.MinLength, generator.MaxLength)
	}
	if flags.NArg() == 1 {
		return length, nil
	}
	// Parse consumes an explicit "--" separator. Never resume parsing after it.
	pos := len(args) - flags.NArg()
	if pos > 0 && args[pos-1] == "--" {
		return 0, errors.New("expected only one length after --")
	}
	if err := flags.Parse(flags.Args()[1:]); err != nil {
		return 0, err
	}
	if flags.NArg() != 0 {
		return 0, errors.New("expected at most one password length")
	}
	return length, nil
}
