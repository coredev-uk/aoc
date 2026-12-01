package main

import (
	"testing"

	"github.com/coredev-uk/aoc/internal/aoc"
)

// Paste each part's example and answer; a test skips until both are set.
const example1 = ``

// Part 2 usually reuses part 1's example; replace it when the puzzle gives a new one.
const example2 = example1

func TestPart1(t *testing.T) { aoc.Check(t, part1, example1, 0) }

func TestPart2(t *testing.T) { aoc.Check(t, part2, example2, 0) }

func BenchmarkPart1(b *testing.B) { aoc.Bench(b, part1) }

func BenchmarkPart2(b *testing.B) { aoc.Bench(b, part2) }
