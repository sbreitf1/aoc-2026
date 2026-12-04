package main

// https://adventofcode.com/2026/day/4

import (
	"aoc/helper"
	"fmt"
	"strings"
)

func main() {
	lines := helper.ReadNonEmptyLines("input.txt")

	solution1 := sumBestInstructionSequences(lines)
	fmt.Println("-> part 1:", solution1)

	solution2 := len(findBestInstructionSequence([]rune(strings.Join(lines, ""))))
	fmt.Println("-> part 2:", solution2)
}

func sumBestInstructionSequences(barcodes []string) int {
	var sum int
	for _, barcode := range barcodes {
		seq := findBestInstructionSequence([]rune(barcode))
		sum += len(seq)
	}
	return sum
}

func findBestInstructionSequence(barcode []rune) string {
	for i := 1; i <= len(barcode); i++ {
		if seq, ok := findInstructionSequenceForLength(barcode, i); ok {
			return seq
		}
	}
	panic("no instruction sequence for " + string(barcode) + " found")
}

func findInstructionSequenceForLength(barcode []rune, length int) (string, bool) {
	seq := make([]rune, length)
	for i := 0; i < length; i++ {
		seq[i] = barcode[i]
		for j := i + length; j < len(barcode); j += length {
			if seq[i] == '?' {
				seq[i] = barcode[j]
			} else if barcode[j] == '?' {
				continue
			} else {
				if seq[i] != barcode[j] {
					return "", false
				}
			}
		}
	}
	return string(seq), true
}
