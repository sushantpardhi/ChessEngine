package movegen

import "basicEngine/board"

// PositionState stores a full snapshot needed to undo a move.
//
// This is intentionally simple and robust for a basic engine: we copy the
// entire position before each move and restore it on undo.
type PositionState struct {
	Position board.Position
	Move     Move
}

// MakeMove applies a pseudo-legal move to the position and returns a snapshot
// that can be passed to UndoMove.
func MakeMove(pos *board.Position, move Move) PositionState {
	state := PositionState{Position: *pos, Move: move}

	side := pos.SideToMove
	from := move.From()
	to := move.To()
	piece := move.Piece()
	flag := move.Flags()

	fromBit := uint64(1) << from
	toBit := uint64(1) << to

	// Clear previous EP square unless a double push sets a new one below.
	pos.EnPassantSquare = -1

	// Handle captures before adding the moved piece to its destination.
	if flag == FlagEnPassant {
		if side == 0 {
			removePiece(pos, 1, Pawn, to-8)
		} else {
			removePiece(pos, 0, Pawn, to+8)
		}
	} else if move.IsCapture() {
		removePiece(pos, side^1, move.Captured(), to)
	}

	// Move the piece (or handle promotion/castling specifics).
	switch {
	case flag == FlagKingSideCastle:
		if side == 0 {
			removePieceBit(pos, 0, King, fromBit)
			addPieceBit(pos, 0, King, toBit)
			removePiece(pos, 0, Rook, board.H1)
			addPiece(pos, 0, Rook, board.F1)
		} else {
			removePieceBit(pos, 1, King, fromBit)
			addPieceBit(pos, 1, King, toBit)
			removePiece(pos, 1, Rook, board.H8)
			addPiece(pos, 1, Rook, board.F8)
		}
	case flag == FlagQueenSideCastle:
		if side == 0 {
			removePieceBit(pos, 0, King, fromBit)
			addPieceBit(pos, 0, King, toBit)
			removePiece(pos, 0, Rook, board.A1)
			addPiece(pos, 0, Rook, board.D1)
		} else {
			removePieceBit(pos, 1, King, fromBit)
			addPieceBit(pos, 1, King, toBit)
			removePiece(pos, 1, Rook, board.A8)
			addPiece(pos, 1, Rook, board.D8)
		}
	case move.IsPromotion():
		removePieceBit(pos, side, Pawn, fromBit)
		addPieceBit(pos, side, promotionPieceFromFlag(flag), toBit)
	default:
		removePieceBit(pos, side, piece, fromBit)
		addPieceBit(pos, side, piece, toBit)
	}

	// Update castling rights after piece movement/captures.
	updateCastlingRights(pos, side, piece, from, to, move)

	// Set EP target square after a double pawn push.
	if flag == FlagDoublePawnPush {
		if side == 0 {
			pos.EnPassantSquare = from + 8
		} else {
			pos.EnPassantSquare = from - 8
		}
	}

	// Toggle side-to-move and recompute occupancy bitboards.
	pos.SideToMove ^= 1
	pos.UpdateOccupancy()

	return state
}

// UndoMove restores the exact previous position snapshot.
func UndoMove(pos *board.Position, state PositionState) {
	*pos = state.Position
}

func promotionPieceFromFlag(flag uint32) uint32 {
	switch flag {
	case FlagPromoKnight, FlagPromoCaptKnight:
		return Knight
	case FlagPromoBishop, FlagPromoCaptBishop:
		return Bishop
	case FlagPromoRook, FlagPromoCaptRook:
		return Rook
	case FlagPromoQueen, FlagPromoCaptQueen:
		return Queen
	default:
		return Queen
	}
}

func updateCastlingRights(pos *board.Position, side uint8, piece uint32, from, to int, move Move) {
	// Moving side king/rook rights.
	if side == 0 {
		if piece == King {
			pos.CastlingRights &^= board.CastleWhiteKingSide | board.CastleWhiteQueenSide
		} else if piece == Rook {
			if from == board.H1 {
				pos.CastlingRights &^= board.CastleWhiteKingSide
			}
			if from == board.A1 {
				pos.CastlingRights &^= board.CastleWhiteQueenSide
			}
		}
	} else {
		if piece == King {
			pos.CastlingRights &^= board.CastleBlackKingSide | board.CastleBlackQueenSide
		} else if piece == Rook {
			if from == board.H8 {
				pos.CastlingRights &^= board.CastleBlackKingSide
			}
			if from == board.A8 {
				pos.CastlingRights &^= board.CastleBlackQueenSide
			}
		}
	}

	// Captured side rook rights (including promotion captures).
	if move.IsCapture() {
		if to == board.H1 {
			pos.CastlingRights &^= board.CastleWhiteKingSide
		}
		if to == board.A1 {
			pos.CastlingRights &^= board.CastleWhiteQueenSide
		}
		if to == board.H8 {
			pos.CastlingRights &^= board.CastleBlackKingSide
		}
		if to == board.A8 {
			pos.CastlingRights &^= board.CastleBlackQueenSide
		}
	}
}

func addPiece(pos *board.Position, side uint8, piece uint32, square int) {
	addPieceBit(pos, side, piece, uint64(1)<<square)
}

func removePiece(pos *board.Position, side uint8, piece uint32, square int) {
	removePieceBit(pos, side, piece, uint64(1)<<square)
}

func addPieceBit(pos *board.Position, side uint8, piece uint32, bit uint64) {
	if side == 0 {
		switch piece {
		case Pawn:
			pos.WhitePawn |= bit
		case Knight:
			pos.WhiteKnight |= bit
		case Bishop:
			pos.WhiteBishop |= bit
		case Rook:
			pos.WhiteRook |= bit
		case Queen:
			pos.WhiteQueen |= bit
		case King:
			pos.WhiteKing |= bit
		}
		return
	}

	switch piece {
	case Pawn:
		pos.BlackPawn |= bit
	case Knight:
		pos.BlackKnight |= bit
	case Bishop:
		pos.BlackBishop |= bit
	case Rook:
		pos.BlackRook |= bit
	case Queen:
		pos.BlackQueen |= bit
	case King:
		pos.BlackKing |= bit
	}
}

func removePieceBit(pos *board.Position, side uint8, piece uint32, bit uint64) {
	if side == 0 {
		switch piece {
		case Pawn:
			pos.WhitePawn &^= bit
		case Knight:
			pos.WhiteKnight &^= bit
		case Bishop:
			pos.WhiteBishop &^= bit
		case Rook:
			pos.WhiteRook &^= bit
		case Queen:
			pos.WhiteQueen &^= bit
		case King:
			pos.WhiteKing &^= bit
		}
		return
	}

	switch piece {
	case Pawn:
		pos.BlackPawn &^= bit
	case Knight:
		pos.BlackKnight &^= bit
	case Bishop:
		pos.BlackBishop &^= bit
	case Rook:
		pos.BlackRook &^= bit
	case Queen:
		pos.BlackQueen &^= bit
	case King:
		pos.BlackKing &^= bit
	}
}
