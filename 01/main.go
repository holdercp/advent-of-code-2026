package main

import (
	"log"

	"advent-of-code-2026/internal/helpers"
)

func main() {
	ids := parseInput(helpers.ReadInput("01/input.txt"))

	answer1, err := part1(ids)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Part 1:", answer1)

	answer2, err := part2(ids)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Part 2:", answer2)
}
