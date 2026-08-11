package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"testing"
)

func hasMove(ml MoveList, from, to int, flags uint32) bool {
	for i := 0; i < ml.Count; i++ {
		m := ml.Moves[i]
		if m.From() == from && m.To() == to && m.Flags() == flags {
			return true
		}
	}
	return false
}

func TestGenerateLegalMovesStartingPosition(t *testing.T) {
	pos := board.NewGame()
	legal := GenerateLegalMoves(pos, attacks.White)

	if legal.Count != 20 {
		t.Fatalf("white legal moves from start: got %d want 20", legal.Count)
	}
}

func TestGenerateLegalMovesFiltersSelfCheck(t *testing.T) {
	pos := &board.Position{
		WhiteKing:  uint64(1) << board.E1,
		WhiteRook:  uint64(1) << board.A1,
		BlackRook:  uint64(1) << board.E8,
		BlackKing:  uint64(1) << board.A8,
		SideToMove: 0,
	}
	pos.UpdateOccupancy()

	pseudo := GenerateMoves(pos, attacks.White)
	legal := GenerateLegalMoves(pos, attacks.White)

	if pseudo.Count <= legal.Count {
		t.Fatalf("expected some pseudo moves to be filtered (pseudo=%d legal=%d)", pseudo.Count, legal.Count)
	}

	if legal.Count != 4 {
		t.Fatalf("expected exactly 4 legal king escape moves, got %d", legal.Count)
	}

	for i := 0; i < legal.Count; i++ {
		move := legal.Moves[i]
		if move.Piece() != King {
			t.Fatalf("expected only king moves while in check, got piece %d", move.Piece())
		}
	}
}

func TestGenerateLegalMovesRestoresPosition(t *testing.T) {
	pos := &board.Position{
		WhiteKing:       uint64(1) << board.E1,
		WhiteQueen:      uint64(1) << board.D1,
		BlackKing:       uint64(1) << board.E8,
		BlackRook:       uint64(1) << board.D8,
		EnPassantSquare: -1,
		SideToMove:      0,
	}
	pos.UpdateOccupancy()
	before := *pos

	_ = GenerateLegalMoves(pos, attacks.White)

	if *pos != before {
		t.Fatal("position mutated by GenerateLegalMoves")
	}
}

func TestIsInCheck(t *testing.T) {
	pos := &board.Position{
		WhiteKing: uint64(1) << board.E1,
		BlackRook: uint64(1) << board.E8,
		BlackKing: uint64(1) << board.A8,
	}
	pos.UpdateOccupancy()

	if !IsInCheck(pos, attacks.White) {
		t.Fatal("expected white king to be in check")
	}
	if IsInCheck(pos, attacks.Black) {
		t.Fatal("expected black king to be safe")
	}
}

func TestGenerateLegalMovesHandlesPinnedPieces(t *testing.T) {
	pos := &board.Position{
		WhiteKing:   uint64(1) << board.E1,
		WhiteKnight: uint64(1) << board.E2,
		BlackRook:   uint64(1) << board.E8,
		BlackKing:   uint64(1) << board.A8,
		SideToMove:  0,
	}
	pos.UpdateOccupancy()

	pseudo := GenerateMoves(pos, attacks.White)
	legal := GenerateLegalMoves(pos, attacks.White)

	hasPseudoKnight := false
	hasLegalKnight := false
	for i := 0; i < pseudo.Count; i++ {
		if pseudo.Moves[i].Piece() == Knight {
			hasPseudoKnight = true
			break
		}
	}
	for i := 0; i < legal.Count; i++ {
		if legal.Moves[i].Piece() == Knight {
			hasLegalKnight = true
			break
		}
	}

	if !hasPseudoKnight {
		t.Fatal("expected pseudo generator to include pinned knight moves")
	}
	if hasLegalKnight {
		t.Fatal("expected legal generator to filter pinned knight moves")
	}
}

func TestGenerateLegalMovesValidatesCastling(t *testing.T) {
	pos := &board.Position{
		WhiteKing:       uint64(1) << board.E1,
		WhiteRook:       uint64(1) << board.H1,
		BlackRook:       uint64(1) << board.F8,
		BlackKing:       uint64(1) << board.A8,
		CastlingRights:  board.CastleWhiteKingSide,
		EnPassantSquare: -1,
		SideToMove:      0,
	}
	pos.UpdateOccupancy()

	legal := GenerateLegalMoves(pos, attacks.White)
	if hasMove(legal, board.E1, board.G1, FlagKingSideCastle) {
		t.Fatal("castling should be illegal when transit square is attacked")
	}
}

func TestGenerateLegalMovesValidatesEnPassantKingSafety(t *testing.T) {
	pos := &board.Position{
		WhiteKing:       uint64(1) << board.E1,
		WhitePawn:       uint64(1) << board.E5,
		BlackPawn:       uint64(1) << board.D5,
		BlackRook:       uint64(1) << board.E8,
		BlackKing:       uint64(1) << board.A8,
		EnPassantSquare: board.D6,
		SideToMove:      0,
	}
	pos.UpdateOccupancy()

	pseudo := GenerateMoves(pos, attacks.White)
	if !hasMove(pseudo, board.E5, board.D6, FlagEnPassant) {
		t.Fatal("expected pseudo moves to include en-passant")
	}

	legal := GenerateLegalMoves(pos, attacks.White)
	if hasMove(legal, board.E5, board.D6, FlagEnPassant) {
		t.Fatal("expected legal generator to remove en-passant exposing check")
	}
}
