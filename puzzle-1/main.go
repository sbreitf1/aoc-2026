package main

// https://adventofcode.com/2026/day/1

import (
	"aoc/helper"
	"fmt"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	solution1, solution2 := len(lines), len(lines) //TODO

	fmt.Println("-> part 1:", solution1)
	fmt.Println("-> part 2:", solution2)
}
