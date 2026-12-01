// Package aoc holds what the Go years share: example tests, benchmarks,
// and parsing and grid helpers.
package aoc

import (
	"os"
	"strings"
	"testing"
)

// Check runs part on a puzzle example. It skips until both the example and
// a non-zero answer are filled in, so an unwritten part cannot pass.
func Check[T comparable](t *testing.T, part func(string) T, example string, want T) {
	t.Helper()
	// Raw string literals usually open with a newline; leading spaces can matter.
	example = strings.TrimRight(strings.TrimLeft(example, "\n"), "\n")
	var zero T
	if example == "" || want == zero {
		t.Skip("example or answer not filled in yet")
	}
	if got := part(example); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

// Bench times part against input.txt in the package directory, read the
// same way as the day's main.
func Bench[T any](b *testing.B, part func(string) T) {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		b.Skip(err)
	}
	input := strings.TrimRight(string(data), "\n")
	if input == "" {
		b.Skip("input.txt is empty")
	}
	for b.Loop() {
		part(input)
	}
}
