package main

func part2(ids []string) (int, error) {
	sortedIDs := sortIDCounts(buildIDMap(ids))
	return multIDs(sortedIDs[:3])
}
