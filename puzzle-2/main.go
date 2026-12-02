package main

// https://adventofcode.com/2026/day/2

import (
	"aoc/helper"
	"fmt"
	"strings"
)

var (
	mapping = map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	preferredWaypoints = map[rune]string{
		'r': "rvbgyo",
		'o': "orvbgy",
		'y': "yorvbg",
		'g': "gyorvb",
		'b': "bgyorv",
		'v': "vbgyor",
	}
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	program := []rune(strings.Join(lines, ""))

	solution1 := computeMoveDistance(program)
	fmt.Println("-> part 1:", solution1)

	solution2 := findMaxRearrangedMoveDistance(program)
	fmt.Println("-> part 2:", solution2)
}

func getMoveDistance(from, to rune) int {
	d := mapping[to] - mapping[from]
	if d <= 0 {
		d += len(mapping)
	}
	return d
}

func computeMoveDistance(program []rune) int {
	current := 'r'
	var moveDistance int
	for _, r := range program {
		moveDistance += getMoveDistance(current, r)
		current = r
	}
	return moveDistance
}

func findMaxRearrangedMoveDistance(program []rune) int {
	waypointCounts := make(map[rune]int)
	for _, r := range program {
		waypointCounts[r] = waypointCounts[r] + 1
	}

	current := 'r'
	var moveDistance int
PROG:
	for {
		for _, pr := range preferredWaypoints[current] {
			if waypointCounts[pr] > 0 {
				moveDistance += getMoveDistance(current, pr)
				current = pr
				waypointCounts[pr] = waypointCounts[pr] - 1
				continue PROG
			}
		}
		// program is empty
		break
	}

	return moveDistance
}
