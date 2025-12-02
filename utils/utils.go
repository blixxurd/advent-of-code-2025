package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadInput reads the puzzle input for a given day
func ReadInput(day int) (string, error) {
	filename := fmt.Sprintf("inputs/day%02d.txt", day)
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("failed to read input file %s: %w", filename, err)
	}
	return string(data), nil
}

// MustAtoi converts a string to an integer, panicking on error
func MustAtoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(fmt.Sprintf("failed to convert '%s' to int: %v", s, err))
	}
	return n
}
