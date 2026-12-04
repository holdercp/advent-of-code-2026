package main

func part1(input string) int {
	waypoints := buildWaypoints()
	curr := byte('r')
	total := 0
	for i := 0; i < len(input); i++ {
		next := input[i]
		total += waypoints[curr][next]
		curr = next
	}
	return total
}
