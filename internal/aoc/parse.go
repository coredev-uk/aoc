// Package aoc holds what the Go years share: parsing and grid helpers.
package aoc

import (
	"strconv"
	"strings"
)

// Lines splits input into lines.
func Lines(input string) []string {
	return strings.Split(input, "\n")
}

// Blocks splits input on blank lines.
func Blocks(input string) []string {
	return strings.Split(input, "\n\n")
}

// Ints returns every integer in s, in order. A '-' is a sign only when it
// directly precedes a digit and does not follow one, so "1-3" is 1 and 3.
func Ints(s string) []int {
	var out []int
	for i := 0; i < len(s); {
		start := i
		if s[i] == '-' && i+1 < len(s) && isDigit(s[i+1]) && (i == 0 || !isDigit(s[i-1])) {
			i++
		}
		if !isDigit(s[i]) {
			i++
			continue
		}
		for i < len(s) && isDigit(s[i]) {
			i++
		}
		out = append(out, Atoi(s[start:i]))
	}
	return out
}

// Atoi parses a decimal integer and panics on malformed input.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }
