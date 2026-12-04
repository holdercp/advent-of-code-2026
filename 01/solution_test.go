package main

import (
	"os"
	"testing"
)

func TestExample(t *testing.T) {
	data, err := os.ReadFile("example.txt")
	if err != nil {
		t.Fatal(err)
	}
	ids := parseInput(string(data))

	for _, tt := range []struct {
		name  string
		solve func([]string) (int, error)
		want  int
	}{
		{"part1", part1, 186276},
		{"part2", part2, 193050},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.solve(ids)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
