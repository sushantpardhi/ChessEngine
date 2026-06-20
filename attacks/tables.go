package attacks

type Color uint8

const (
	White Color = iota
	Black
)

var (
	kingAttacksTable   [64]uint64
	knightAttacksTable [64]uint64
	bishopAttacksTable [64]uint64
	rookAttacksTable   [64]uint64
	queenAttacksTable  [64]uint64
	pawnAttacksTable   [2][64]uint64
)

func init() {
	kingAttacksTable = PreComputeKingAttacks()
	knightAttacksTable = PreComputeKnightAttacks()
	bishopAttacksTable = PreComputeBishopAttacks()
	rookAttacksTable = PreComputeRookAttacks()
	queenAttacksTable = PreComputeQueenAttacks()
	pawnAttacksTable[White] = PreComputeWhitePawnAttacks()
	pawnAttacksTable[Black] = PreComputeBlackPawnAttacks()
}

func KingAttacks(square int) uint64 {
	if square < 0 || square >= 64 {
		return 0
	}

	return kingAttacksTable[square]
}

func KnightAttacks(square int) uint64 {
	if square < 0 || square >= 64 {
		return 0
	}

	return knightAttacksTable[square]
}

func BishopAttacks(square int) uint64 {
	if square < 0 || square >= 64 {
		return 0
	}

	return bishopAttacksTable[square]
}

func RookAttacks(square int) uint64 {
	if square < 0 || square >= 64 {
		return 0
	}

	return rookAttacksTable[square]
}

func QueenAttacks(square int) uint64 {
	if square < 0 || square >= 64 {
		return 0
	}

	return queenAttacksTable[square]
}

func PawnAttacks(square int, color Color) uint64 {
	if square < 0 || square >= 64 {
		return 0
	}

	if color != White && color != Black {
		return 0
	}

	return pawnAttacksTable[color][square]
}
