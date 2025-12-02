package main

import "testing"

const exampleInput = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82`

func TestPart1(t *testing.T) {
	expected := 3
	result := part1(exampleInput)
	if result != expected {
		t.Errorf("Part1() = %d, want %d", result, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := 6
	result := part2(exampleInput)
	if result != expected {
		t.Errorf("Part2() = %d, want %d", result, expected)
	}
}
