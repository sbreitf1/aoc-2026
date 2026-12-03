package main

// https://adventofcode.com/2026/day/3

import (
	"aoc/helper"
	"fmt"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	field := helper.NewRuneField2DFromLines(lines)

	solution1 := countAllTreeSquares(field)
	fmt.Println("-> part 1:", solution1)

	solution2 := countAllRotatedTreeSquares(field)
	fmt.Println("-> part 2:", solution2)
}

func countAllTreeSquares(field helper.Field2D[rune]) int {
	var count int
	for y1 := 0; y1 < field.Height()-1; y1++ {
		for x1 := 0; x1 < field.Width()-1; x1++ {
			if field.AtXY(x1, y1) == '#' {
				for s := 1; s < helper.Min(field.Width()-x1, field.Height()-y1); s++ {
					x2 := x1 + s
					y2 := y1 + s
					if field.AtXY(x2, y2) == '#' && field.AtXY(x1, y2) == '#' && field.AtXY(x2, y1) == '#' {
						count++
					}
				}
			}
		}
	}
	return count
}

func countAllRotatedTreeSquares(field helper.Field2D[rune]) int {
	var count int
	for y := 0; y < field.Height()-1; y++ {
		for x := 0; x < field.Width()-1; x++ {
			p := helper.NewVec2D(x, y)
			if field.At(p) == '#' {
				count += countRotatedTreeSquares(field, p)
			}
		}
	}
	return count
}

func countRotatedTreeSquares(field helper.Field2D[rune], p1 helper.Vec2D[int]) int {
	var count int
	for dy := 0; dy < field.Height()-p1.Y; dy++ {
		for dx := 1; dx < field.Width()-p1.X; dx++ {
			p2 := helper.Vec2D[int]{X: p1.X + dx, Y: p1.Y + dy}
			p3 := helper.Vec2D[int]{X: p2.X - dy, Y: p2.Y + dx}
			p4 := helper.Vec2D[int]{X: p3.X - dx, Y: p3.Y - dy}
			if field.InBounds(p2) && field.InBounds(p3) && field.InBounds(p4) {
				if field.At(p2) == '#' && field.At(p3) == '#' && field.At(p4) == '#' {
					count++
				}
			}
		}
	}
	return count
}
