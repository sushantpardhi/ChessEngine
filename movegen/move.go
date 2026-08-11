package movegen

import "math/bits"

// Piece type constants used in move encoding.
const (
	NoPiece uint32 = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
)

// Move flag constants (4-bit field in bits 20-23 of a Move).
//
// Encoding:
//
//	 0  quiet move
//	 1  double pawn push
//	 2  kingside castle
//	 3  queenside castle
//	 4  capture
//	 5  en passant capture
//	 8  promotion to knight  (quiet)
//	 9  promotion to bishop  (quiet)
//	10  promotion to rook    (quiet)
//	11  promotion to queen   (quiet)
//	12  promotion to knight  (capture)
//	13  promotion to bishop  (capture)
//	14  promotion to rook    (capture)
//	15  promotion to queen   (capture)
const (
	FlagQuiet           uint32 = 0
	FlagDoublePawnPush  uint32 = 1
	FlagKingSideCastle  uint32 = 2
	FlagQueenSideCastle uint32 = 3
	FlagCapture         uint32 = 4
	FlagEnPassant       uint32 = 5
	FlagPromoKnight     uint32 = 8
	FlagPromoBishop     uint32 = 9
	FlagPromoRook       uint32 = 10
	FlagPromoQueen      uint32 = 11
	FlagPromoCaptKnight uint32 = 12
	FlagPromoCaptBishop uint32 = 13
	FlagPromoCaptRook   uint32 = 14
	FlagPromoCaptQueen  uint32 = 15
)

// Move is a packed 32-bit value encoding all information about one chess move.
//
//	bits  0- 5 : from square    (0..63)
//	bits  6-11 : to square      (0..63)
//	bits 12-15 : moving piece   (Pawn..King)
//	bits 16-19 : captured piece (NoPiece if not a capture)
//	bits 20-23 : flags          (see Flag* constants)
type Move uint32

// NewMove packs all move fields into a Move value.
func NewMove(from, to int, piece, captured, flags uint32) Move {
	return Move(uint32(from) | uint32(to)<<6 | piece<<12 | captured<<16 | flags<<20)
}

func (m Move) From() int        { return int(m & 0x3F) }
func (m Move) To() int          { return int((m >> 6) & 0x3F) }
func (m Move) Piece() uint32    { return uint32((m >> 12) & 0xF) }
func (m Move) Captured() uint32 { return uint32((m >> 16) & 0xF) }
func (m Move) Flags() uint32    { return uint32(m >> 20) }
func (m Move) IsCapture() bool {
	f := m.Flags()
	return f == FlagCapture || f == FlagEnPassant || f >= FlagPromoCaptKnight
}
func (m Move) IsPromotion() bool { return m.Flags() >= FlagPromoKnight }
func (m Move) IsCastle() bool {
	f := m.Flags()
	return f == FlagKingSideCastle || f == FlagQueenSideCastle
}

// MaxMoves is the maximum number of pseudo-legal moves from any chess position.
const MaxMoves = 256

// MoveList holds all pseudo-legal moves generated for a position.
type MoveList struct {
	Moves [MaxMoves]Move
	Count int
}

// Add appends a move to the list.
func (ml *MoveList) Add(move Move) {
	ml.Moves[ml.Count] = move
	ml.Count++
}

// popLSB returns the index of the least significant set bit and clears it.
func popLSB(bb *uint64) int {
	sq := bits.TrailingZeros64(*bb)
	*bb &= *bb - 1
	return sq
}
