package movegen
	

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"testing"
)

// TestStartingPositionMoveCount verifies white and black both have exactly
// 20 pseudo-legal moves from the standard starting position.
func TestStartingPositionMoveCount(t *testing.T) {
	pos := board.NewGame()

	whiteMoves := GenerateMoves(pos, attacks.White)
	if whiteMoves.Count != 20 {
		t.Fatalf("white starting moves: got %d want 20", whiteMoves.Count)
	}

	blackMoves := GenerateMoves(pos, attacks.Black)
	if blackMoves.Count != 20 {
		t.Fatalf("black starting moves: got %d want 20", blackMoves.Count)
	}
}

// TestPawnSingleAndDoublePush verifies pushes for an isolated white pawn.
func TestPawnSingleAndDoublePush(t *testing.T) {
	pos := &board.Position{
		WhitePawn: uint64(1) << board.E2,
	}
	pos.UpdateOccupancy()

	ml := GenerateMoves(pos, attacks.White)

	// Expected: E2-E3 (quiet) and E2-E4 (double push)
	if ml.Count != 2 {
		t.Fatalf("isolated pawn on E2: got %d moves want 2", ml.Count)
	}
}

// TestPawnCaptures verifies a white pawn captures two enemies diagonally.
func TestPawnCaptures(t *testing.T) {
	pos := &board.Position{
		WhitePawn:   uint64(1) << board.D4,
		BlackKnight: (uint64(1) << board.C5) | (uint64(1) << board.E5),
	}
	pos.UpdateOccupancy()

	ml := GenerateMoves(pos, attacks.White)

	// Expected: D4-D5 (quiet), D4xC5 (capture), D4xE5 (capture) = 3 moves.
	if ml.Count != 3 {
		t.Fatalf("pawn with two capture targets: got %d moves want 3", ml.Count)
	}
}

// TestKnightMovesFromCenter verifies a knight on D4 has 8 moves.
func TestKnightMovesFromCenter(t *testing.T) {
	pos := &board.Position{
		WhiteKnight: uint64(1) << board.D4,
	}
	pos.UpdateOccupancy()

	ml := GenerateMoves(pos, attacks.White)
	if ml.Count != 8 {
		t.Fatalf("knight on D4: got %d moves want 8", ml.Count)
	}
}

// TestCastlingNotAvailableInStartingPosition ensures neither side can castle
// from the starting position because the back-rank pieces block the path.
func TestCastlingNotAvailableInStartingPosition(t *testing.T) {
	pos := board.NewGame()
	ml := GenerateMoves(pos, attacks.White)

	for i := 0; i < ml.Count; i++ {
		m := ml.Moves[i]
		if m.IsCastle() {
			t.Fatalf("unexpected castling move in starting position")
		}
	}
}

// TestEnPassantCapture verifies a white pawn can capture en passant.
func TestEnPassantCapture(t *testing.T) {
	// White pawn on E5, black pawn just double-pushed to D5 (EP square = D6 = 43).
	pos := &board.Position{
		WhitePawn:       uint64(1) << board.E5,
		BlackPawn:       uint64(1) << board.D5,
		EnPassantSquare: board.D6,
	}
	pos.UpdateOccupancy()

	ml := GenerateMoves(pos, attacks.White)

	hasEP := false
	for i := 0; i < ml.Count; i++ {
		if ml.Moves[i].Flags() == FlagEnPassant {
			hasEP = true
		}
	}
	if !hasEP {
		t.Fatal("expected en passant capture move but none generated")
	}
}

// TestPromotionGeneratesFourMoves verifies that a white pawn on the 7th rank
// generates four promotion moves when it can push to the 8th rank.
func TestPromotionGeneratesFourMoves(t *testing.T) {
	pos := &board.Position{
		WhitePawn: uint64(1) << board.E7,
	}
	pos.UpdateOccupancy()

	ml := GenerateMoves(pos, attacks.White)

	// Exactly 4 promotion choices (Q/R/B/N).
	if ml.Count != 4 {
		t.Fatalf("pawn promotion from E7: got %d moves want 4", ml.Count)
	}
	for i := 0; i < ml.Count; i++ {
		if !ml.Moves[i].IsPromotion() {
			t.Fatalf("move %d is not flagged as a promotion", i)
		}
	}
}
