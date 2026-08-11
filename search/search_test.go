package search

import (
	"basicEngine/board"
	"testing"
)

func TestSearchReturnsMoveFromStart(t *testing.T) {
	pos := board.NewGame()
	engine := NewEngine()
	result := engine.Search(pos, 3)

	if result.BestMove == 0 {
		t.Fatal("expected non-zero best move from starting position")
	}
	if result.Nodes <= 0 {
		t.Fatal("expected positive node count")
	}
}

func TestSearchFindsWinningCapture(t *testing.T) {
	// White to move: rook on A1 can win a free queen on A8.
	pos := &board.Position{
		WhiteKing:       uint64(1) << board.E1,
		WhiteRook:       uint64(1) << board.A1,
		BlackKing:       uint64(1) << board.E8,
		BlackQueen:      uint64(1) << board.A8,
		EnPassantSquare: -1,
		SideToMove:      0,
	}
	pos.UpdateOccupancy()

	engine := NewEngine()
	result := engine.Search(pos, 3)

	if result.BestMove.From() != board.A1 || result.BestMove.To() != board.A8 {
		t.Fatalf("expected Rxa8 (A1->A8), got from %d to %d", result.BestMove.From(), result.BestMove.To())
	}
}
