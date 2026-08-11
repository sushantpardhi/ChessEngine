package attacks

// Magic numbers for bishop and rook attacks (pre-computed)
var bishopMagics = [64]uint64{
	0x0002020408102040, 0x0004040810204080, 0x0008040820204080, 0x0010040820404200,
	0x0020040810204040, 0x0040040810204040, 0x0080040810204040, 0x0100040810204040,
	0x0100040820408080, 0x0200040820408080, 0x0400040820408080, 0x0800040820408080,
	0x1000040820408080, 0x2000040820408080, 0x4000040820408080, 0x8000040820408080,
	0x0100040820408080, 0x0200040820408080, 0x0400040820408080, 0x0800040820408080,
	0x1000040820408080, 0x2000040820408080, 0x4000040820408080, 0x8000040820408080,
	0x0100040820408080, 0x0200040820408080, 0x0400040820408080, 0x0800040820408080,
	0x1000040820408080, 0x2000040820408080, 0x4000040820408080, 0x8000040820408080,
	0x00002040810204040, 0x00004080102040000, 0x00008000204041000, 0x0000100000408020,
	0x0000200000810040, 0x0000400001020080, 0x0000800002040100, 0x0001000004080200,
	0x0001000008040200, 0x0002000010040400, 0x0004000020080800, 0x0008000040101000,
	0x0010000080202000, 0x0020000100404000, 0x0040000200808000, 0x0080000401010000,
	0x0080000402010000, 0x0100000804020000, 0x0200001008040000, 0x0400002010080000,
	0x0800004020100000, 0x1000008040200000, 0x2000010080400000, 0x4000020100800000,
	0x0000040810204000, 0x0000081020400000, 0x0000102040800000, 0x0000204081000000,
	0x0000408102000000, 0x0000810204000000, 0x0001020408000000, 0x0002040810000000,
}

var rookMagics = [64]uint64{
	0x0080001020400080, 0x0400010002000100, 0x0280081001000200, 0x0100041000200080,
	0x0280080041000080, 0x0080080020001000, 0x0080800010004000, 0x0080040008001000,
	0x0011000328400110, 0x0200040010004104, 0x0402001000200040, 0x0009010200100040,
	0x0009040480080080, 0x0090020880080080, 0x0404040080080080, 0x0808101000080080,
	0x0280020040080080, 0x0104008000200081, 0x0402000800040080, 0x0810020000500080,
	0x0400040080080080, 0x0800080080040080, 0x1000100080080080, 0x0200080080080080,
	0x0100400080080080, 0x0200080080080080, 0x0400080080080080, 0x0800100080080080,
	0x1000200040080080, 0x2000400040080080, 0x0040800080080080, 0x0080800080080080,
	0x0080084001000080, 0x0080480601000080, 0x0080040200020080, 0x0084008040200080,
	0x0080040280020080, 0x0080020080080080, 0x0040020080080080, 0x0800020080080080,
	0x0400020080080080, 0x0200020080080080, 0x0080020080040080, 0x0080020080800080,
	0x0400020080800080, 0x0200020080800080, 0x0100020080800080, 0x0080020080800080,
	0x0040020080800080, 0x0020020080800080, 0x0080020080800080, 0x0010020080800080,
	0x0008020080800080, 0x0080020080800080, 0x0080020080800080, 0x0080020080800080,
	0x0040200081000080, 0x0080200080800080, 0x0040200080800080, 0x0020200080800080,
	0x0010200080800080, 0x0008200080800080, 0x0004200080800080, 0x0002200080800080,
}

var bishopShifts = [64]int{
	58, 59, 59, 59, 59, 59, 59, 58,
	59, 59, 59, 59, 59, 59, 59, 59,
	59, 59, 57, 57, 57, 57, 59, 59,
	59, 59, 57, 55, 55, 57, 59, 59,
	59, 59, 57, 55, 55, 57, 59, 59,
	59, 59, 57, 57, 57, 57, 59, 59,
	59, 59, 59, 59, 59, 59, 59, 59,
	58, 59, 59, 59, 59, 59, 59, 58,
}

