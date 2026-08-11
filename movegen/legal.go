package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"math/bits"
)

// GenerateLegalMoves returns legal moves by filtering pseudo-legal moves
// that would leave the moving side's king in check.
func GenerateLegalMoves(pos *board.Position, color attacks.Color) MoveList {
	pseudo := GenerateMoves(pos, color)
	var legal MoveList

	for i := 0; i < pseudo.Count; i++ {
		move := pseudo.Moves[i]
		state := MakeMove(pos, move)

		if !isKingInCheck(pos, color) {
			legal.Add(move)
		}

		UndoMove(pos, state)
	}

	return legal
}

// IsInCheck reports whether the given side's king is currently attacked.
func IsInCheck(pos *board.Position, color attacks.Color) bool {
	return isKingInCheck(pos, color)
}

func isKingInCheck(pos *board.Position, color attacks.Color) bool {
	kingSquare := kingSquare(pos, color)
	if kingSquare < 0 {
		return true
	}

	if color == attacks.White {
		return attacks.IsSquareAttacked(kingSquare, pos, attacks.Black)
	}
	return attacks.IsSquareAttacked(kingSquare, pos, attacks.White)
}

func kingSquare(pos *board.Position, color attacks.Color) int {
	var kingBB uint64
	if color == attacks.White {
		kingBB = pos.WhiteKing
	} else {
		kingBB = pos.BlackKing
	}

	if kingBB == 0 {
		return -1
	}

	return bits.TrailingZeros64(kingBB)
}
