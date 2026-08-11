package search

import (
	"basicEngine/board"
	"basicEngine/movegen"
)

var (
	zobristPiece  [2][6][64]uint64
	zobristCastle [16]uint64
	zobristEP     [64]uint64
	zobristSide   uint64
)

func init() {
	seed := uint64(0x9e3779b97f4a7c15)
	next := func() uint64 {
		seed += 0x9e3779b97f4a7c15
		z := seed
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		return z ^ (z >> 31)
	}

	for c := 0; c < 2; c++ {
		for p := 0; p < 6; p++ {
			for sq := 0; sq < 64; sq++ {
				zobristPiece[c][p][sq] = next()
			}
		}
	}
	for i := 0; i < 16; i++ {
		zobristCastle[i] = next()
	}
	for i := 0; i < 64; i++ {
		zobristEP[i] = next()
	}
	zobristSide = next()
}

func hashPosition(pos *board.Position) uint64 {
	var key uint64

	xorPieceSet := func(bb uint64, colorIdx int, pieceIdx int) {
		for bb != 0 {
			sq := popLSB(&bb)
			key ^= zobristPiece[colorIdx][pieceIdx][sq]
		}
	}

	xorPieceSet(pos.WhitePawn, 0, int(movegen.Pawn-1))
	xorPieceSet(pos.WhiteKnight, 0, int(movegen.Knight-1))
	xorPieceSet(pos.WhiteBishop, 0, int(movegen.Bishop-1))
	xorPieceSet(pos.WhiteRook, 0, int(movegen.Rook-1))
	xorPieceSet(pos.WhiteQueen, 0, int(movegen.Queen-1))
	xorPieceSet(pos.WhiteKing, 0, int(movegen.King-1))

	xorPieceSet(pos.BlackPawn, 1, int(movegen.Pawn-1))
	xorPieceSet(pos.BlackKnight, 1, int(movegen.Knight-1))
	xorPieceSet(pos.BlackBishop, 1, int(movegen.Bishop-1))
	xorPieceSet(pos.BlackRook, 1, int(movegen.Rook-1))
	xorPieceSet(pos.BlackQueen, 1, int(movegen.Queen-1))
	xorPieceSet(pos.BlackKing, 1, int(movegen.King-1))

	key ^= zobristCastle[pos.CastlingRights&0xF]

	if pos.EnPassantSquare >= 0 && pos.EnPassantSquare < 64 {
		key ^= zobristEP[pos.EnPassantSquare]
	}

	if pos.SideToMove == 1 {
		key ^= zobristSide
	}

	return key
}
