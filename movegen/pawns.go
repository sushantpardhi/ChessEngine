package movegen

import "basicEngine/board"

// File/rank masks used throughout pawn move generation.
const (
	notAFile uint64 = 0xFEFEFEFEFEFEFEFE // all squares except the A-file
	notHFile uint64 = 0x7F7F7F7F7F7F7F7F // all squares except the H-file
	rank1    uint64 = 0x00000000000000FF // squares  0- 7
	rank2    uint64 = 0x000000000000FF00 // squares  8-15
	rank3    uint64 = 0x0000000000FF0000 // squares 16-23
	rank6    uint64 = 0x0000FF0000000000 // squares 40-47
	rank7    uint64 = 0x00FF000000000000 // squares 48-55
	rank8    uint64 = 0xFF00000000000000 // squares 56-63
)

// generateWhitePawnMoves appends all pseudo-legal white pawn moves to ml.
func generateWhitePawnMoves(pos *board.Position, ml *MoveList) {
	pawns := pos.WhitePawn
	empty := ^pos.Occupied
	enemies := pos.BlackPieces

	// ── Pushes ─────────────────────────────────────────────────────────────
	singlePush := (pawns << 8) & empty
	// Double push: only pawns that can reach rank 3 via a single push.
	doublePush := ((singlePush & rank3) << 8) & empty

	// Single pushes — quiet (non-promotion)
	for bb := singlePush & ^rank8; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to-8, to, Pawn, NoPiece, FlagQuiet))
	}
	// Single pushes — promotions (pawn reaches rank 8)
	for bb := singlePush & rank8; bb != 0; {
		to := popLSB(&bb)
		from := to - 8
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoQueen))
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoRook))
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoBishop))
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoKnight))
	}
	// Double pushes
	for bb := doublePush; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to-16, to, Pawn, NoPiece, FlagDoublePawnPush))
	}

	// ── Captures ───────────────────────────────────────────────────────────
	// NW capture (+7): pawn not on A-file.
	nwCaptures := (pawns & notAFile) << 7 & enemies
	// NE capture (+9): pawn not on H-file.
	neCaptures := (pawns & notHFile) << 9 & enemies

	// NW captures — quiet promotions
	for bb := nwCaptures & rank8; bb != 0; {
		to := popLSB(&bb)
		cap := pieceAt(to, pos)
		from := to - 7
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptQueen))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptRook))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptBishop))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptKnight))
	}
	// NW captures — normal
	for bb := nwCaptures & ^rank8; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to-7, to, Pawn, pieceAt(to, pos), FlagCapture))
	}
	// NE captures — quiet promotions
	for bb := neCaptures & rank8; bb != 0; {
		to := popLSB(&bb)
		cap := pieceAt(to, pos)
		from := to - 9
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptQueen))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptRook))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptBishop))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptKnight))
	}
	// NE captures — normal
	for bb := neCaptures & ^rank8; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to-9, to, Pawn, pieceAt(to, pos), FlagCapture))
	}

	// ── En passant ─────────────────────────────────────────────────────────
	// EP square is on rank 6 (squares 40-47) for white.
	if pos.EnPassantSquare >= 0 {
		ep := pos.EnPassantSquare
		epBit := uint64(1) << ep
		// White pawn at ep-7 captures NW to ep (pawn must not be on A-file).
		if (epBit>>7)&notAFile&pos.WhitePawn != 0 {
			ml.Add(NewMove(ep-7, ep, Pawn, Pawn, FlagEnPassant))
		}
		// White pawn at ep-9 captures NE to ep (pawn must not be on H-file).
		if (epBit>>9)&notHFile&pos.WhitePawn != 0 {
			ml.Add(NewMove(ep-9, ep, Pawn, Pawn, FlagEnPassant))
		}
	}
}

// generateBlackPawnMoves appends all pseudo-legal black pawn moves to ml.
func generateBlackPawnMoves(pos *board.Position, ml *MoveList) {
	pawns := pos.BlackPawn
	empty := ^pos.Occupied
	enemies := pos.WhitePieces

	// ── Pushes ─────────────────────────────────────────────────────────────
	singlePush := (pawns >> 8) & empty
	// Double push: only pawns that reach rank 6 via a single push (started on rank 7).
	doublePush := ((singlePush & rank6) >> 8) & empty

	// Single pushes — quiet (non-promotion)
	for bb := singlePush & ^rank1; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to+8, to, Pawn, NoPiece, FlagQuiet))
	}
	// Single pushes — promotions (pawn reaches rank 1)
	for bb := singlePush & rank1; bb != 0; {
		to := popLSB(&bb)
		from := to + 8
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoQueen))
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoRook))
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoBishop))
		ml.Add(NewMove(from, to, Pawn, NoPiece, FlagPromoKnight))
	}
	// Double pushes
	for bb := doublePush; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to+16, to, Pawn, NoPiece, FlagDoublePawnPush))
	}

	// ── Captures ───────────────────────────────────────────────────────────
	// SW capture (-9): pawn not on A-file.
	swCaptures := (pawns & notAFile) >> 9 & enemies
	// SE capture (-7): pawn not on H-file.
	seCaptures := (pawns & notHFile) >> 7 & enemies

	// SW captures — promotion
	for bb := swCaptures & rank1; bb != 0; {
		to := popLSB(&bb)
		cap := pieceAt(to, pos)
		from := to + 9
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptQueen))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptRook))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptBishop))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptKnight))
	}
	// SW captures — normal
	for bb := swCaptures & ^rank1; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to+9, to, Pawn, pieceAt(to, pos), FlagCapture))
	}
	// SE captures — promotion
	for bb := seCaptures & rank1; bb != 0; {
		to := popLSB(&bb)
		cap := pieceAt(to, pos)
		from := to + 7
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptQueen))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptRook))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptBishop))
		ml.Add(NewMove(from, to, Pawn, cap, FlagPromoCaptKnight))
	}
	// SE captures — normal
	for bb := seCaptures & ^rank1; bb != 0; {
		to := popLSB(&bb)
		ml.Add(NewMove(to+7, to, Pawn, pieceAt(to, pos), FlagCapture))
	}

	// ── En passant ─────────────────────────────────────────────────────────
	// EP square is on rank 3 (squares 16-23) for black.
	if pos.EnPassantSquare >= 0 {
		ep := pos.EnPassantSquare
		epBit := uint64(1) << ep
		// Black pawn at ep+9 captures SW to ep (pawn must not be on A-file).
		if (epBit<<9)&notAFile&pos.BlackPawn != 0 {
			ml.Add(NewMove(ep+9, ep, Pawn, Pawn, FlagEnPassant))
		}
		// Black pawn at ep+7 captures SE to ep (pawn must not be on H-file).
		if (epBit<<7)&notHFile&pos.BlackPawn != 0 {
			ml.Add(NewMove(ep+7, ep, Pawn, Pawn, FlagEnPassant))
		}
	}
}
