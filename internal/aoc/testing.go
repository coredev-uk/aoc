// Package aoc holds what the Go years share: example tests, benchmarks,
// and parsing and grid helpers.
package aoc

import (
	"os"
	"strings"
	"testing"
)

// read returns a file in the day's directory the way the day's main reads it.
func read(file string) (string, error) {
	data, err := os.ReadFile(file)
	return strings.TrimRight(string(data), "\n"), err
}

// Check runs part on an example file in the day's directory. It skips until
// the file is filled in and want is set, so an unwritten part cannot pass.
func Check[T comparable](t *testing.T, part func(string) T, file string, want T) {
	t.Helper()
	input, err := read(file)
	if err != nil {
		t.Fatal(err)
	}
	var zero T
	if input == "" || want == zero {
		t.Skipf("%s or the answer not filled in yet", file)
	}
	if got := part(input); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Bench times part against input.txt.
func Bench[T any](b *testing.B, part func(string) T) {
	input, err := read("input.txt")
	if err != nil {
		b.Skip(err)
	}
	if input == "" {
		b.Skip("input.txt is empty")
	}
	for b.Loop() {
		part(input)
	}
}
