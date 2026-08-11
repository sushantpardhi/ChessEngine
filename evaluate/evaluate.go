package evaluate

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/movegen"
	"math/bits"
)

const (
	maxPhase = 24

	doubledPawnPenaltyMG  = 10
	doubledPawnPenaltyEG  = 8
	isolatedPawnPenaltyMG = 12
	isolatedPawnPenaltyEG = 10
	passedPawnBonusMG     = 15
	passedPawnBonusEG     = 30

	kingRingAttackPenaltyMG = 8
	kingRingAttackPenaltyEG = 2
	kingShieldBonusMG       = 10

	mobilityBonusMG = 2
	mobilityBonusEG = 1

	openFileBonusMG     = 18
	openFileBonusEG     = 10
	semiOpenFileBonusMG = 10
	semiOpenFileBonusEG = 6
)

// Evaluate returns a score in centipawns from the side-to-move perspective.
// Positive means the current side is better.
func Evaluate(pos *board.Position) int {
	white, black := evaluateColor(pos, attacks.White), evaluateColor(pos, attacks.Black)
	raw := white - black
	if pos.SideToMove == 1 {
		return -raw
	}
	return raw
}

// EvaluateFromWhite returns a White-minus-Black score in centipawns.
func EvaluateFromWhite(pos *board.Position) int {
	white, black := evaluateColor(pos, attacks.White), evaluateColor(pos, attacks.Black)
	return white - black
}

type phaseScore struct {
	mg int
	eg int
}

func evaluateColor(pos *board.Position, color attacks.Color) int {
	pos.UpdateOccupancy()

	material := evaluateMaterialAndPST(pos, color)
	pawnStruct := evaluatePawnStructure(pos, color)
	kingSafety := evaluateKingSafety(pos, color)
	mobility := evaluateMobility(pos, color)
	passed := evaluatePassedPawns(pos, color)
	files := evaluateOpenSemiOpenFiles(pos, color)

	mg := material.mg + pawnStruct.mg + kingSafety.mg + mobility.mg + passed.mg + files.mg
	eg := material.eg + pawnStruct.eg + kingSafety.eg + mobility.eg + passed.eg + files.eg

	phase := gamePhase(pos)
	return (mg*phase + eg*(maxPhase-phase)) / maxPhase
}

func evaluateMaterialAndPST(pos *board.Position, color attacks.Color) phaseScore {
	pieces := pieceBitboardsByColor(pos, color)

	return phaseScore{
		mg: evalPieceSet(pieces[movegen.Pawn], movegen.Pawn, color, true) +
			evalPieceSet(pieces[movegen.Knight], movegen.Knight, color, true) +
			evalPieceSet(pieces[movegen.Bishop], movegen.Bishop, color, true) +
			evalPieceSet(pieces[movegen.Rook], movegen.Rook, color, true) +
			evalPieceSet(pieces[movegen.Queen], movegen.Queen, color, true) +
			evalPieceSet(pieces[movegen.King], movegen.King, color, true),
		eg: evalPieceSet(pieces[movegen.Pawn], movegen.Pawn, color, false) +
			evalPieceSet(pieces[movegen.Knight], movegen.Knight, color, false) +
			evalPieceSet(pieces[movegen.Bishop], movegen.Bishop, color, false) +
			evalPieceSet(pieces[movegen.Rook], movegen.Rook, color, false) +
			evalPieceSet(pieces[movegen.Queen], movegen.Queen, color, false) +
			evalPieceSet(pieces[movegen.King], movegen.King, color, false),
	}
}

func evalPieceSet(bb uint64, piece uint32, color attacks.Color, midgame bool) int {
	score := 0
	for bb != 0 {
		sq := popLSB(&bb)
		idx := sq
		if color == attacks.Black {
			idx = mirrorSquare(sq)
		}
		if midgame {
			score += mgPieceValue[piece] + pstValue(piece, idx, true)
		} else {
			score += egPieceValue[piece] + pstValue(piece, idx, false)
		}
	}
	return score
}

