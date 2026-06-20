package attacks

func GenerateWhitePawnAttacks(square int) uint64 {
	rank := square / 8
	file := square % 8

	var attacks uint64

	// Define the possible pawn attack offsets for white pawns
	offsets := [2][2]int{{1, -1}, {1, 1}}

	for _, offset := range offsets {
		targetRank := rank + offset[0]
		targetFile := file + offset[1]

		if targetRank >= 0 && targetRank < 8 && targetFile >= 0 && targetFile < 8 {
			sq := targetRank*8 + targetFile
			attacks |= (uint64(1) << sq)
		}
	}

	return attacks
}

func GenerateBlackPawnAttacks(square int) uint64 {
	rank := square / 8
	file := square % 8

	var attacks uint64

	// Define the possible pawn attack offsets for black pawns
	offsets := [2][2]int{{-1, -1}, {-1, 1}}

	for _, offset := range offsets {
		targetRank := rank + offset[0]
		targetFile := file + offset[1]

		if targetRank >= 0 && targetRank < 8 && targetFile >= 0 && targetFile < 8 {
			sq := targetRank*8 + targetFile
			attacks |= (uint64(1) << sq)
		}
	}

	return attacks
}

func PreComputeWhitePawnAttacks() [64]uint64 {
	var WhitePawnAttacks [64]uint64
	for square := range WhitePawnAttacks {
		WhitePawnAttacks[square] = GenerateWhitePawnAttacks(square)
	}
	return WhitePawnAttacks
}

func PreComputeBlackPawnAttacks() [64]uint64 {
	var BlackPawnAttacks [64]uint64
	for square := range BlackPawnAttacks {
		BlackPawnAttacks[square] = GenerateBlackPawnAttacks(square)
	}
	return BlackPawnAttacks
}
