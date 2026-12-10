package main

// https://adventofcode.com/2026/day/8

import (
	"aoc/helper"
	"fmt"
	"math"
	"strings"
)

func main() {
	lines := helper.ReadNonEmptyLines("example-1.txt")

	params := parseParams(lines)

	// example-1: dceacbed (n=11)
	// input:     shjgrcqwhjqcshqc
	solution1 := genPassword(params)
	fmt.Println("-> part 1:", solution1)

	solution2 := genPassword(cryptoParams{Seed: params.Seed, PasswordStart: params.PasswordStart + 100000000000000, PasswordLength: params.PasswordLength})
	fmt.Println("-> part 2:", solution2)
	// NOT debcaacc
}

type cryptoParams struct {
	Seed           string
	PasswordStart  int64
	PasswordLength int64
}

func parseParams(lines []string) cryptoParams {
	var params cryptoParams
	for i := range lines {
		parts := strings.Split(lines[i], ":")
		switch i {
		case 0:
			params.Seed = strings.TrimSpace(parts[1])
		case 1:
			params.PasswordStart = helper.ParseInt[int64](strings.TrimSpace(parts[1]))
		case 2:
			params.PasswordLength = helper.ParseInt[int64](strings.TrimSpace(parts[1]))
		}
	}
	return params
}

func genPassword(params cryptoParams) string {
	password := make([]rune, params.PasswordLength)
	for i := range password {
		password[i] = backtrack(params, params.PasswordStart+int64(i))
	}
	return string(password)
}

var known = make(map[int64]rune)

func backtrack(params cryptoParams, pos int64) rune {
	if r, ok := known[pos]; ok {
		return r
	}

	if pos < int64(len(params.Seed)) {
		return []rune(params.Seed)[pos]
	}

	step := 1 + int64(math.Sqrt(1+8*float64(0+pos-int64(len(params.Seed))))-1)/2.0

	segmentLength := step
	posInSegment := pos - ((step-1)*((step-1)+1))/2 - int64(len(params.Seed))

	//fmt.Println("step =", step)
	//fmt.Println("segmentLength:", segmentLength)
	//fmt.Println("posInSegment:", posInSegment)

	//TODO backtrack
	return backtrack(params, (step-1)+segmentLength-posInSegment-1)
}
