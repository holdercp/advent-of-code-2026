package main

import (
	"advent-of-code-2026/internal/helpers"
	"log"
)

func main() {
	input := helpers.ReadInput("02/input.txt")

	part1(input)
}

func part1(input string) {
	const colors = "roygbv"
	waypoints := make(map[byte]map[byte]int)
	n := len(colors)
	for i := 0; i < n; i++ {
		outer := colors[i]
		for j := 0; j < n; j++ {
			inner := colors[j]
			if waypoints[outer] == nil {
				waypoints[outer] = make(map[byte]int)
			}
			dist := (j - i + n) % n
			if dist == 0 {
				dist = n // Same color means a full wrap.
			}
			waypoints[outer][inner] = dist
		}
	}

	curr := byte('r')
	total := 0
	for i := 0; i < len(input); i++ {
		next := input[i]
		total += waypoints[curr][next]
		curr = next
	}

	log.Println("Part 1:", total)
}
