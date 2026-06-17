package board

import "fmt"

// PrintBitboard prints a bitboard in a human-readable format.
func PrintBoard(p *Position) {
	for rank := 7; rank >= 0; rank-- {
		for file := 0; file < 8; file++ {

			square := rank*8 + file
			mask := uint64(1) << square

			switch {
			case p.WhitePawn&mask != 0:
				fmt.Print("P ")
			case p.WhiteKnight&mask != 0:
				fmt.Print("N ")
			case p.WhiteBishop&mask != 0:
				fmt.Print("B ")
			case p.WhiteRook&mask != 0:
				fmt.Print("R ")
			case p.WhiteQueen&mask != 0:
				fmt.Print("Q ")
			case p.WhiteKing&mask != 0:
				fmt.Print("K ")

			case p.BlackPawn&mask != 0:
				fmt.Print("p ")
			case p.BlackKnight&mask != 0:
				fmt.Print("n ")
			case p.BlackBishop&mask != 0:
				fmt.Print("b ")
			case p.BlackRook&mask != 0:
				fmt.Print("r ")
			case p.BlackQueen&mask != 0:
				fmt.Print("q ")
			case p.BlackKing&mask != 0:
				fmt.Print("k ")

			default:
				fmt.Print(". ")
			}
		}
		fmt.Println()
	}
}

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
}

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

	p.UpdateOccupancy()

	return p
}
