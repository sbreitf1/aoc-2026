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
	//fmt.Println(len(instructions))
	instructionsEx := helper.Clone(instructions)
	instructionsEx = append(instructionsEx, inferInstructions(instructions)...)
	locations := execInstructions(instructionsEx)

	solution1 := locations["SHOVEL"]
	fmt.Println("-> part 1:", solution1)

	solution2 := locations["X"]
	fmt.Println("-> part 2:", solution2)

	/*for _, inst := range instructions {
		if inst.IsBetween() {
			var okCount int
			if _, ok := locations[inst.ID]; ok {
				okCount++
			}
			if _, ok := locations[inst.ID1]; ok {
				okCount++
			}
			if _, ok := locations[inst.ID2]; ok {
				okCount++
			}
			if okCount == 1 {
				fmt.Println(okCount, inst)
			}
		}
	}*/
	//fmt.Println(backtrack("X", instructionsEx))

	// 1 {MBB 0,0 TNNH QRFG 0 0 0}
	// 1 {MBB 0,0 QRFG DV 0 0 0}
	//fmt.Println(locations["DV"])
	// TNNH = 12028,18517
	// DV = 12028,18517
}

type instruction struct {
	ID      string
	Vec     helper.Vec2D[int]
	ID1     string
	ID2     string
	Factor1 int
	Factor2 int
	Div     int
}

func (inst *instruction) IsAt() bool {
	return len(inst.ID1) == 0 && len(inst.ID2) == 0 && inst.Div == 0
}

func (inst *instruction) IsFrom() bool {
	return len(inst.ID1) > 0 && len(inst.ID2) == 0 && inst.Div == 0
}

func (inst *instruction) IsBetween() bool {
	return len(inst.ID1) > 0 && len(inst.ID2) > 0 && inst.Div == 0
}

func (inst *instruction) IsArithmetic() bool {
	return len(inst.ID1) > 0 && len(inst.ID2) > 0 && inst.Div != 0
}

