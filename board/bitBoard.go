package board

// UpdateOccupancy updates the occupancy bitboards based on the individual piece bitboards.
// This function should be called whenever a piece is moved, captured, or added to the position to ensure that the occupancy bitboards are accurate and reflect the current state of the board.
func (p *Position) UpdateOccupancy() {

	p.WhitePieces =
		p.WhitePawn |
			p.WhiteKnight |
			p.WhiteBishop |
			p.WhiteRook |
			p.WhiteQueen |
			p.WhiteKing

	p.BlackPieces =
		p.BlackPawn |
			p.BlackKnight |
			p.BlackBishop |
			p.BlackRook |
			p.BlackQueen |
			p.BlackKing

	p.Occupied =
		p.WhitePieces |
			p.BlackPieces
}

// NewGame initializes a new chess position with the standard starting position of all pieces on the board.
// It sets up the bitboards for white and black pieces according to their initial placements and then updates the occupancy bitboards to reflect the current state of the board. This function can be used to start a new game or reset the board to its initial configuration.
func NewGame() *Position {
	p := &Position{}

	// White Pawns
	p.WhitePawn =
		(1 << A2) |
			(1 << B2) |
			(1 << C2) |
			(1 << D2) |
			(1 << E2) |
			(1 << F2) |
			(1 << G2) |
			(1 << H2)

	// White Rooks
	p.WhiteRook = (1 << A1) | (1 << H1)

	// White Knights
	p.WhiteKnight = (1 << B1) | (1 << G1)

	// White Bishops
	p.WhiteBishop = (1 << C1) | (1 << F1)

	// White Queen
	p.WhiteQueen = (1 << D1)

	// White King
	p.WhiteKing = (1 << E1)

	// Black Pawns
	p.BlackPawn =
		(1 << A7) |
			(1 << B7) |
			(1 << C7) |
			(1 << D7) |
			(1 << E7) |
			(1 << F7) |
			(1 << G7) |
			(1 << H7)

	// Black Rooks
	p.BlackRook = (1 << A8) | (1 << H8)

	// Black Knights
	p.BlackKnight = (1 << B8) | (1 << G8)

	// Black Bishops
	p.BlackBishop = (1 << C8) | (1 << F8)

	// Black Queen
	p.BlackQueen = (1 << D8)

	// Black King
	p.BlackKing = (1 << E8)

	p.EnPassantSquare = -1
	p.CastlingRights = CastleWhiteKingSide | CastleWhiteQueenSide | CastleBlackKingSide | CastleBlackQueenSide
	p.SideToMove = 0

	p.UpdateOccupancy()

	return p
}
