package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

// pieceAt returns the piece type occupying square sq in pos.
// Returns NoPiece if the square is empty.
func pieceAt(sq int, pos *board.Position) uint32 {
	bit := uint64(1) << sq
	switch {
	case (pos.WhitePawn|pos.BlackPawn)&bit != 0:
		return Pawn
	case (pos.WhiteKnight|pos.BlackKnight)&bit != 0:
		return Knight
	case (pos.WhiteBishop|pos.BlackBishop)&bit != 0:
		return Bishop
	case (pos.WhiteRook|pos.BlackRook)&bit != 0:
		return Rook
	case (pos.WhiteQueen|pos.BlackQueen)&bit != 0:
		return Queen
	case (pos.WhiteKing|pos.BlackKing)&bit != 0:
		return King
	default:
		return NoPiece
	}
}

// addTargets iterates over the target bitboard and appends one move per
// set bit, distinguishing quiet moves from captures.
func addTargets(from int, piece uint32, targets uint64, enemyPieces uint64, pos *board.Position, ml *MoveList) {
	for bb := targets; bb != 0; {
		to := popLSB(&bb)
		if uint64(1)<<to&enemyPieces != 0 {
			ml.Add(NewMove(from, to, piece, pieceAt(to, pos), FlagCapture))
		} else {
			ml.Add(NewMove(from, to, piece, NoPiece, FlagQuiet))
		}
	}
}

func generateKnightMoves(pos *board.Position, color attacks.Color, ml *MoveList) {
	var knights, ownPieces, enemyPieces uint64
	if color == attacks.White {
		knights, ownPieces, enemyPieces = pos.WhiteKnight, pos.WhitePieces, pos.BlackPieces
	} else {
		knights, ownPieces, enemyPieces = pos.BlackKnight, pos.BlackPieces, pos.WhitePieces
	}
	for bb := knights; bb != 0; {
		from := popLSB(&bb)
		targets := attacks.KnightAttacks(from) & ^ownPieces
		addTargets(from, Knight, targets, enemyPieces, pos, ml)
	}
}

func generateBishopMoves(pos *board.Position, color attacks.Color, ml *MoveList) {
	var bishops, ownPieces, enemyPieces uint64
	if color == attacks.White {
		bishops, ownPieces, enemyPieces = pos.WhiteBishop, pos.WhitePieces, pos.BlackPieces
	} else {
		bishops, ownPieces, enemyPieces = pos.BlackBishop, pos.BlackPieces, pos.WhitePieces
	}
	occupied := pos.Occupied
	for bb := bishops; bb != 0; {
		from := popLSB(&bb)
		targets := attacks.BishopAttacksOccupied(from, occupied) & ^ownPieces
		addTargets(from, Bishop, targets, enemyPieces, pos, ml)
	}
}

func generateRookMoves(pos *board.Position, color attacks.Color, ml *MoveList) {
	var rooks, ownPieces, enemyPieces uint64
	if color == attacks.White {
		rooks, ownPieces, enemyPieces = pos.WhiteRook, pos.WhitePieces, pos.BlackPieces
	} else {
		rooks, ownPieces, enemyPieces = pos.BlackRook, pos.BlackPieces, pos.WhitePieces
	}
	occupied := pos.Occupied
	for bb := rooks; bb != 0; {
		from := popLSB(&bb)
		targets := attacks.RookAttacksOccupied(from, occupied) & ^ownPieces
		addTargets(from, Rook, targets, enemyPieces, pos, ml)
	}
}

func generateQueenMoves(pos *board.Position, color attacks.Color, ml *MoveList) {
	var queens, ownPieces, enemyPieces uint64
	if color == attacks.White {
		queens, ownPieces, enemyPieces = pos.WhiteQueen, pos.WhitePieces, pos.BlackPieces
	} else {
		queens, ownPieces, enemyPieces = pos.BlackQueen, pos.BlackPieces, pos.WhitePieces
	}
	occupied := pos.Occupied
	for bb := queens; bb != 0; {
		from := popLSB(&bb)
		targets := attacks.QueenAttacksOccupied(from, occupied) & ^ownPieces
		addTargets(from, Queen, targets, enemyPieces, pos, ml)
	}
}

func generateKingMoves(pos *board.Position, color attacks.Color, ml *MoveList) {
	var king, ownPieces, enemyPieces uint64
	if color == attacks.White {
		king, ownPieces, enemyPieces = pos.WhiteKing, pos.WhitePieces, pos.BlackPieces
	} else {
		king, ownPieces, enemyPieces = pos.BlackKing, pos.BlackPieces, pos.WhitePieces
	}
	kingBB := king
	from := popLSB(&kingBB)
	targets := attacks.KingAttacks(from) & ^ownPieces
	addTargets(from, King, targets, enemyPieces, pos, ml)
}
