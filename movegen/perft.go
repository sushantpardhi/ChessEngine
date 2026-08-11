package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

// Perft returns the number of legal leaf nodes from the current position
// at the specified depth.
func Perft(pos *board.Position, color attacks.Color, depth int) uint64 {
	if depth <= 0 {
		return 1
	}

	moves := GenerateLegalMoves(pos, color)
	if depth == 1 {
		return uint64(moves.Count)
	}

	var nodes uint64
	nextColor := oppositeColor(color)

	for i := 0; i < moves.Count; i++ {
		state := MakeMove(pos, moves.Moves[i])
		nodes += Perft(pos, nextColor, depth-1)
		UndoMove(pos, state)
	}

	return nodes
}

func oppositeColor(color attacks.Color) attacks.Color {
	if color == attacks.White {
		return attacks.Black
	}
	return attacks.White
}
