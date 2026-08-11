package uci

import (
	"testing"

	"basicEngine/board"
	"basicEngine/movegen"
)

func TestPositionStartpos(t *testing.T) {
	u := NewUCI()
	u.cmdPosition([]string{"startpos"})

	if u.position == nil {
		t.Fatal("expected position to be set")
	}

	moves := movegen.GenerateLegalMoves(u.position, 0)
	if moves.Count != 20 {
		t.Fatalf("expected 20 legal moves from startpos, got %d", moves.Count)
	}
}

func TestPositionFEN(t *testing.T) {
	u := NewUCI()
	u.cmdPosition([]string{"fen", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR", "w", "KQkq", "-"})

	if u.position == nil {
		t.Fatal("expected position to be set")
	}

	moves := movegen.GenerateLegalMoves(u.position, 0)
	if moves.Count != 20 {
		t.Fatalf("expected 20 legal moves from start position, got %d", moves.Count)
	}
}

func TestGoDepth(t *testing.T) {
	u := NewUCI()
	u.cmdPosition([]string{"startpos"})

	// Just verify it doesn't panic
	u.cmdGo([]string{"depth", "2"})
}

func TestAlgebraicConversion(t *testing.T) {
	// Test moveToAlgebraic
	pos := board.NewGame()
	moves := movegen.GenerateLegalMoves(pos, 0)

	if moves.Count > 0 {
		move := moves.Moves[0]
		algebraic := moveToAlgebraic(move)
		if len(algebraic) != 4 {
			t.Fatalf("expected 4-char algebraic move, got %s", algebraic)
		}
	}
}
