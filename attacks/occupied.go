package attacks

// BishopAttacksOccupied returns the squares a bishop on the given square
// can reach, stopping at the first blocker in each diagonal direction.
func BishopAttacksOccupied(square int, occupied uint64) uint64 {
	return bishopAttacksWithBlockers(square, occupied)
}

// RookAttacksOccupied returns the squares a rook on the given square
// can reach, stopping at the first blocker in each orthogonal direction.
func RookAttacksOccupied(square int, occupied uint64) uint64 {
	return rookAttacksWithBlockers(square, occupied)
}

// QueenAttacksOccupied returns the squares a queen on the given square
// can reach, combining bishop and rook rays with blocker awareness.
func QueenAttacksOccupied(square int, occupied uint64) uint64 {
	return bishopAttacksWithBlockers(square, occupied) |
		rookAttacksWithBlockers(square, occupied)
}
