package board

// Define constants for each square on the chessboard using iota.
// The squares are labeled from A1 to H8, where A1 is the least significant bit (LSB) and H8 is the most significant bit (MSB).
// The squares are ordered in a way that A1 is 0, B1 is 1, ..., H8 is 63.
// This allows us to easily reference each square by its name in the code, and the corresponding bitboard representation can be used for various chess algorithms.
const (
	A1 = iota
	B1
	C1
	D1
	E1
	F1
	G1
	H1

	A2
	B2
	C2
	D2
	E2
	F2
	G2
	H2

	A3
	B3
	C3
	D3
	E3
	F3
	G3
	H3

	A4
	B4
	C4
	D4
	E4
	F4
	G4
	H4

	A5
	B5
	C5
	D5
	E5
	F5
	G5
	H5

	A6
	B6
	C6
	D6
	E6
	F6
	G6
	H6

	A7
	B7
	C7
	D7
	E7
	F7
	G7
	H7

	A8
	B8
	C8
	D8
	E8
	F8
	G8
	H8
)

// Castling rights bitmask constants.
const (
	CastleWhiteKingSide  uint8 = 1 << 0
	CastleWhiteQueenSide uint8 = 1 << 1
	CastleBlackKingSide  uint8 = 1 << 2
	CastleBlackQueenSide uint8 = 1 << 3
)
