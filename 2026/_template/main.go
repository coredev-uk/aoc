// Advent of Code @YEAR@, day @DAY@: https://adventofcode.com/@YEAR@/day/@DAY@
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func part1(input string) int {
	lines := strings.Split(input, "\n")
	return len(lines)
}

func part2(input string) int {
	lines := strings.Split(input, "\n")
	return len(lines)
}

func main() {
	part := flag.Int("part", 0, "run only part 1 or 2")
	flag.Parse()

	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimRight(string(data), "\n")

	if *part != 2 {
		fmt.Println("part 1:", part1(input))
	}
	if *part != 1 {
		fmt.Println("part 2:", part2(input))
	}
}
