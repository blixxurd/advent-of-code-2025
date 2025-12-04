package main

import (
	"advent-of-code-2025/utils"
	"fmt"
	"strconv"
	"strings"
)

func findMaxJoltage(bank string) int {
	maxJoltage := 0

	// Try all pairs of battery positions
	for i := 0; i < len(bank); i++ {
		for j := i + 1; j < len(bank); j++ {
			// Form the two-digit joltage from batteries at positions i and j
			joltage := int(bank[i]-'0')*10 + int(bank[j]-'0')

			if joltage > maxJoltage {
				maxJoltage = joltage
			}
		}
	}

	return maxJoltage
}

func part1(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	totalJoltage := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		maxJoltage := findMaxJoltage(line)
		totalJoltage += maxJoltage
	}

	return totalJoltage
}

func findMaxJoltageWithCount(bank string, numBatteries int) int {
	n := len(bank)
	result := make([]byte, 0, numBatteries)
	currentPos := 0

	for i := 0; i < numBatteries; i++ {
		// Calculate how many digits we still need after this one
		remainingAfterThis := numBatteries - i - 1
		// Calculate how many positions are left in the bank
		positionsLeft := n - currentPos
		// Calculate how many positions we can skip
		maxSkip := positionsLeft - remainingAfterThis - 1
		// Calculate the end of our search window
		windowEnd := currentPos + maxSkip + 1
		if windowEnd > n {
			windowEnd = n
		}

		// Find the maximum digit in the window (pick leftmost occurrence)
		maxDigit := byte('0')
		maxPos := currentPos
		for j := currentPos; j < windowEnd; j++ {
			if bank[j] > maxDigit {
				maxDigit = bank[j]
				maxPos = j
			}
		}

		result = append(result, maxDigit)
		currentPos = maxPos + 1
	}

	// Convert result to integer
	joltage, _ := strconv.ParseInt(string(result), 10, 64)
	return int(joltage)
}

func part2(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	totalJoltage := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		maxJoltage := findMaxJoltageWithCount(line, 12)
		totalJoltage += maxJoltage
	}

	return totalJoltage
}

func main() {
	input, err := utils.ReadInput(3)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}
