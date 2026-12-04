package main

const colors = "roygbv"

func buildWaypoints() map[byte]map[byte]int {
	n := len(colors)
	waypoints := make(map[byte]map[byte]int, n)
	for i := 0; i < n; i++ {
		distances := make(map[byte]int, n)
		for j := 0; j < n; j++ {
			dist := (j - i + n) % n
			if dist == 0 {
				dist = n // Same color means a full wrap.
			}
			distances[colors[j]] = dist
		}
		waypoints[colors[i]] = distances
	}
	return waypoints
}
