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
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
)

func TestInvalidArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--online"}, {"--credits"}, {"--standard", "--online"}, {"--numeric", "--standard"},
		{"--bulk", "0"}, {"--bulk", "11"}, {"--bulk", "bad"}, {"--bulk"},
		{""}, {"abc"}, {"3"}, {"129"}, {"-5"}, {"24", "10"},
		{"30", "--entropy", "10"}, {"30", "--bulk"}, {"30", "--bulk", "0"},
		{"30", "--unknown"}, {"30", "--online"}, {"--numeric", "30", "--standard"},
		{"--", "30", "--entropy"}, {"30", "--", "--entropy"},
		{"99999999999999999999999999"},
	} {
		var out, diag bytes.Buffer
		if code := Run(args, &out, &diag); code != 2 || out.Len() != 0 || diag.Len() == 0 {
			t.Errorf("invalid input %q gave code %d, stdout %d bytes, stderr %d bytes", args, code, out.Len(), diag.Len())
		}
	}
}

func TestOptionOrder(t *testing.T) {
	for _, tc := range []struct {
		before, after []string
	}{
		{[]string{"--entropy", "30"}, []string{"30", "--entropy"}},
		{[]string{"--numeric", "12"}, []string{"12", "--numeric"}},
		{[]string{"--bulk", "2", "--standard", "--entropy", "30"}, []string{"--standard", "30", "--bulk", "2", "--entropy"}},
		{[]string{"--bulk=3", "--numeric", "24"}, []string{"24", "--numeric", "--bulk=3"}},
		{[]string{"--entropy", "30"}, []string{"--entropy", "--", "30"}},
	} {
		want, err := parse(tc.before, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		got, err := parse(tc.after, io.Discard)
		if err != nil || got != want {
			t.Errorf("parse(%q) = %+v, %v, want %+v", tc.after, got, err, want)
		}
	}
}

func TestOutput(t *testing.T) {
	for _, tc := range []struct {
		args          []string
		count, length int
		diagnostic    string
	}{
		{nil, 1, 24, ""},
		{[]string{"30", "--entropy"}, 1, 30, "190.73 bits per password"},
		{[]string{"--bulk", "2", "30", "--entropy"}, 2, 30, "190.73 bits per password"},
		{[]string{"--entropy"}, 1, 24, "152.58 bits per password"},
		{[]string{"--bulk", "10", "--standard", "128"}, 10, 128, ""},
		{[]string{"--numeric", "--entropy", "6"}, 1, 6, "19.93 bits per password"},
		{[]string{"--standard", "4"}, 1, 4, "Warning:"},
	} {
		var out, diag bytes.Buffer
		if code := Run(tc.args, &out, &diag); code != 0 {
			t.Fatalf("unexpected code %d for %q", code, tc.args)
		}
		if !strings.Contains(diag.String(), tc.diagnostic) || (tc.diagnostic == "" && diag.Len() != 0) {
			t.Errorf("unexpected diagnostics for %q", tc.args)
		}
		lines := bytes.Split(out.Bytes(), []byte{'\n'})
		if len(lines) != tc.count+1 || len(lines[tc.count]) != 0 {
			t.Fatal("incorrect number of lines or missing final newline")
		}
		for _, line := range lines[:tc.count] {
			if len(line) != tc.length {
				t.Errorf("incorrect length %d for %q", len(line), tc.args)
			}
			if len(tc.args) > 0 && tc.args[0] == "--numeric" && len(bytes.Trim(line, "0123456789")) != 0 {
				t.Error("numeric output contains non-digits")
			}
		}
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"30", "--help"}} {
		var out, diag bytes.Buffer
		if Run(args, &out, &diag) != 0 || diag.Len() != 0 || !strings.Contains(out.String(), "AegisPass v3.0.1") || !strings.Contains(out.String(), "Usage:") ||
			strings.Contains(out.String(), "online") || strings.Contains(out.String(), "credits") {
			t.Fatal("incorrect help output")
		}
	}
}

type writeFunc func([]byte) (int, error)

func (f writeFunc) Write(p []byte) (int, error) { return f(p) }

func TestWriteFailuresStopBulk(t *testing.T) {
	for _, failure := range []error{nil, errors.New("write failed")} {
		calls := 0
		var diag bytes.Buffer
		writer := writeFunc(func(line []byte) (int, error) {
			calls++
			if calls == 1 {
				return len(line), nil
			}
			return 0, failure // A short write must fail even without an explicit error.
		})
		if code := Run([]string{"--bulk", "3"}, writer, &diag); code != 1 || calls != 2 || diag.Len() == 0 {
			t.Error("output failure did not stop the batch")
		}
	}
}

func FuzzLength(f *testing.F) {
	for _, s := range []string{"", "4", "24", "128", "129", "-1", "--help", "0xff", "99999999999999999999"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		opts, err := parse([]string{"--", s}, io.Discard)
		n, parseErr := strconv.ParseInt(s, 10, 64)
		valid := parseErr == nil && n >= 4 && n <= 128
		if (err == nil) != valid || (valid && int64(opts.length) != n) {
			t.Fatal("length validation disagrees with the requested decimal length")
		}
	})
}
