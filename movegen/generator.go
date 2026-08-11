package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

// GenerateMoves returns all pseudo-legal moves for the given color.
// The caller must ensure pos.UpdateOccupancy() has been called after the
// last board modification; GenerateMoves calls it again as a safety net.
func GenerateMoves(pos *board.Position, color attacks.Color) MoveList {
	pos.UpdateOccupancy()

	var ml MoveList

	if color == attacks.White {
		generateWhitePawnMoves(pos, &ml)
	} else {
		generateBlackPawnMoves(pos, &ml)
	}

	generateKnightMoves(pos, color, &ml)
	generateBishopMoves(pos, color, &ml)
	generateRookMoves(pos, color, &ml)
	generateQueenMoves(pos, color, &ml)
	generateKingMoves(pos, color, &ml)
	generateCastlingMoves(pos, color, &ml)

	return ml
}
