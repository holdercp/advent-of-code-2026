package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	log.Print(parseInput(readInput()))
}

func readInput() string {
	data, err := os.ReadFile("example.txt")
	if err != nil {
		log.Fatal("Error reading input file", err)
	}
	return string(data)
}

func parseInput(input string) (ids []int) {
	trimmed := strings.TrimSpace(input)
	split := strings.Split(trimmed, "\n")

	for _, idStr := range split {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Fatal("Failed to convert string to int", idStr, err)
		}
		ids = append(ids, id)
	}
	return ids
}
