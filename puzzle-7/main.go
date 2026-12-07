package main

// https://adventofcode.com/2026/day/7

import (
	"aoc/helper"
	"fmt"
	"regexp"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	instructions := parseInstructions(lines)
	instructions = append(instructions, inferInstructions(instructions)...)
	locations := execInstructions(instructions)

	solution1 := locations["SHOVEL"]
	fmt.Println("-> part 1:", solution1)

	solution2 := locations["X"]
	fmt.Println("-> part 2:", solution2)
}

type instruction struct {
	ID      string
	Vec     helper.Vec2D[int]
	ID1     string
	ID2     string
	Reverse bool
}

func (inst *instruction) IsAt() bool {
	return len(inst.ID1) == 0 && len(inst.ID2) == 0 && !inst.Reverse
}

func (inst *instruction) IsFrom() bool {
	return len(inst.ID1) > 0 && len(inst.ID2) == 0 && !inst.Reverse
}

func (inst *instruction) IsBetween() bool {
	return len(inst.ID1) > 0 && len(inst.ID2) > 0 && !inst.Reverse
}

func (inst *instruction) IsBetweenReverse() bool {
	return len(inst.ID1) > 0 && len(inst.ID2) > 0 && inst.Reverse
}

func parseInstructions(lines []string) []instruction {
	patternAt := regexp.MustCompile(`^\s*([A-Z]+)\s+is\s+at\s+([+\-]?\d+)\s*,\s*([+\-]?\d+)\s*$`)
	patternIsFrom := regexp.MustCompile(`^\s*([A-Z]+)\sis\s+([+\-]?\d+)\s*,\s*([+\-]?\d+)\s+from\s+([A-Z]+)\s*$`)
	patternIsBetween := regexp.MustCompile(`^\s*([A-Z]+)\sis\s+between\s+([A-Z]+)\s+and\s+([A-Z]+)\s*$`)

	instructions := make([]instruction, 0, len(lines))
	for _, line := range lines {
		if m := patternAt.FindStringSubmatch(line); len(m) > 0 {
			instructions = append(instructions, instruction{
				ID:  m[1],
				Vec: helper.Vec2D[int]{X: helper.ParseInt[int](m[2]), Y: helper.ParseInt[int](m[3])},
			})
		}
		if m := patternIsFrom.FindStringSubmatch(line); len(m) > 0 {
			instructions = append(instructions, instruction{
				ID:  m[1],
				Vec: helper.Vec2D[int]{X: helper.ParseInt[int](m[2]), Y: helper.ParseInt[int](m[3])},
				ID1: m[4],
			})
		}
		if m := patternIsBetween.FindStringSubmatch(line); len(m) > 0 {
			instructions = append(instructions, instruction{
				ID:  m[1],
				ID1: m[2],
				ID2: m[3],
			})
		}
	}
	return instructions
}

func execInstructions(instructions []instruction) map[string]helper.Vec2D[int] {
	locations := make(map[string]helper.Vec2D[int])
	for len(instructions) > 0 {
		oldLen := len(instructions)

		for i := len(instructions) - 1; i >= 0; i-- {
			inst := instructions[i]
			if inst.IsAt() {
				locations[inst.ID] = inst.Vec
				instructions = helper.RemoveIndex(instructions, i)
			} else if inst.IsFrom() {
				if p1, ok1 := locations[inst.ID1]; ok1 {
					locations[inst.ID] = p1.Add(inst.Vec)
					instructions = helper.RemoveIndex(instructions, i)
				}
			} else if inst.IsBetween() {
				if p1, ok1 := locations[inst.ID1]; ok1 {
					if p2, ok2 := locations[inst.ID2]; ok2 {
						locations[inst.ID] = p1.Add(p2).Div(2)
						instructions = helper.RemoveIndex(instructions, i)
					}
				}
			} else if inst.IsBetweenReverse() {
				if p1, ok1 := locations[inst.ID1]; ok1 {
					if p2, ok2 := locations[inst.ID2]; ok2 {
						locations[inst.ID] = p1.Mul(2).Sub(p2)
						instructions = helper.RemoveIndex(instructions, i)
					}
				}
			}
		}

		if len(instructions) == oldLen {
			break
		}
	}
	return locations
}

func inferInstructions(instructions []instruction) []instruction {
	additionalInstructions := make([]instruction, 0)
	additionalInstructions = append(additionalInstructions, getEqualityInstructionsFromBetween(instructions)...)
	additionalInstructions = append(additionalInstructions, getReverseBetweenInstructions(instructions)...)
	additionalInstructions = append(additionalInstructions, getInverseFromInstructions(instructions)...)
	return additionalInstructions
}

func getEqualityInstructionsFromBetween(instructions []instruction) []instruction {
	// JQ is between X and TKVK
	// JQ is between GBJ and TKVK
	// => X and GBJ are equal

	eqi := make([]instruction, 0)
	for i := range instructions {
		if instructions[i].IsBetween() {
			for j := i + 1; j < len(instructions); j++ {
				if instructions[j].IsBetween() {
					if instructions[i].ID == instructions[j].ID {
						if instructions[i].ID1 == instructions[j].ID1 {
							eqi = append(eqi, instruction{ID: instructions[i].ID2, ID1: instructions[j].ID2})
							eqi = append(eqi, instruction{ID: instructions[j].ID2, ID1: instructions[i].ID2})
						}
						if instructions[i].ID2 == instructions[j].ID2 {
							eqi = append(eqi, instruction{ID: instructions[i].ID1, ID1: instructions[j].ID1})
							eqi = append(eqi, instruction{ID: instructions[j].ID1, ID1: instructions[i].ID1})
						}
						if instructions[i].ID1 == instructions[j].ID2 {
							eqi = append(eqi, instruction{ID: instructions[i].ID2, ID1: instructions[j].ID1})
							eqi = append(eqi, instruction{ID: instructions[j].ID1, ID1: instructions[i].ID2})
						}
						if instructions[i].ID2 == instructions[j].ID1 {
							eqi = append(eqi, instruction{ID: instructions[i].ID1, ID1: instructions[j].ID2})
							eqi = append(eqi, instruction{ID: instructions[j].ID2, ID1: instructions[i].ID1})
						}
					}
				}
			}
		}
	}
	return eqi
}

func getReverseBetweenInstructions(instructions []instruction) []instruction {
	// JQ is between X and TKVK (JQ=(X+TKVK)/2)
	// => X = 2*JQ-TKVK
	// => TKVK = 2*JQ-X

	eqi := make([]instruction, 0)
	for _, inst := range instructions {
		if inst.IsBetween() {
			eqi = append(eqi, instruction{
				ID:      inst.ID1,
				ID1:     inst.ID,
				ID2:     inst.ID2,
				Reverse: true,
			})
			eqi = append(eqi, instruction{
				ID:      inst.ID2,
				ID1:     inst.ID,
				ID2:     inst.ID1,
				Reverse: true,
			})
		}
	}
	return eqi
}

func getInverseFromInstructions(instructions []instruction) []instruction {
	// NGQPNH is +318,-52 from PKS
	// => PKS is -318,+52 from NGQPNH

	eqi := make([]instruction, 0)
	for i := range instructions {
		if instructions[i].IsFrom() {
			eqi = append(eqi, instruction{
				ID:  instructions[i].ID1,
				Vec: instructions[i].Vec.Mul(-1),
				ID1: instructions[i].ID,
			})
		}
	}
	return eqi
}
