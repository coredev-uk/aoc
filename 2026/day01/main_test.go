package main

import (
	"testing"

	"github.com/coredev-uk/aoc/internal/aoc"
)

// Set each part's answer from the puzzle; a test skips until it is set and
// example.txt is filled in. Part 2 can point at its own file, e.g. example2.txt.

func TestPart1(t *testing.T) { aoc.Check(t, part1, "example.txt", 0) }

func TestPart2(t *testing.T) { aoc.Check(t, part2, "example.txt", 0) }

func BenchmarkPart1(b *testing.B) { aoc.Bench(b, part1) }

func BenchmarkPart2(b *testing.B) { aoc.Bench(b, part2) }
