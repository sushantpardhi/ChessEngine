package attacks

func GenerateQueenAttacks(square int) uint64 {
	return GenerateBishopAttacks(square) | GenerateRookAttacks(square)
}

func PreComputeQueenAttacks() [64]uint64 {
	var queenAttacks [64]uint64
	for square := range queenAttacks {
		queenAttacks[square] = GenerateQueenAttacks(square)
	}
	return queenAttacks
}
