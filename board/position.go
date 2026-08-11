package board

type Position struct {
	WhitePawn   uint64
	WhiteKnight uint64
	WhiteBishop uint64
	WhiteRook   uint64
	WhiteQueen  uint64
	WhiteKing   uint64

	BlackPawn   uint64
	BlackKnight uint64
	BlackBishop uint64
	BlackRook   uint64
	BlackQueen  uint64
	BlackKing   uint64

	WhitePieces uint64
	BlackPieces uint64
	Occupied    uint64

	// EnPassantSquare is the target square for an en passant capture, or -1 if none.
	EnPassantSquare int
	// CastlingRights is a bitmask of remaining castling rights.
	CastlingRights uint8
	// SideToMove is 0 for White and 1 for Black.
	SideToMove uint8
}
