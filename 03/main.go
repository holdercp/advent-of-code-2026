package main

import (
	"advent-of-code-2026/internal/helpers"
	"log"
)

func main() {
	input := helpers.ReadInput("03/example1.txt")

	log.Println("Part 1:", part1(input))
}
