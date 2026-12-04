package main

func part1(ids []string) (int, error) {
	sortedIDs := sortIDCounts(buildIDMap(ids))
	return multIDs(sortedIDs[len(sortedIDs)-3:])
}
