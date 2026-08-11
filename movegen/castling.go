package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

// generateCastlingMoves appends legal castling moves to ml.
// Both the transit and destination squares of the king must be unattacked.
func generateCastlingMoves(pos *board.Position, color attacks.Color, ml *MoveList) {
	if color == attacks.White {
		generateWhiteCastlingMoves(pos, ml)
	} else {
		generateBlackCastlingMoves(pos, ml)
	}
}

func generateWhiteCastlingMoves(pos *board.Position, ml *MoveList) {
	occ := pos.Occupied

	// Kingside: F1 and G1 must be empty; E1, F1, G1 must not be attacked by black.
	if pos.CastlingRights&board.CastleWhiteKingSide != 0 {
		if occ&((uint64(1)<<board.F1)|(uint64(1)<<board.G1)) == 0 {
			if !attacks.IsSquareAttacked(board.E1, pos, attacks.Black) &&
				!attacks.IsSquareAttacked(board.F1, pos, attacks.Black) &&
				!attacks.IsSquareAttacked(board.G1, pos, attacks.Black) {
				ml.Add(NewMove(board.E1, board.G1, King, NoPiece, FlagKingSideCastle))
			}
		}
	}

	// Queenside: B1, C1, D1 must be empty; E1, D1, C1 must not be attacked by black.
	if pos.CastlingRights&board.CastleWhiteQueenSide != 0 {
		if occ&((uint64(1)<<board.B1)|(uint64(1)<<board.C1)|(uint64(1)<<board.D1)) == 0 {
			if !attacks.IsSquareAttacked(board.E1, pos, attacks.Black) &&
				!attacks.IsSquareAttacked(board.D1, pos, attacks.Black) &&
				!attacks.IsSquareAttacked(board.C1, pos, attacks.Black) {
				ml.Add(NewMove(board.E1, board.C1, King, NoPiece, FlagQueenSideCastle))
			}
		}
	}
}

func generateBlackCastlingMoves(pos *board.Position, ml *MoveList) {
	occ := pos.Occupied

	// Kingside: F8 and G8 must be empty; E8, F8, G8 must not be attacked by white.
	if pos.CastlingRights&board.CastleBlackKingSide != 0 {
		if occ&((uint64(1)<<board.F8)|(uint64(1)<<board.G8)) == 0 {
			if !attacks.IsSquareAttacked(board.E8, pos, attacks.White) &&
				!attacks.IsSquareAttacked(board.F8, pos, attacks.White) &&
				!attacks.IsSquareAttacked(board.G8, pos, attacks.White) {
				ml.Add(NewMove(board.E8, board.G8, King, NoPiece, FlagKingSideCastle))
			}
		}
	}

	// Queenside: B8, C8, D8 must be empty; E8, D8, C8 must not be attacked by white.
	if pos.CastlingRights&board.CastleBlackQueenSide != 0 {
		if occ&((uint64(1)<<board.B8)|(uint64(1)<<board.C8)|(uint64(1)<<board.D8)) == 0 {
			if !attacks.IsSquareAttacked(board.E8, pos, attacks.White) &&
				!attacks.IsSquareAttacked(board.D8, pos, attacks.White) &&
				!attacks.IsSquareAttacked(board.C8, pos, attacks.White) {
				ml.Add(NewMove(board.E8, board.C8, King, NoPiece, FlagQueenSideCastle))
			}
		}
	}
}
