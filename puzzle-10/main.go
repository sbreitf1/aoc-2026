package main

// https://adventofcode.com/2026/day/10

import (
	"aoc/helper"
	"aoc/helper/dijkstra"
	"fmt"
	"strings"
)

func main() {
	lines := helper.ReadLines("input.txt")

	fields := parseFields(lines)

	solution1 := mulMinPaths(fields)
	fmt.Println("-> part 1:", solution1)

	solution2 := 0
	fmt.Println("-> part 2:", solution2)
}

func parseFields(lines []string) []helper.Field2D[rune] {
	fields := make([]helper.Field2D[rune], 0)
	prevStart := 0
	for i := range lines {
		if len(strings.TrimSpace(lines[i])) == 0 {
			field := helper.NewRuneField2DFromLines(lines[prevStart:i])
			fields = append(fields, field)
			prevStart = i + 1
		}
	}
	return fields
}

func mulMinPaths(fields []helper.Field2D[rune]) int64 {
	result := int64(1)
	for _, field := range fields {
		result *= getBestPathSum(field)
	}
	return result
}

func getBestPathSum(field helper.Field2D[rune]) int64 {
	robots := field.FindAll('@')
	shelters := field.FindAll('S')

	if len(robots) != len(shelters) {
		helper.ExitWithMessage("robot count must equal shelter count")
	}

	distances := make(map[int]map[int]int)
	for iRobot := range robots {
		distances[iRobot] = make(map[int]int)
		for iShelter := range shelters {
			_, dist, ok := dijkstra.FindPath(robots[iRobot], shelters[iShelter], dijkstra.Params[int, helper.Vec2D[int]]{
				SuccessorGenerator: dijkstra.NewRuneFieldSuccessorGenerator(field.Field, []rune{'#'}),
			})
			if ok {
				distances[iRobot][iShelter] = dist
			}
		}
	}

	return int64(findMinCombination(distances))
}

func findMinCombination(distances map[int]map[int]int) int {
	sum := 0
	for iRobot := range distances {
		if len(distances[iRobot]) != 1 {
			helper.ExitWithMessage("robot %d can reach multiple shelters!", iRobot)
		}
		for _, d := range distances[iRobot] {
			sum += d
		}
	}
	return sum
}
