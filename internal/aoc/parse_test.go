package aoc

import (
	"slices"
	"testing"
)

func TestInts(t *testing.T) {
	for in, want := range map[string][]int{
		"1-3 a: abc":             {1, 3},
		"x=-5, y=10..-12":        {-5, 10, -12},
		"Card  3: 41 48 | 83 -":  {3, 41, 48, 83},
		"move 12 from 3 to -7\n": {12, 3, -7},
		"--4":                    {-4},
		"no numbers":             nil,
	} {
		if got := Ints(in); !slices.Equal(got, want) {
			t.Errorf("Ints(%q) = %v, want %v", in, got, want)
		}
	}
}
