package main

// https://adventofcode.com/2026/day/8

import (
	"aoc/helper"
	"fmt"
	"slices"
	"strings"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	params := parseParams(lines)

	solution1 := genPassword(params)
	fmt.Println("-> part 1:", solution1)

	solution2 := 0
	fmt.Println("-> part 2:", solution2)
}

type cryptoParams struct {
	Seed           string
	PasswordStart  int
	PasswordLength int
}

func parseParams(lines []string) cryptoParams {
	var params cryptoParams
	for i := range lines {
		parts := strings.Split(lines[i], ":")
		switch i {
		case 0:
			params.Seed = strings.TrimSpace(parts[1])
		case 1:
			params.PasswordStart = helper.ParseInt[int](strings.TrimSpace(parts[1]))
		case 2:
			params.PasswordLength = helper.ParseInt[int](strings.TrimSpace(parts[1]))
		}
	}
	return params
}

func genPassword(params cryptoParams) string {
	seed := params.Seed
	for n := 1; len(seed) < (params.PasswordStart + params.PasswordLength); n++ {
		substr := []rune(seed[n-1 : n+n-1])
		slices.Reverse(substr)
		seed += string(substr)
	}
	return seed[params.PasswordStart-1 : params.PasswordStart+params.PasswordLength-1]
}
