package movegen

import (
	"basicEngine/board"
	"testing"
)

func TestMakeUndoDoublePawnPush(t *testing.T) {
	pos := board.NewGame()
	before := *pos

	move := NewMove(board.E2, board.E4, Pawn, NoPiece, FlagDoublePawnPush)
	state := MakeMove(pos, move)

	if pos.WhitePawn&(uint64(1)<<board.E4) == 0 {
		t.Fatal("expected white pawn on E4 after E2-E4")
	}
	if pos.WhitePawn&(uint64(1)<<board.E2) != 0 {
		t.Fatal("expected white pawn removed from E2")
	}
	if pos.EnPassantSquare != board.E3 {
		t.Fatalf("expected en-passant square E3 (%d), got %d", board.E3, pos.EnPassantSquare)
	}
	if pos.SideToMove != 1 {
		t.Fatalf("expected side to move = black (1), got %d", pos.SideToMove)
	}

	UndoMove(pos, state)
	if *pos != before {
		t.Fatal("position mismatch after undoing double pawn push")
	}
}

func TestMakeUndoCapture(t *testing.T) {
	pos := &board.Position{
		WhiteKnight: uint64(1) << board.F3,
		BlackPawn:   uint64(1) << board.E5,
		SideToMove:  0,
	}
	pos.UpdateOccupancy()
	before := *pos

	move := NewMove(board.F3, board.E5, Knight, Pawn, FlagCapture)
	state := MakeMove(pos, move)

	if pos.WhiteKnight&(uint64(1)<<board.E5) == 0 {
		t.Fatal("expected white knight on E5 after capture")
	}
	if pos.BlackPawn&(uint64(1)<<board.E5) != 0 {
		t.Fatal("expected captured black pawn removed from E5")
	}

	UndoMove(pos, state)
	if *pos != before {
		t.Fatal("position mismatch after undoing capture")
	}
}

func TestMakeUndoPromotion(t *testing.T) {
	pos := &board.Position{
		WhitePawn:  uint64(1) << board.E7,
		SideToMove: 0,
	}
	pos.UpdateOccupancy()
	before := *pos

	move := NewMove(board.E7, board.E8, Pawn, NoPiece, FlagPromoQueen)
	state := MakeMove(pos, move)

	if pos.WhitePawn&(uint64(1)<<board.E7) != 0 {
		t.Fatal("expected pawn removed from E7 after promotion")
	}
	if pos.WhiteQueen&(uint64(1)<<board.E8) == 0 {
		t.Fatal("expected promoted queen on E8")
	}

	UndoMove(pos, state)
	if *pos != before {
		t.Fatal("position mismatch after undoing promotion")
	}
}

func TestMakeUndoEnPassant(t *testing.T) {
	pos := &board.Position{
		WhitePawn:       uint64(1) << board.E5,
		BlackPawn:       uint64(1) << board.D5,
		EnPassantSquare: board.D6,
		SideToMove:      0,
	}
	pos.UpdateOccupancy()
	before := *pos

	move := NewMove(board.E5, board.D6, Pawn, Pawn, FlagEnPassant)
	state := MakeMove(pos, move)

	if pos.WhitePawn&(uint64(1)<<board.D6) == 0 {
		t.Fatal("expected white pawn on D6 after en-passant")
	}
	if pos.BlackPawn&(uint64(1)<<board.D5) != 0 {
		t.Fatal("expected captured black pawn removed from D5")
	}

	UndoMove(pos, state)
	if *pos != before {
		t.Fatal("position mismatch after undoing en-passant")
	}
}

func TestMakeUndoKingSideCastle(t *testing.T) {
	pos := &board.Position{
		WhiteKing:      uint64(1) << board.E1,
		WhiteRook:      uint64(1) << board.H1,
		BlackKing:      uint64(1) << board.E8,
		CastlingRights: board.CastleWhiteKingSide,
		EnPassantSquare: -1,
		SideToMove:     0,
	}
	pos.UpdateOccupancy()
	before := *pos

	move := NewMove(board.E1, board.G1, King, NoPiece, FlagKingSideCastle)
	state := MakeMove(pos, move)

	if pos.WhiteKing&(uint64(1)<<board.G1) == 0 {
		t.Fatal("expected white king on G1 after castling")
	}
	if pos.WhiteRook&(uint64(1)<<board.F1) == 0 {
		t.Fatal("expected white rook on F1 after castling")
	}
	if pos.CastlingRights&board.CastleWhiteKingSide != 0 {
		t.Fatal("expected white kingside castling right cleared after castling")
	}

	UndoMove(pos, state)
	if *pos != before {
		t.Fatal("position mismatch after undoing castling")
	}
}

func TestMakeUndoUpdatesOccupancyConsistency(t *testing.T) {
	pos := board.NewGame()
	move := NewMove(board.E2, board.E4, Pawn, NoPiece, FlagDoublePawnPush)

	state := MakeMove(pos, move)

	white := pos.WhitePawn | pos.WhiteKnight | pos.WhiteBishop | pos.WhiteRook | pos.WhiteQueen | pos.WhiteKing
	black := pos.BlackPawn | pos.BlackKnight | pos.BlackBishop | pos.BlackRook | pos.BlackQueen | pos.BlackKing
	if pos.WhitePieces != white {
		t.Fatal("white occupancy aggregate out of sync after make move")
	}
	if pos.BlackPieces != black {
		t.Fatal("black occupancy aggregate out of sync after make move")
	}
	if pos.Occupied != (white | black) {
		t.Fatal("occupied aggregate out of sync after make move")
	}

	UndoMove(pos, state)

	white = pos.WhitePawn | pos.WhiteKnight | pos.WhiteBishop | pos.WhiteRook | pos.WhiteQueen | pos.WhiteKing
	black = pos.BlackPawn | pos.BlackKnight | pos.BlackBishop | pos.BlackRook | pos.BlackQueen | pos.BlackKing
	if pos.WhitePieces != white {
		t.Fatal("white occupancy aggregate out of sync after undo")
	}
	if pos.BlackPieces != black {
		t.Fatal("black occupancy aggregate out of sync after undo")
	}
	if pos.Occupied != (white | black) {
		t.Fatal("occupied aggregate out of sync after undo")
	}
}
