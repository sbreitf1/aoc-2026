package main

// https://adventofcode.com/2026/day/8

import (
	"aoc/helper"
	"fmt"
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

	// gauß: S=(n*(n+1))/2
	// inverse gauß: n=(-1+sqrt(1+8*S)/2)
	//TODO backtrack
	return '-'
}
