package attacks

func GenerateRookAttacks(square int) uint64 {
	rank := square / 8
	file := square % 8

	var attacks uint64
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for _, direction := range directions {
		targetRank := rank + direction[0]
		targetFile := file + direction[1]

		for targetRank >= 0 && targetRank < 8 && targetFile >= 0 && targetFile < 8 {
			sq := targetRank*8 + targetFile
			attacks |= uint64(1) << sq
			targetRank += direction[0]
			targetFile += direction[1]
		}
	}

	return attacks
}

func PreComputeRookAttacks() [64]uint64 {
	var rookAttacks [64]uint64
	for square := range rookAttacks {
		rookAttacks[square] = GenerateRookAttacks(square)
	}
	return rookAttacks
}