func pstValue(piece uint32, sq int, midgame bool) int {
	if midgame {
		switch piece {
		case movegen.Pawn:
			return mgPawnPST[sq]
		case movegen.Knight:
			return mgKnightPST[sq]
		case movegen.Bishop:
			return mgBishopPST[sq]
		case movegen.Rook:
			return mgRookPST[sq]
		case movegen.Queen:
			return mgQueenPST[sq]
		case movegen.King:
			return mgKingPST[sq]
		}
		return 0
	}

	switch piece {
	case movegen.Pawn:
		return egPawnPST[sq]
	case movegen.Knight:
		return egKnightPST[sq]
	case movegen.Bishop:
		return egBishopPST[sq]
	case movegen.Rook:
		return egRookPST[sq]
	case movegen.Queen:
		return egQueenPST[sq]
	case movegen.King:
		return egKingPST[sq]
	default:
		return 0
	}
}

func evaluatePawnStructure(pos *board.Position, color attacks.Color) phaseScore {
	pawns := pawnsByColor(pos, color)
	fileCounts := [8]int{}

	for bb := pawns; bb != 0; {
		sq := popLSB(&bb)
		fileCounts[sq%8]++
	}

	mg := 0
	eg := 0
	for file := 0; file < 8; file++ {
		if fileCounts[file] > 1 {
			extra := fileCounts[file] - 1
			mg -= extra * doubledPawnPenaltyMG
			eg -= extra * doubledPawnPenaltyEG
		}
	}

	for bb := pawns; bb != 0; {
		sq := popLSB(&bb)
		file := sq % 8
		left := file > 0 && fileCounts[file-1] > 0
		right := file < 7 && fileCounts[file+1] > 0
		if !left && !right {
			mg -= isolatedPawnPenaltyMG
			eg -= isolatedPawnPenaltyEG
		}
	}

	return phaseScore{mg: mg, eg: eg}
}

func evaluatePassedPawns(pos *board.Position, color attacks.Color) phaseScore {
	myPawns := pawnsByColor(pos, color)
	enemyPawns := pawnsByColor(pos, opposite(color))

	mg, eg := 0, 0
	for bb := myPawns; bb != 0; {
		sq := popLSB(&bb)
		if isPassedPawn(sq, color, enemyPawns) {
			rank := sq / 8
			advance := rank
			if color == attacks.Black {
				advance = 7 - rank
			}
			mg += passedPawnBonusMG + 3*advance
			eg += passedPawnBonusEG + 6*advance
		}
	}

	return phaseScore{mg: mg, eg: eg}
}

func isPassedPawn(square int, color attacks.Color, enemyPawns uint64) bool {
	file := square % 8
	rank := square / 8

	startRank, endRank, step := rank+1, 7, 1
	if color == attacks.Black {
		startRank, endRank, step = rank-1, 0, -1
	}

	for r := startRank; ; r += step {
		if color == attacks.White && r > endRank {
			break
		}
		if color == attacks.Black && r < endRank {
			break
		}
		for f := max(0, file-1); f <= min(7, file+1); f++ {
			sq := r*8 + f
			if enemyPawns&(uint64(1)<<sq) != 0 {
				return false
			}
		}
	}

	return true
}

func evaluateKingSafety(pos *board.Position, color attacks.Color) phaseScore {
	kingBB := kingByColor(pos, color)
	if kingBB == 0 {
		return phaseScore{}
	}

	kingSq := bits.TrailingZeros64(kingBB)
	enemy := opposite(color)
	kingRing := attacks.KingAttacks(kingSq)

	enemyAttacksOnRing := 0
	for bb := kingRing; bb != 0; {
		sq := popLSB(&bb)
		if attacks.IsSquareAttacked(sq, pos, enemy) {
			enemyAttacksOnRing++
		}
	}

	shield := pawnShieldCount(pos, color, kingSq)

	mg := -(enemyAttacksOnRing * kingRingAttackPenaltyMG)
	eg := -(enemyAttacksOnRing * kingRingAttackPenaltyEG)
	mg += shield * kingShieldBonusMG

	return phaseScore{mg: mg, eg: eg}
}

