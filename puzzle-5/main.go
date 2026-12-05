package main

// https://adventofcode.com/2026/day/5

import (
	"aoc/helper"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	buttons := parseButtons(strings.Join(lines, ""))

	solution1 := getSumOfReachableStatesAfterNPresses(buttons, 3)
	fmt.Println("-> part 1:", solution1)

	solution2 := getSumOfReachableStatesAfterNPresses(buttons, 300000000)
	fmt.Println("-> part 2:", solution2)
}

const (
	ActionSet       = "set"
	ActionMul       = "mul"
	ActionDiv       = "div"
	ActionReplace   = "rep"
	ActionOct       = "oct"
	ActionBackspace = "bksp"
)

type Button struct {
	Action string
	Arg1   int
	Arg2   int
}

func parseButtons(str string) []Button {
	buttons := make([]Button, 0)

	for _, m := range regexp.MustCompile(`\[(\d+)\]`).FindAllStringSubmatch(str, -1) {
		buttons = append(buttons, Button{Action: ActionSet, Arg1: helper.ParseInt[int](m[1])})
	}
	for _, m := range regexp.MustCompile(`\[\*(\d+)\]`).FindAllStringSubmatch(str, -1) {
		buttons = append(buttons, Button{Action: ActionMul, Arg1: helper.ParseInt[int](m[1])})
	}
	for _, m := range regexp.MustCompile(`\[/(\d+)\]`).FindAllStringSubmatch(str, -1) {
		buttons = append(buttons, Button{Action: ActionDiv, Arg1: helper.ParseInt[int](m[1])})
	}
	for _, m := range regexp.MustCompile(`\[(\d+)->(\d+)\]`).FindAllStringSubmatch(str, -1) {
		buttons = append(buttons, Button{Action: ActionReplace, Arg1: helper.ParseInt[int](m[1]), Arg2: helper.ParseInt[int](m[2])})
	}
	for range regexp.MustCompile(`\[oct\]`).FindAllStringSubmatch(str, -1) {
		buttons = append(buttons, Button{Action: ActionOct})
	}
	for range regexp.MustCompile(`\[bksp\]`).FindAllStringSubmatch(str, -1) {
		buttons = append(buttons, Button{Action: ActionBackspace})
	}

	return buttons
}

func getSumOfReachableStatesAfterNPresses(buttons []Button, presses int) int {
	states := make(map[string]bool)
	collectReachableStatsAfterNPresses(states, []rune{'0'}, buttons, presses)

	var sum int
	for state := range states {
		sum += helper.ParseInt[int](state)
	}
	return sum
}

func collectReachableStatsAfterNPresses(states map[string]bool, state []rune, buttons []Button, presses int) {
	if presses > 3 && states[string(state)] {
		// already processed
		return
	}

	states[string(state)] = true
	if presses == 0 {
		return
	}

	for _, btn := range buttons {
		collectReachableStatsAfterNPresses(states, pressButton(state, btn), buttons, presses-1)
	}
}

func pressButton(disp []rune, btn Button) []rune {
	result := helper.Clone(disp)

	switch btn.Action {
	case ActionSet:
		if len(result) == 1 && result[0] == '0' {
			result[0] = rune(btn.Arg1) + '0'
		} else {
			result = append(result, rune(btn.Arg1)+'0')
		}

	case ActionMul:
		val := helper.ParseInt[int](string(result))
		result = []rune(strconv.Itoa(val * btn.Arg1))

	case ActionDiv:
		val := helper.ParseInt[int](string(result))
		result = []rune(strconv.Itoa(val / btn.Arg1))

	case ActionReplace:
		for i := range result {
			if int(result[i]-'0') == btn.Arg1 {
				result[i] = rune(btn.Arg2) + '0'
			}
		}

	case ActionOct:
		val := helper.ParseInt[int](string(result))
		result = []rune(fmt.Sprintf("%o", val))

	case ActionBackspace:
		if len(result) == 1 {
			result[0] = '0'
		} else {
			result = result[:len(result)-1]
		}
	}

	if len(result) > 4 {
		return disp
	}

	return result
}
