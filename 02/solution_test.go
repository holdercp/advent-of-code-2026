package main

import (
	"os"
	"strings"
	"testing"
)

func TestExample(t *testing.T) {
	data, err := os.ReadFile("example.txt")
	if err != nil {
		t.Fatal(err)
	}
	input := strings.TrimSpace(string(data))

	if got, want := part1(input), 23; got != want {
		t.Errorf("part1: got %d, want %d", got, want)
	}
	if got, want := part2(input), 103; got != want {
		t.Errorf("part2: got %d, want %d", got, want)
	}
}
