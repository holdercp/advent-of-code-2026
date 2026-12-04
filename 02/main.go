package main

import (
	"log"

	"advent-of-code-2026/internal/helpers"
)

func main() {
	input := helpers.ReadInput("02/input.txt")

	log.Println("Part 1:", part1(input))
	log.Println("Part 2:", part2(input))
}
