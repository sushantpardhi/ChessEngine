package evaluate

import (
	"basicEngine/board"
	"testing"
)

func TestEvaluateStartPositionNearEqual(t *testing.T) {
	pos := board.NewGame()
	score := EvaluateFromWhite(pos)
	if score != 0 {
		t.Fatalf("expected start position to evaluate equal, got %d", score)
	}
}

func TestEvaluateMaterialAdvantage(t *testing.T) {
	pos := &board.Position{
		WhiteKing:       uint64(1) << board.E1,
		BlackKing:       uint64(1) << board.E8,
		WhiteQueen:      uint64(1) << board.D4,
		SideToMove:      0,
		EnPassantSquare: -1,
	}
	pos.UpdateOccupancy()

	if EvaluateFromWhite(pos) <= 0 {
		t.Fatalf("expected white to be better with extra queen")
	}
}

func TestEvaluateSideToMovePerspective(t *testing.T) {
	pos := &board.Position{
		WhiteKing:       uint64(1) << board.E1,
		BlackKing:       uint64(1) << board.E8,
		WhiteRook:       uint64(1) << board.A1,
		EnPassantSquare: -1,
	}
	pos.UpdateOccupancy()

	pos.SideToMove = 0
	whiteToMove := Evaluate(pos)
	pos.SideToMove = 1
	blackToMove := Evaluate(pos)

	if whiteToMove != -blackToMove {
		t.Fatalf("expected side-to-move evaluation symmetry, got %d and %d", whiteToMove, blackToMove)
	}
}