func pawnShieldCount(pos *board.Position, color attacks.Color, kingSq int) int {
	pawns := pawnsByColor(pos, color)
	file := kingSq % 8
	rank := kingSq / 8

	count := 0
	if color == attacks.White {
		targetRank := rank + 1
		if targetRank > 7 {
			return 0
		}
		for f := max(0, file-1); f <= min(7, file+1); f++ {
			sq := targetRank*8 + f
			if pawns&(uint64(1)<<sq) != 0 {
				count++
			}
		}
		return count
	}

	targetRank := rank - 1
	if targetRank < 0 {
		return 0
	}
	for f := max(0, file-1); f <= min(7, file+1); f++ {
		sq := targetRank*8 + f
		if pawns&(uint64(1)<<sq) != 0 {
			count++
		}
	}
	return count
}

func evaluateMobility(pos *board.Position, color attacks.Color) phaseScore {
	myMoves := movegen.GenerateMoves(pos, color).Count
	enemyMoves := movegen.GenerateMoves(pos, opposite(color)).Count
	delta := myMoves - enemyMoves
	return phaseScore{mg: delta * mobilityBonusMG, eg: delta * mobilityBonusEG}
}

func evaluateOpenSemiOpenFiles(pos *board.Position, color attacks.Color) phaseScore {
	myPawns := pawnsByColor(pos, color)
	enemyPawns := pawnsByColor(pos, opposite(color))
	rooks := rooksByColor(pos, color)
	queens := queensByColor(pos, color)

	mg, eg := 0, 0
	for bb := rooks | queens; bb != 0; {
		sq := popLSB(&bb)
		fileMask := fileMask(sq % 8)
		myOnFile := myPawns & fileMask
		enemyOnFile := enemyPawns & fileMask

		if myOnFile == 0 && enemyOnFile == 0 {
			mg += openFileBonusMG
			eg += openFileBonusEG
		} else if myOnFile == 0 {
			mg += semiOpenFileBonusMG
			eg += semiOpenFileBonusEG
		}
	}

	return phaseScore{mg: mg, eg: eg}
}

func gamePhase(pos *board.Position) int {
	phase := 0
	phase += bits.OnesCount64(pos.WhiteKnight|pos.BlackKnight) * 1
	phase += bits.OnesCount64(pos.WhiteBishop|pos.BlackBishop) * 1
	phase += bits.OnesCount64(pos.WhiteRook|pos.BlackRook) * 2
	phase += bits.OnesCount64(pos.WhiteQueen|pos.BlackQueen) * 4
	if phase > maxPhase {
		return maxPhase
	}
	return phase
}

func pieceBitboardsByColor(pos *board.Position, color attacks.Color) map[uint32]uint64 {
	if color == attacks.White {
		return map[uint32]uint64{
			movegen.Pawn:   pos.WhitePawn,
			movegen.Knight: pos.WhiteKnight,
			movegen.Bishop: pos.WhiteBishop,
			movegen.Rook:   pos.WhiteRook,
			movegen.Queen:  pos.WhiteQueen,
			movegen.King:   pos.WhiteKing,
		}
	}
	return map[uint32]uint64{
		movegen.Pawn:   pos.BlackPawn,
		movegen.Knight: pos.BlackKnight,
		movegen.Bishop: pos.BlackBishop,
		movegen.Rook:   pos.BlackRook,
		movegen.Queen:  pos.BlackQueen,
		movegen.King:   pos.BlackKing,
	}
}

func pawnsByColor(pos *board.Position, color attacks.Color) uint64 {
	if color == attacks.White {
		return pos.WhitePawn
	}
	return pos.BlackPawn
}

func kingByColor(pos *board.Position, color attacks.Color) uint64 {
	if color == attacks.White {
		return pos.WhiteKing
	}
	return pos.BlackKing
}

func rooksByColor(pos *board.Position, color attacks.Color) uint64 {
	if color == attacks.White {
		return pos.WhiteRook
	}
	return pos.BlackRook
}

func queensByColor(pos *board.Position, color attacks.Color) uint64 {
	if color == attacks.White {
		return pos.WhiteQueen
	}
	return pos.BlackQueen
}

func opposite(color attacks.Color) attacks.Color {
	if color == attacks.White {
		return attacks.Black
	}
	return attacks.White
}

func mirrorSquare(square int) int {
	return square ^ 56
}

func fileMask(file int) uint64 {
	return uint64(0x0101010101010101) << file
}

func popLSB(bb *uint64) int {
	sq := bits.TrailingZeros64(*bb)
	*bb &= *bb - 1
	return sq
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
