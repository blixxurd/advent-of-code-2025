package main

import "testing"

const exampleInput = `987654321111111
811111111111119
234234234234278
818181911112111`

func TestPart1(t *testing.T) {
	expected := 357
	result := part1(exampleInput)
	if result != expected {
		t.Errorf("Part1() = %d, want %d", result, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := 3121910778619
	result := part2(exampleInput)
	if result != expected {
		t.Errorf("Part2() = %d, want %d", result, expected)
	}
}
