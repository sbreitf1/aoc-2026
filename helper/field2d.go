package helper

import (
	"fmt"
	"strings"
)

func Dirs4() []Vec2D[int] {
	return []Vec2D[int]{{X: 0, Y: -1}, {X: -1, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: 1}}
}

func Dirs8() []Vec2D[int] {
	return []Vec2D[int]{{X: -1, Y: -1}, {X: 0, Y: -1}, {X: 1, Y: -1}, {X: -1, Y: 0}, {X: 1, Y: 0}, {X: -1, Y: 1}, {X: 0, Y: 1}, {X: 1, Y: 1}}
}

type Field2D[T comparable] struct {
	Field       [][]T
	ItemPrinter func(item T) string
}

func NewField2D[T comparable](width, height int, empty T) Field2D[T] {
	rows := make([][]T, height)
	for y := 0; y < height; y++ {
		rows[y] = make([]T, width)
		for x := 0; x < width; x++ {
			rows[y][x] = empty
		}
	}
	return Field2D[T]{
		Field: rows,
	}
}

func NewRuneField2DFromLines(lines []string) Field2D[rune] {
	return Field2D[rune]{
		Field: LinesToRunes(lines),
	}
}

func NewRuneField2D(width, height int, empty rune) Field2D[rune] {
	lines := make([]string, height)
	for y := range lines {
		lines[y] = strings.Repeat(string(empty), width)
	}
	return NewRuneField2DFromLines(lines)
}

func (f Field2D[T]) Clone() Field2D[T] {
	return Clone(f)
}

func (f Field2D[T]) RotCW() Field2D[T] {
	return f.Transpose().FlipH()
}

func (f Field2D[T]) RotCCW() Field2D[T] {
	return f.FlipH().Transpose()
}

func (f Field2D[T]) FlipH() Field2D[T] {
	var empty T
	newField := NewField2D(f.Width(), f.Height(), empty)
	newField.ItemPrinter = f.ItemPrinter
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			newField.Field[y][x] = f.Field[y][f.Width()-x-1]
		}
	}
	return newField
}

func (f Field2D[T]) FlipV() Field2D[T] {
	var empty T
	newField := NewField2D(f.Width(), f.Height(), empty)
	newField.ItemPrinter = f.ItemPrinter
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			newField.Field[y][x] = f.Field[f.Height()-y-1][x]
		}
	}
	return newField
}

func (f Field2D[T]) Transpose() Field2D[T] {
	var empty T
	newField := NewField2D(f.Height(), f.Width(), empty)
	newField.ItemPrinter = f.ItemPrinter
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			// transposed coordinates in newField
			newField.Field[x][y] = f.Field[y][x]
		}
	}
	return newField
}

func (f Field2D[T]) Print() {
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			if f.ItemPrinter != nil {
				fmt.Print(f.ItemPrinter(f.Field[y][x]))
			} else {
				switch val := any(f.Field[y][x]).(type) {
				case rune:
					fmt.Print(string(val))
				default:
					fmt.Printf("%v", val)
				}
			}
		}
		fmt.Println()
	}
}

func (f Field2D[T]) Width() int {
	if len(f.Field) == 0 {
		return 0
	}
	return len(f.Field[0])
}

func (f Field2D[T]) Height() int {
	return len(f.Field)
}

func (f Field2D[T]) Count(val T) int {
	var count int
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			if f.Field[y][x] == val {
				count++
			}
		}
	}
	return count
}

func (f Field2D[T]) FindAll(val T) []Vec2D[int] {
	positions := make([]Vec2D[int], 0)
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			if f.Field[y][x] == val {
				positions = append(positions, Vec2D[int]{X: x, Y: y})
			}
		}
	}
	return positions
}

func (f Field2D[T]) MustFindOnce(val T) Vec2D[int] {
	positions := f.FindAll(val)
	if len(positions) == 0 {
		ExitWithMessage("value %v not found in field", val)
	}
	if len(positions) > 1 {
		ExitWithMessage("value %v found twice in field", val)
	}
	return positions[0]
}

func (f Field2D[T]) At(p Vec2D[int]) T {
	return f.Field[p.Y][p.X]
}

func (f Field2D[T]) AtXY(x, y int) T {
	return f.Field[y][x]
}

func (f Field2D[T]) SetAll(val T) {
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			f.Field[y][x] = val
		}
	}
}

func (f Field2D[T]) Set(p Vec2D[int], val T) {
	f.Field[p.Y][p.X] = val
}

func (f Field2D[T]) SetXY(x, y int, val T) {
	f.Field[y][x] = val
}

func (f Field2D[T]) InBounds(p Vec2D[int]) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < f.Width() && p.Y < f.Height()
}

func (f Field2D[T]) SurroundingFields4(p Vec2D[int]) []Vec2D[int] {
	neighbours := make([]Vec2D[int], 0, 4)
	for _, d := range Dirs4() {
		sp := p.Add(d)
		if f.InBounds(sp) {
			neighbours = append(neighbours, sp)
		}
	}
	return neighbours
}

func (f Field2D[T]) SurroundingFields8(p Vec2D[int]) []Vec2D[int] {
	neighbours := make([]Vec2D[int], 0, 8)
	for _, d := range Dirs8() {
		sp := p.Add(d)
		if f.InBounds(sp) {
			neighbours = append(neighbours, sp)
		}
	}
	return neighbours
}

func (f Field2D[T]) Iterate(itFunc func(p Vec2D[int])) {
	for y := 0; y < f.Height(); y++ {
		for x := 0; x < f.Width(); x++ {
			itFunc(Vec2D[int]{X: x, Y: y})
		}
	}
}

func (f Field2D[T]) IterateNeighbours4(p Vec2D[int], itFunc func(p Vec2D[int])) {
	for _, np := range f.SurroundingFields4(p) {
		itFunc(np)
	}
}

func (f Field2D[T]) IterateNeighbours8(p Vec2D[int], itFunc func(p Vec2D[int])) {
	for _, np := range f.SurroundingFields8(p) {
		itFunc(np)
	}
}
