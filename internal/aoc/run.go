// Package aoc is the plumbing shared by the Go years: reading input,
// running and timing both parts, example tests and benchmarks.
package aoc

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Read returns a puzzle file without its trailing newlines.
func Read(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\r\n"), nil
}

// Run solves both parts against input.txt beside the caller's source and
// prints each answer with its time. Flags: -input FILE, -part N.
func Run[T any](part1, part2 func(string) T) {
	def := "input.txt"
	if _, file, _, ok := runtime.Caller(1); ok {
		def = filepath.Join(filepath.Dir(file), def)
	}
	path := flag.String("input", def, "puzzle input file")
	only := flag.Int("part", 0, "run only part 1 or 2")
	flag.Parse()

	input, err := Read(*path)
	if err == nil && input == "" {
		err = fmt.Errorf("%s is empty", *path)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\npaste the puzzle input from adventofcode.com into it\n", err)
		os.Exit(1)
	}
	for i, part := range []func(string) T{part1, part2} {
		if *only != 0 && *only != i+1 {
			continue
		}
		start := time.Now()
		answer := part(input)
		fmt.Printf("part %d: %v (%s)\n", i+1, answer, time.Since(start).Round(time.Microsecond))
	}
}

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

// Bench times part against input.txt in the package directory.
func Bench[T any](b *testing.B, part func(string) T) {
	input, err := Read("input.txt")
	if err == nil && input == "" {
		b.Skip("input.txt is empty")
	}
	if err != nil {
		b.Skip(err)
	}
	for b.Loop() {
		part(input)
	}
}
