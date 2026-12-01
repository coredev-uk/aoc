package main

import (
	"testing"

	"github.com/coredev-uk/aoc/internal/aoc"
)

// Paste the puzzle's example and its answers.
const example = ``

func TestPart1(t *testing.T) { aoc.Check(t, part1, example, 0) }

func TestPart2(t *testing.T) { aoc.Check(t, part2, example, 0) }

func BenchmarkPart1(b *testing.B) { aoc.Bench(b, part1) }

func BenchmarkPart2(b *testing.B) { aoc.Bench(b, part2) }
