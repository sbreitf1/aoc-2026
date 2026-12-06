package main

// https://adventofcode.com/2026/day/6

import (
	"aoc/helper"
	"fmt"
	"math"
	"slices"
	"strconv"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	connections := parseConnections(lines)
	grid := prepareGrid(connections)

	solution1 := grid.AtXY(grid.Width()/2, grid.Height()/2)
	fmt.Println("-> part 1:", solution1)

	alignedGrid, offset := findGridAlignment(grid)
	solution2 := alignedGrid.MustFindOnce(2026).Add(offset)
	fmt.Println("-> part 2:", fmt.Sprintf("%d,%d", solution2.X, solution2.Y))
}

func parseConnections(lines []string) map[int][]int {
	connections := make(map[int][]int)
	for _, line := range lines {
		ints := helper.ExtractPositiveInts[int](line)
		for i := 1; i < len(ints); i++ {
			if !slices.Contains(connections[ints[0]], ints[i]) {
				connections[ints[0]] = append(connections[ints[0]], ints[i])
			}
			if !slices.Contains(connections[ints[i]], ints[0]) {
				connections[ints[i]] = append(connections[ints[i]], ints[0])
			}
		}
	}
	return connections
}

func prepareGrid(connections map[int][]int) helper.Field2D[int] {
	gridSize := int(math.Sqrt(float64(len(connections))))
	if gridSize*gridSize < len(connections) {
		gridSize++
	}
	grid := helper.NewField2D(gridSize, gridSize, -1)
	grid.ItemPrinter = func(item int) string { return strconv.Itoa(item) }

	// find first corner (ul = upper left)
	ulCorner := -1
	for c := range connections {
		// find corner with highest index to be deterministic
		if len(connections[c]) == 2 && c > ulCorner {
			ulCorner = c
			grid.SetXY(0, 0, ulCorner)
		}
	}

	// set neighbor edges deterministically
	if connections[ulCorner][0] < connections[ulCorner][1] {
		grid.SetXY(0, 1, connections[ulCorner][0])
		grid.SetXY(1, 0, connections[ulCorner][1])
	} else {
		grid.SetXY(0, 1, connections[ulCorner][1])
		grid.SetXY(1, 0, connections[ulCorner][0])
	}

	placed := make(map[int]bool)
	placed[grid.AtXY(0, 0)] = true
	placed[grid.AtXY(0, 1)] = true
	placed[grid.AtXY(1, 0)] = true

	// now fill the diagonals
	toFill := map[helper.Vec2D[int]]bool{
		{X: 2, Y: 0}: true,
		{X: 1, Y: 1}: true,
		{X: 0, Y: 2}: true,
	}
	for len(toFill) > 0 {
		gridChanged := false
		for p := range toFill {
			candidatesU := make(map[int]bool)
			pU := p.AddXY(0, -1)
			if grid.InBounds(pU) {
				if grid.At(pU) == -1 {
					// not yet filled
					continue
				}

				for _, c := range connections[grid.At(pU)] {
					if !placed[c] {
						candidatesU[c] = true
					}
				}
			}

			candidatesL := make(map[int]bool)
			pL := p.AddXY(-1, 0)
			if grid.InBounds(pL) {
				if grid.At(pL) == -1 {
					// not yet filled
					continue
				}

				for _, c := range connections[grid.At(pL)] {
					if !placed[c] {
						candidatesL[c] = true
					}
				}
			}

			newGridVal := -1

			if len(candidatesU) == 1 && len(candidatesL) == 0 {
				newGridVal = helper.GetFirstMapKey(candidatesU)
			} else if len(candidatesU) == 0 && len(candidatesL) == 1 {
				newGridVal = helper.GetFirstMapKey(candidatesL)
			} else {
				for c := range candidatesU {
					if candidatesL[c] {
						newGridVal = c
						break
					}
				}
			}

			if newGridVal > 0 {
				gridChanged = true
				grid.Set(p, newGridVal)
				placed[newGridVal] = true

				if pD := p.AddXY(0, 1); grid.InBounds(pD) {
					toFill[pD] = true
				}
				if pR := p.AddXY(1, 0); grid.InBounds(pR) {
					toFill[pR] = true
				}

				delete(toFill, p)
				break
			}
		}

		if !gridChanged {
			grid.Print()
			helper.ExitWithMessage("grid filling is stuck")
		}
	}

	if grid.Count(-1) > 0 {
		helper.ExitWithMessage("grid is not complete")
	}

	return grid
}

func findGridAlignment(grid helper.Field2D[int]) (helper.Field2D[int], helper.Vec2D[int]) {
	if offset, ok := gridIsAligned(grid); ok {
		return grid, offset
	}

	for i := 0; i < 4; i++ {
		grid = grid.RotCW()
		if offset, ok := gridIsAligned(grid); ok {
			return grid, offset
		}
	}

	grid = grid.FlipV()
	if offset, ok := gridIsAligned(grid); ok {
		return grid, offset
	}

	for i := 0; i < 4; i++ {
		grid = grid.RotCW()
		if offset, ok := gridIsAligned(grid); ok {
			return grid, offset
		}
	}

	helper.ExitWithMessage("failed to align grid (only works on real input)")
	return grid, helper.Vec2D[int]{}
}

func gridIsAligned(grid helper.Field2D[int]) (helper.Vec2D[int], bool) {
	p1 := helper.Vec2D[int]{X: 47, Y: 30}
	p2 := helper.Vec2D[int]{X: 29, Y: 59}
	p3 := helper.Vec2D[int]{X: 56, Y: 35}
	d12 := p1.Sub(p2)
	d13 := p1.Sub(p3)
	d23 := p2.Sub(p3)

	if grid.MustFindOnce(1).Sub(grid.MustFindOnce(2)) == d12 && grid.MustFindOnce(1).Sub(grid.MustFindOnce(3)) == d13 && grid.MustFindOnce(2).Sub(grid.MustFindOnce(3)) == d23 {
		d := p1.Sub(grid.MustFindOnce(1))
		return d, true
	}

	return helper.Vec2D[int]{}, false
}
