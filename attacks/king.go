package attacks

func GenerateKingAttacks(square int) uint64 {
	// Get the rank and file of the square
	rank := square / 8
	file := square % 8

	var attacks uint64

	// Define the possible king move offsets
	offsets := [8][2]int{{-1, 1}, {-1, 0}, {-1, -1}, {0, 1}, {0, -1}, {1, 1}, {1, 0}, {1, -1}}

	// Iterate through each offset and calculate the target square
	for _, offset := range offsets {
		targetRank := rank + offset[0]
		targetFile := file + offset[1]

		// Check if the target square is within the bounds of the chessboard
		if targetRank >= 0 && targetRank < 8 && targetFile >= 0 && targetFile < 8 {
			// Calculate the target square index
			sq := targetRank*8 + targetFile
			attacks |= (uint64(1) << sq)
		}
	}

	return attacks
}

func PreComputeKingAttacks() [64]uint64 {
	var KingAttacks [64]uint64
	for square := range KingAttacks {
		KingAttacks[square] = GenerateKingAttacks(square)
	}
	return KingAttacks
}
