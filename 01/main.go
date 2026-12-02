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

	part1(inputIds)
	part2(inputIds)
}

func part1(inputIds []string) {
	idMap := buildIdMap(inputIds)
	sortedIds := sortIdCounts(idMap)
	commonIds := sortedIds[len(sortedIds)-3:]
	product := multIds(commonIds)

	log.Println("Part 1:", product)
}

func part2(inputIds []string) {
	idMap := buildIdMap(inputIds)
	sortedIds := sortIdCounts(idMap)
	commonIds := sortedIds[:3]
	product := multIds(commonIds)

	log.Println("Part 2:", product)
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

func buildIdMap(ids []string) map[string]int {
	idCounts := make(map[string]int)
	for _, id := range ids {
		idCounts[id]++
	}
	return idCounts
}

func sortIdCounts(idCounts map[string]int) []string {
	ids := slices.Collect(maps.Keys(idCounts))

	slices.SortFunc(ids, func(a string, b string) int {
		return idCounts[a] - idCounts[b]
	})

	return ids
}

func multIds(ids []string) int {
	product := 1
	for _, id := range ids {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			log.Fatal("Failed to convert string id to int", id, err)
		}
		product *= idInt
	}
	return product
}
