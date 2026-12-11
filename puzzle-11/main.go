package main

// https://adventofcode.com/2026/day/11

import (
	"aoc/helper"
	"fmt"
	"strings"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	instructions := parseInstructions(lines)

	solution1 := execInstructions(instructions, 2026)
	fmt.Println("-> part 1:", solution1)

	//solutions := findSolutions(instructions, 2026)
	//solution2 := len(solutions)
	//fmt.Println("-> part 2:", solution2)
}

type instruction struct {
	Val         int64
	AccSign     int64
	Conditional bool
	IsAccLess   bool
	CompareVal  int64
}

func parseInstructions(lines []string) []instruction {
	instructions := make([]instruction, 0, len(lines))
	for _, line := range lines {
		ints := helper.ExtractInts[int64](line)

		var inst instruction
		inst.Val = ints[0]
		if strings.Contains(line, "acc +") {
			inst.AccSign = 1
		} else if strings.Contains(line, "- acc") {
			inst.AccSign = -1
		} else {
			helper.ExitWithMessage("line %q contains invalid instructions", line)
		}
		if strings.Contains(line, "<") {
			inst.Conditional = true
			inst.IsAccLess = true
			inst.CompareVal = ints[1]
		} else if strings.Contains(line, ">") {
			inst.Conditional = true
			inst.IsAccLess = false
			inst.CompareVal = ints[1]
		}
		instructions = append(instructions, inst)
	}
	return instructions
}

func execInstructions(instructions []instruction, start int64) int64 {
	acc := start
	for _, inst := range instructions {
		if inst.Conditional {
			if inst.IsAccLess {
				if acc >= inst.CompareVal {
					continue
				}
			} else {
				if acc <= inst.CompareVal {
					continue
				}
			}
		}

		acc = inst.Val + inst.AccSign*acc
	}
	return acc
}

func findSolutions(instructions []instruction, acc int64) []int64 {
	if len(instructions) == 0 {
		return []int64{acc}
	}

	inst := instructions[len(instructions)-1]

	// acc = inst.Val + inst.AccSign * prevAcc => prevAcc = (acc - inst.Val) inst.AccSign
	prevAcc := (acc - inst.Val) / inst.AccSign
	//fmt.Println(acc, "=", inst.Val, "+", inst.AccSign, "*", prevAcc)

	if !inst.Conditional {
		return findSolutions(instructions[:len(instructions)-1], prevAcc)
	}

	solutions := make([]int64, 0)
	if inst.IsAccLess {
		if acc >= inst.CompareVal {
			solutions = append(solutions, findSolutions(instructions[:len(instructions)-1], acc)...)
		}
		if prevAcc < inst.CompareVal {
			solutions = append(solutions, findSolutions(instructions[:len(instructions)-1], prevAcc)...)
		}
	} else {
		if acc <= inst.CompareVal {
			solutions = append(solutions, findSolutions(instructions[:len(instructions)-1], acc)...)
		}
		if prevAcc > inst.CompareVal {
			solutions = append(solutions, findSolutions(instructions[:len(instructions)-1], prevAcc)...)
		}
	}
	return solutions
}
