package main

import (
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	inputIds := parseInput(readInput())

	idCounts := make(map[string]int)
	for _, id := range inputIds {
		idCounts[id]++
	}

	ids := slices.Collect(maps.Keys(idCounts))

	slices.SortFunc(ids, func(a string, b string) int {
		return idCounts[a] - idCounts[b]
	})

	product := 1
	commonIds := ids[len(ids)-3:]
	for _, id := range commonIds {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			log.Fatal("Failed to convert string id to int", id, err)
		}
		product *= idInt
	}

	log.Println(product)
}

func readInput() string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("Error reading input file", err)
	}
	return string(data)
}

func parseInput(input string) []string {
	trimmed := strings.TrimSpace(input)
	return strings.Split(trimmed, "\n")
}
