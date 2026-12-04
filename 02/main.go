package main

import (
	"advent-of-code-2026/internal/helpers"
	"log"
)

func main() {
	input := helpers.ReadInput("02/input.txt")

	part1(input)
	part2(input)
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

func part2(input string) {
	const colors = "roygbv"
	waypoints := make(map[rune]map[rune]int)
	n := len(colors)
	for i := 0; i < n; i++ {
		outer := rune(colors[i])
		for j := 0; j < n; j++ {
			inner := rune(colors[j])
			if waypoints[outer] == nil {
				waypoints[outer] = make(map[rune]int)
			}
			dist := (j - i + n) % n
			if dist == 0 {
				dist = n // Same color means a full wrap.
			}
			waypoints[outer][inner] = dist
		}
	}

	seen := make(map[rune]bool)
	seen['r'] = true
	curr := 'r'
	dist := 0
	for _, instruction := range input {
		if seen[instruction] {
			dist += 6
			continue
		}
		seen[instruction] = true
	}

	// Add transition distances
	curr = 'r'
	for i := len(colors) - 1; i > 0; i-- { // Walk transitions backwards for max dist
		w := rune(colors[i])
		if !seen[w] {
			continue
		}
		dist += waypoints[curr][w]
		curr = w
	}

	log.Println("Part 2:", dist)
}