var rookShifts = [64]int{
	52, 53, 53, 53, 53, 53, 53, 52,
	53, 54, 54, 54, 54, 54, 54, 53,
	53, 54, 54, 54, 54, 54, 54, 53,
	53, 54, 54, 54, 54, 54, 54, 53,
	53, 54, 54, 54, 54, 54, 54, 53,
	53, 54, 54, 54, 54, 54, 54, 53,
	53, 54, 54, 54, 54, 54, 54, 53,
	52, 53, 53, 53, 53, 53, 53, 52,
}

var bishopAttacks [64][512]uint64
var rookAttacks [64][4096]uint64

func initMagicAttacks() {
	// Pre-compute all magic attack tables
	for sq := 0; sq < 64; sq++ {
		// Bishop attacks
		for blockers := 0; blockers < 512; blockers++ {
			blocked := uint64(blockers) << (64 - bishopShifts[sq])
			attacks := computeBishopAttacks(sq, blocked)
			idx := (blocked * bishopMagics[sq]) >> bishopShifts[sq]
			bishopAttacks[sq][idx] = attacks
		}

		// Rook attacks
		for blockers := 0; blockers < 4096; blockers++ {
			blocked := uint64(blockers) << (64 - rookShifts[sq])
			attacks := computeRookAttacks(sq, blocked)
			idx := (blocked * rookMagics[sq]) >> rookShifts[sq]
			rookAttacks[sq][idx] = attacks
		}
	}
}

// BishopAttacksMagic returns bishop attacks for a square with given blockers (magic bitboard version)
func BishopAttacksMagic(square int, blockers uint64) uint64 {
	idx := (blockers * bishopMagics[square]) >> bishopShifts[square]
	return bishopAttacks[square][idx]
}

// RookAttacksMagic returns rook attacks for a square with given blockers (magic bitboard version)
func RookAttacksMagic(square int, blockers uint64) uint64 {
	idx := (blockers * rookMagics[square]) >> rookShifts[square]
	return rookAttacks[square][idx]
}

// QueenAttacksMagic returns queen attacks using magic bitboards
func QueenAttacksMagic(square int, blockers uint64) uint64 {
	return BishopAttacksMagic(square, blockers) | RookAttacksMagic(square, blockers)
}

// Helper to compute raw bishop attacks without blockers
func computeBishopAttacks(square int, blockers uint64) uint64 {
	var attacks uint64
	rank, file := square/8, square%8

	// NE diagonal
	for r, f := rank+1, file+1; r < 8 && f < 8; r, f = r+1, f+1 {
		bit := uint64(1) << (r*8 + f)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	// SE diagonal
	for r, f := rank-1, file+1; r >= 0 && f < 8; r, f = r-1, f+1 {
		bit := uint64(1) << (r*8 + f)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	// SW diagonal
	for r, f := rank-1, file-1; r >= 0 && f >= 0; r, f = r-1, f-1 {
		bit := uint64(1) << (r*8 + f)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	// NW diagonal
	for r, f := rank+1, file-1; r < 8 && f >= 0; r, f = r+1, f-1 {
		bit := uint64(1) << (r*8 + f)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	return attacks
}

// Helper to compute raw rook attacks without blockers
func computeRookAttacks(square int, blockers uint64) uint64 {
	var attacks uint64
	rank, file := square/8, square%8

	// North
	for r := rank + 1; r < 8; r++ {
		bit := uint64(1) << (r*8 + file)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	// South
	for r := rank - 1; r >= 0; r-- {
		bit := uint64(1) << (r*8 + file)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	// East
	for f := file + 1; f < 8; f++ {
		bit := uint64(1) << (rank*8 + f)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	// West
	for f := file - 1; f >= 0; f-- {
		bit := uint64(1) << (rank*8 + f)
		attacks |= bit
		if (blockers & bit) != 0 {
			break
		}
	}

	return attacks
}
