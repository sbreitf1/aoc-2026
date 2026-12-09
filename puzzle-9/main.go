package main

// https://adventofcode.com/2026/day/9

import (
	"aoc/helper"
	"fmt"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	field := helper.NewRuneField2DFromLines(lines)
	filled := deduceTraces(field)

	solution1 := computePrintCost(filled)
	fmt.Println("-> part 1:", solution1)

	closed := findClosedLoop(filled)
	closed.Print()
	solution2 := computePrintCost(closed)
	fmt.Println("-> part 2:", solution2)
}

func deduceTraces(field helper.Field2D[rune]) helper.Field2D[rune] {
	filled := field.Clone()
	for {
		var fillCount int
		for y := range filled.Height() {
			for x := range filled.Width() {
				if filled.AtXY(x, y) == '.' {
					if candidates := getCandidates(filled, helper.Vec2D[int]{X: x, Y: y}); len(candidates) == 1 {
						filled.SetXY(x, y, candidates[0])
						fillCount++
					}
				}
			}
		}
		if fillCount == 0 {
			break
		}
	}
	return filled
}

var connections = map[rune]map[helper.Vec2D[int]]bool{
	'|': {
		{X: -1, Y: 0}: false,
		{X: 1, Y: 0}:  false,
		{X: 0, Y: -1}: true,
		{X: 0, Y: 1}:  true,
	},
	'-': {
		{X: -1, Y: 0}: true,
		{X: 1, Y: 0}:  true,
		{X: 0, Y: -1}: false,
		{X: 0, Y: 1}:  false,
	},
	'F': {
		{X: -1, Y: 0}: false,
		{X: 1, Y: 0}:  true,
		{X: 0, Y: -1}: false,
		{X: 0, Y: 1}:  true,
	},
	'7': {
		{X: -1, Y: 0}: true,
		{X: 1, Y: 0}:  false,
		{X: 0, Y: -1}: false,
		{X: 0, Y: 1}:  true,
	},
	'L': {
		{X: -1, Y: 0}: false,
		{X: 1, Y: 0}:  true,
		{X: 0, Y: -1}: true,
		{X: 0, Y: 1}:  false,
	},
	'J': {
		{X: -1, Y: 0}: true,
		{X: 1, Y: 0}:  false,
		{X: 0, Y: -1}: true,
		{X: 0, Y: 1}:  false,
	},
}

func getCandidates(field helper.Field2D[rune], p helper.Vec2D[int]) []rune {
	candidates := make([]rune, 0)
	for _, r := range []rune{'|', '-', 'F', '7', 'L', 'J'} {
		var okCount int
		for d, conn := range connections[r] {
			pn := p.Add(d)
			if field.InBounds(pn) {
				rn := field.At(pn)
				if rn == '.' {
					// neighbour accepts connection or non-connection
					okCount++
				} else if rn == '#' {
					// neighbour only accepts non-connection
					if !conn {
						okCount++
					}
				} else if ok := connections[field.At(pn)][d.Mul(-1)]; ok == conn {
					okCount++
				}
			} else {
				if !conn {
					okCount++
				}
			}
		}
		if okCount == 4 {
			candidates = append(candidates, r)
		}
	}
	return candidates
}

var basePrintCost = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func computePrintCost(field helper.Field2D[rune]) int {
	var cost int
	for y := range field.Height() {
		for x := range field.Width() {
			posFactor := 1 + y + 1000*x
			cost += posFactor * basePrintCost[field.AtXY(x, y)]
		}
	}
	return cost
}

func findClosedLoop(field helper.Field2D[rune]) helper.Field2D[rune] {
	closed := field.Clone()
	//TODO find closed loop
	return closed
}
