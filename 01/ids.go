package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func parseInput(input string) []string {
	return strings.Split(strings.TrimSpace(input), "\n")
}

func buildIDMap(ids []string) map[string]int {
	counts := make(map[string]int)
	for _, id := range ids {
		counts[id]++
	}
	return counts
}

func sortIDCounts(counts map[string]int) []string {
	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b string) int {
		return counts[a] - counts[b]
	})
	return ids
}

func multIDs(ids []string) (int, error) {
	product := 1
	for _, id := range ids {
		n, err := strconv.Atoi(id)
		if err != nil {
			return 0, fmt.Errorf("convert ID %q: %w", id, err)
		}
		product *= n
	}
	return product, nil
}
