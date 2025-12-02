package main

import (
	"advent-of-code-2025/utils"
	"fmt"
	"strings"
)

const (
	dialStart = 50
	dialMax   = 100
)

type rotation struct {
	direction rune
	distance  int
}

func parseRotation(line string) rotation {
	return rotation{
		direction: rune(line[0]),
		distance:  utils.MustAtoi(line[1:]),
	}
}

func applyRotation(currentPosition int, rot rotation) int {
	newPosition := currentPosition

	if rot.direction == 'L' {
		newPosition -= rot.distance
	} else {
		newPosition += rot.distance
	}

	// Normalize to 0-99 range (handle wraparound)
	return ((newPosition % dialMax) + dialMax) % dialMax
}

func countZeroCrossings(position int, rot rotation) int {
	// dialing right, count how many times we cross 0 (from 99 to 0)
	if rot.direction == 'R' {
		return (position + rot.distance) / dialMax
	}

	// if we start at 0, we never land on 0 during rotation
	if position == 0 {
		return rot.distance / dialMax
	}

	// if we don't cross 0, return 0
	if rot.distance < position {
		return 0
	}

	// otherwise return 1 for first crossing + additional full loops
	return 1 + (rot.distance-position)/dialMax
}

func part1(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	position := dialStart
	zerosCount := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		rot := parseRotation(line)
		position = applyRotation(position, rot)

		if position == 0 {
			zerosCount++
		}
	}

	return zerosCount
}

func part2(input string) int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	position := dialStart
	totalCrossings := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		rot := parseRotation(line)
		crossings := countZeroCrossings(position, rot)
		totalCrossings += crossings

		position = applyRotation(position, rot)
	}

	return totalCrossings
}

func main() {
	input, err := utils.ReadInput(1)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}
