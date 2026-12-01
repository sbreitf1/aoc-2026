package main

// https://adventofcode.com/2026/day/1

import (
	"aoc/helper"
	"fmt"
	"sort"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	ids := helper.MapValuesWithFunc(lines, helper.ParseInt[int])

	idCountMap := make(map[int]int)
	for _, id := range ids {
		idCountMap[id] = idCountMap[id] + 1
	}

	type idWithCount struct {
		ID    int
		Count int
	}
	idCounts := make([]idWithCount, 0)
	for id, count := range idCountMap {
		idCounts = append(idCounts, idWithCount{ID: id, Count: count})
	}

	sort.Slice(idCounts, func(i, j int) bool {
		return idCounts[i].Count > idCounts[j].Count
	})

	solution1 := idCounts[0].ID * idCounts[1].ID * idCounts[2].ID
	solution2 := idCounts[len(idCounts)-1].ID * idCounts[len(idCounts)-2].ID * idCounts[len(idCounts)-3].ID

	fmt.Println("-> part 1:", solution1)
	fmt.Println("-> part 2:", solution2)
}
