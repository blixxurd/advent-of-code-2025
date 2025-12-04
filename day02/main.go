package main

import (
	"advent-of-code-2025/utils"
	"fmt"
	"strconv"
	"strings"
)

type idRange struct {
	start int
	end   int
}

func parseRanges(input string) []idRange {
	input = strings.TrimSpace(input)
	parts := strings.Split(input, ",")
	ranges := make([]idRange, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		rangeParts := strings.Split(part, "-")
		ranges = append(ranges, idRange{
			start: utils.MustAtoi(rangeParts[0]),
			end:   utils.MustAtoi(rangeParts[1]),
		})
	}

	return ranges
}

func isInvalidIDExactlyTwice(id int) bool {
	s := strconv.Itoa(id)

	// Must have even length to be split in half
	if len(s)%2 != 0 {
		return false
	}

	// Split in half and check if both halves are equal
	mid := len(s) / 2
	return s[:mid] == s[mid:]
}

func isInvalidIDRepeating(id int) bool {
	s := strconv.Itoa(id)
	n := len(s)

	// Try each possible pattern length (from 1 to half the string length)
	for patternLen := 1; patternLen <= n/2; patternLen++ {
		// String length must be divisible by pattern length
		if n%patternLen != 0 {
			continue
		}

		pattern := s[:patternLen]
		repetitions := n / patternLen

		// Check if repeating this pattern matches the full string
		if strings.Repeat(pattern, repetitions) == s {
			return true
		}
	}

	return false
}

func part1(input string) int {
	ranges := parseRanges(input)
	sum := 0

	for _, r := range ranges {
		for id := r.start; id <= r.end; id++ {
			if isInvalidIDExactlyTwice(id) {
				sum += id
			}
		}
	}

	return sum
}

func part2(input string) int {
	ranges := parseRanges(input)
	sum := 0

	for _, r := range ranges {
		for id := r.start; id <= r.end; id++ {
			if isInvalidIDRepeating(id) {
				sum += id
			}
		}
	}

	return sum
}

func main() {
	input, err := utils.ReadInput(2)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}
