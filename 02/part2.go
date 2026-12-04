package main

func part2(input string) int {
	waypoints := buildWaypoints()
	seen := map[byte]bool{'r': true}
	dist := 0
	for i := 0; i < len(input); i++ {
		instruction := input[i]
		if seen[instruction] {
			dist += len(colors)
			continue
		}
		seen[instruction] = true
	}

	// Walk transitions backwards for maximum distance.
	curr := byte('r')
	for i := len(colors) - 1; i > 0; i-- {
		next := colors[i]
		if seen[next] {
			dist += waypoints[curr][next]
			curr = next
		}
	}
	return dist
}