func (inst *instruction) String() string {
	if inst.IsAt() {
		return fmt.Sprintf("%s is at %s", inst.ID, inst.Vec.String())
	} else if inst.IsFrom() {
		return fmt.Sprintf("%s is %s from %s", inst.ID, inst.Vec.String(), inst.ID1)
	} else {
		return "arithmetic"
	}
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
			} else if inst.IsArithmetic() {
				if p1, ok1 := locations[inst.ID1]; ok1 {
					if p2, ok2 := locations[inst.ID2]; ok2 {
						locations[inst.ID] = p1.Mul(inst.Factor1).Add(p2.Mul(inst.Factor2)).Div(inst.Div)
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
	additionalInstructions := helper.Clone(instructions)
	additionalInstructions = append(additionalInstructions, getEqualityInstructionsFromBetween(additionalInstructions)...)
	additionalInstructions = append(additionalInstructions, getReverseBetweenInstructions(additionalInstructions)...)
	additionalInstructions = append(additionalInstructions, getEliminationInstructions(additionalInstructions)...)
	additionalInstructions = append(additionalInstructions, getInverseFromInstructions(additionalInstructions)...)
	additionalInstructions = append(additionalInstructions, getShiftedBetweenComplexInstructions(additionalInstructions)...)
	return additionalInstructions
}

func getEqualityInstructionsFromBetween(instructions []instruction) []instruction {
	// JQ is between X and TKVK
	// JQ is between GBJ and TKVK
	// => X and GBJ are equal

	// NHCHNN is between WRR and TGRBGM
	// NHCHNN is between TGRBGM and VVGGP

	eqi := make([]instruction, 0)
	for i := range instructions {
		if instructions[i].IsBetween() {
			for j := range instructions {
				if i != j {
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

						if (instructions[i].ID1 == instructions[j].ID1 && instructions[i].ID2 == instructions[j].ID2) || (instructions[i].ID1 == instructions[j].ID2 && instructions[i].ID2 == instructions[j].ID1) {
							eqi = append(eqi, instruction{ID: instructions[i].ID, ID1: instructions[j].ID})
							eqi = append(eqi, instruction{ID: instructions[j].ID, ID1: instructions[i].ID})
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
				Factor1: 2,
				Factor2: -1,
				Div:     1,
			})
			eqi = append(eqi, instruction{
				ID:      inst.ID2,
				ID1:     inst.ID,
				ID2:     inst.ID1,
				Factor1: 2,
				Factor2: -1,
				Div:     1,
			})
		}
	}
	//fmt.Println(eqi)
	return eqi
}

func getEliminationInstructions(instructions []instruction) []instruction {
	// A is between B and C (A = 1/2*(B+C))
	// D is between A and C (D = 1/2*(A+C))
	// => B = 3*A - 2*D (C is eliminated)

	eqi := make([]instruction, 0)
	for i := range instructions {
		if instructions[i].IsBetween() {
			for j := range instructions {
				if instructions[j].IsBetween() {
					if instructions[i].ID == instructions[j].ID1 && instructions[i].ID2 == instructions[j].ID2 {
						fmt.Println(instructions[i])
						fmt.Println(instructions[j])
						fmt.Println("---")
						eqi = append(eqi, instruction{
							ID:      instructions[i].ID1,
							ID1:     instructions[i].ID,
							Factor1: 3,
							ID2:     instructions[j].ID1,
							Factor2: -2,
							Div:     1,
						})
					} else if instructions[i].ID == instructions[j].ID2 && instructions[i].ID1 == instructions[j].ID1 {
						eqi = append(eqi, instruction{
							ID:      instructions[i].ID2,
							ID1:     instructions[i].ID,
							Factor1: 3,
							ID2:     instructions[j].ID2,
							Factor2: -2,
							Div:     1,
						})
					} else if instructions[i].ID == instructions[j].ID1 && instructions[i].ID2 == instructions[j].ID1 {
						eqi = append(eqi, instruction{
							ID:      instructions[i].ID1,
							ID1:     instructions[i].ID,
							Factor1: 3,
							ID2:     instructions[j].ID2,
							Factor2: -2,
							Div:     1,
						})
					} else if instructions[i].ID == instructions[j].ID2 && instructions[i].ID1 == instructions[j].ID2 {
						eqi = append(eqi, instruction{
							ID:      instructions[i].ID2,
							ID1:     instructions[i].ID,
							Factor1: 3,
							ID2:     instructions[j].ID1,
							Factor2: -2,
							Div:     1,
						})
					}
				}
			}
		}
	}
	//fmt.Println(eqi)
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
	//fmt.Println(eqi)
	return eqi
}

func getShiftedBetweenComplexInstructions(instructions []instruction) []instruction {
	// SPJRB, NTNPQ

	// GB is between SPJRB and NTNPQ
	// WWHVCN is -193,-143 from SPJRB
	// BFKTF is between MFW and WWHVCN
	// NTNPQ is +193,+143 from MFW

	// BFKTF is between QPJKM and SGRVP
	// NVB is -257,-221 from QPJKM
	// SGRVP is +257,+221 from TDHWD
	// VVGGP is between NVB and TDHWD

	// GB is at 11797,20283 =>  BFKTF is at 11604,20140

	eqi := make([]instruction, 0)
	for i := range instructions {
		if instructions[i].IsBetween() {
			var inst1 instruction
			var ok1 bool
			for _, inst := range instructions {
				if inst.ID == instructions[i].ID1 && inst.IsFrom() {
					inst1 = inst
					ok1 = true
					break
				}
			}

			var inst2 instruction
			var ok2 bool
			for _, inst := range instructions {
				if inst.ID == instructions[i].ID2 && inst.IsFrom() {
					inst2 = inst
					ok2 = true
					break
				}
			}

			if ok1 && ok2 {
				if inst1.Vec == inst2.Vec {
					for j := range instructions {
						if i != j {
							if instructions[j].IsBetween() {
								if (instructions[j].ID1 == inst1.ID1 && instructions[j].ID2 == inst2.ID1) || (instructions[j].ID1 == inst2.ID1 && instructions[j].ID2 == inst1.ID1) {
									eqi = append(eqi, instruction{
										ID:  instructions[i].ID,
										ID1: instructions[j].ID,
										Vec: inst1.Vec.Mul(1),
									})
									eqi = append(eqi, instruction{
										ID:  instructions[j].ID,
										ID1: instructions[i].ID,
										Vec: inst1.Vec.Mul(-1),
									})
								}
							}
						}
					}
				}
			}
		}
	}
	//fmt.Println(eqi)
	return eqi
}

/* unused */

var knownLocations = make(map[string]helper.Vec2D[int])
var visiting = make(map[string]bool)

func backtrack(id string, instructions []instruction) (helper.Vec2D[int], bool) {
	if p, ok := knownLocations[id]; ok {
		return p, true
	}

	if visiting[id] {
		fmt.Println("skip loop at", id)
		return helper.Vec2D[int]{}, false
	}
	visiting[id] = true
	defer func() {
		visiting[id] = false
	}()

	for _, inst := range instructions {
		if inst.ID == id {
			if inst.IsAt() {
				p := inst.Vec
				knownLocations[id] = p
				return p, true
			}
			if inst.IsFrom() {
				if p1, ok := backtrack(inst.ID1, instructions); ok {
					p := p1.Add(inst.Vec)
					knownLocations[id] = p
					return p, true
				}
			}
			if inst.IsBetween() {
				p1, ok1 := backtrack(inst.ID1, instructions)
				p2, ok2 := backtrack(inst.ID2, instructions)
				if ok1 && ok2 {
					p := p1.Add(p2).Div(2)
					knownLocations[id] = p
					return p, true
				} else if ok1 && !ok2 {
					//fmt.Println("partial:", inst, inst.ID1, "=", p1)
				} else if !ok1 && ok2 {
					//fmt.Println("partial:", inst, inst.ID2, "=", p2)
				}
				/*if p1, ok := backtrack(inst.ID1, instructions); ok {
					if p2, ok := backtrack(inst.ID2, instructions); ok {
						p := p1.Add(p2).Div(2)
						knownLocations[id] = p
						return p, true
					}
				}*/
			}
			if inst.IsArithmetic() {
				p1, ok1 := backtrack(inst.ID1, instructions)
				p2, ok2 := backtrack(inst.ID2, instructions)
				if ok1 && ok2 {
					p := p1.Mul(inst.Factor1).Add(p2.Mul(inst.Factor2)).Div(inst.Div)
					knownLocations[id] = p
					return p, true
				} else if ok1 && !ok2 {
					//fmt.Println("partial:", inst, inst.ID1, "=", p1)
				} else if !ok1 && ok2 {
					//fmt.Println("partial:", inst, inst.ID2, "=", p2)
				}
				/*if p1, ok := backtrack(inst.ID1, instructions); ok {
					if p2, ok := backtrack(inst.ID2, instructions); ok {
						p := p1.Mul(inst.Factor1).Add(p2.Mul(inst.Factor2)).Div(inst.Div)
						knownLocations[id] = p
						return p, true
					}
				}*/
			}
		}
	}

	fmt.Println("no result for", id)
	return helper.Vec2D[int]{}, false
}
