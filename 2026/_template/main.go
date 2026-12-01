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
	example := flag.Bool("example", false, "read example.txt instead of input.txt")
	part := flag.Int("part", 0, "run only part 1 or 2")
	flag.Parse()

	file := "input.txt"
	if *example {
		file = "example.txt"
	}
	data, err := os.ReadFile(file)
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
