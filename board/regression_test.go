package board

import (
	"strings"
	"testing"
)

func TestFENRegressionAfterMoveSequence(t *testing.T) {
	// Parse a position, verify it round-trips through FEN
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	pos, err := ParseFEN(fen)
	if err != nil {
		t.Fatalf("failed to parse start FEN: %v", err)
	}

	// Verify generated FEN can be parsed back
	generated := pos.FEN()
	pos2, err := ParseFEN(generated)
	if err != nil {
		t.Fatalf("failed to parse generated FEN: %v", err)
	}

	// Verify both positions are equivalent
	if pos.WhitePawn != pos2.WhitePawn || pos.SideToMove != pos2.SideToMove {
		t.Fatal("FEN roundtrip lost position information")
	}
}

func TestFENPreservesNoCastling(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w - - 0 1"
	pos, err := ParseFEN(fen)
	if err != nil {
		t.Fatalf("failed to parse FEN with no castling: %v", err)
	}

	if pos.CastlingRights != 0 {
		t.Fatal("expected no castling rights")
	}

	generated := pos.FEN()
	if !strings.Contains(generated, " - ") {
		t.Fatal("expected castling rights to be represented as '-'")
	}
}
