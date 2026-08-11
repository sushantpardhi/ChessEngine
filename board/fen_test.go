package board

import (
	"testing"
)

func TestParseFENStartPosition(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	pos, err := ParseFEN(fen)
	if err != nil {
		t.Fatalf("failed to parse start position FEN: %v", err)
	}

	if pos.SideToMove != 0 {
		t.Fatal("expected white to move")
	}

	if pos.CastlingRights != (CastleWhiteKingSide | CastleWhiteQueenSide | CastleBlackKingSide | CastleBlackQueenSide) {
		t.Fatal("expected all castling rights")
	}

	if pos.EnPassantSquare != -1 {
		t.Fatal("expected no en passant square")
	}
}

func TestFENRoundtrip(t *testing.T) {
	startFEN := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	pos, err := ParseFEN(startFEN)
	if err != nil {
		t.Fatalf("failed to parse FEN: %v", err)
	}

	generated := pos.FEN()
	pos2, err := ParseFEN(generated)
	if err != nil {
		t.Fatalf("failed to parse generated FEN: %v", err)
	}

	if pos2.FEN() != generated {
		t.Fatalf("FEN roundtrip failed: %s != %s", generated, pos2.FEN())
	}
}

func TestParseFENWithEnPassant(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1"
	pos, err := ParseFEN(fen)
	if err != nil {
		t.Fatalf("failed to parse FEN with en passant: %v", err)
	}

	if pos.EnPassantSquare != E3 {
		t.Fatalf("expected en passant square E3 (%d), got %d", E3, pos.EnPassantSquare)
	}
}
