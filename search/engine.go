package search

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/evaluate"
	"basicEngine/movegen"
	"sort"
	"time"
)

const (
	infScore      = 1_000_000
	mateScore     = 900_000
	maxPly        = 128
	nullMoveDepth = 3
	nullMoveRed   = 2
	aspWindow     = 35
)

const (
	ttExact = iota
	ttLower
	ttUpper
)

type ttEntry struct {
	key      uint64
	depth    int
	score    int
	flag     int
	bestMove movegen.Move
}

type Result struct {
	BestMove movegen.Move
	Score    int
	Depth    int
	Nodes    int64
	PV       []movegen.Move
}

type InfoCallback func(depth, nodes int64, score int, nps int64, pv []movegen.Move)

type Engine struct {
	tt        map[uint64]ttEntry
	killers   [maxPly][2]movegen.Move
	history   [2][64][64]int
	nodes     int64
	pv        [maxPly]movegen.Move
	pvLen     [maxPly]int
	startTime time.Time
	infoFunc  InfoCallback
}

func NewEngine() *Engine {
	return &Engine{tt: make(map[uint64]ttEntry, 1<<24)}
}

func (e *Engine) SearchWithCallback(pos *board.Position, maxDepth int, callback InfoCallback) Result {
	e.nodes = 0
	e.startTime = time.Now()
	e.infoFunc = callback
	var best movegen.Move
	score := 0
	var pvLine []movegen.Move

	for depth := 1; depth <= maxDepth; depth++ {
		alpha, beta := -infScore, infScore
		if depth > 1 {
			alpha = score - aspWindow
			beta = score + aspWindow
		}

		bm, sc := e.searchRoot(pos, depth, alpha, beta)
		if sc <= alpha || sc >= beta {
			bm, sc = e.searchRoot(pos, depth, -infScore, infScore)
		}

		best = bm
		score = sc

		// Extract PV
		pvLine = e.extractPV(pos, best, depth)

		// Report info
		if e.infoFunc != nil {
			elapsed := time.Since(e.startTime)
			nps := int64(0)
			if elapsed.Seconds() > 0.001 {
				nps = int64(float64(e.nodes) / elapsed.Seconds())
			}
			e.infoFunc(int64(depth), e.nodes, score, nps, pvLine)
		}
	}

	return Result{BestMove: best, Score: score, Depth: maxDepth, Nodes: e.nodes, PV: pvLine}
}

func (e *Engine) Search(pos *board.Position, maxDepth int) Result {
	return e.SearchWithCallback(pos, maxDepth, nil)
}

func (e *Engine) searchRoot(pos *board.Position, depth int, alpha int, beta int) (movegen.Move, int) {
	color := attacks.Color(pos.SideToMove)
	moves := movegen.GenerateLegalMoves(pos, color)
	if moves.Count == 0 {
		if movegen.IsInCheck(pos, color) {
			return 0, -mateScore
		}
		return 0, 0
	}

	key := hashPosition(pos)
	ttMove := movegen.Move(0)
	if entry, ok := e.tt[key]; ok {
		ttMove = entry.bestMove
	}

	scored := e.scoreAndOrderMoves(pos, moves, 0, ttMove)

	bestMove := scored[0].move
	bestScore := -infScore
	origAlpha := alpha

	for i, sm := range scored {
		state := movegen.MakeMove(pos, sm.move)
		score := -e.negamax(pos, depth-1, 1, -beta, -alpha, true)
		movegen.UndoMove(pos, state)

		if score > bestScore {
			bestScore = score
			bestMove = sm.move
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			e.storeKiller(0, sm.move)
			if !sm.move.IsCapture() {
				e.bumpHistory(pos.SideToMove^1, sm.move, depth)
			}
			break
		}

		_ = i
	}

	flag := ttExact
	if bestScore <= origAlpha {
		flag = ttUpper
	} else if bestScore >= beta {
		flag = ttLower
	}
	e.storeTT(key, depth, bestScore, flag, bestMove)

	return bestMove, bestScore
}

func (e *Engine) negamax(pos *board.Position, depth int, ply int, alpha int, beta int, allowNull bool) int {
	e.nodes++
	if ply >= maxPly-1 {
		return evaluate.Evaluate(pos)
	}

	origAlpha := alpha
	key := hashPosition(pos)
	if entry, ok := e.tt[key]; ok && entry.depth >= depth {
		score := entry.score
		score = adjustMateScoreForRetrieve(score, ply)
		switch entry.flag {
		case ttExact:
			return score
		case ttLower:
			if score > alpha {
				alpha = score
			}
		case ttUpper:
			if score < beta {
				beta = score
			}
		}
		if alpha >= beta {
			return score
		}
	}

	color := attacks.Color(pos.SideToMove)
	inCheck := movegen.IsInCheck(pos, color)

	if depth <= 0 {
		return e.quiescence(pos, ply, alpha, beta)
	}

	// Null move pruning
	if allowNull && !inCheck && depth >= nullMoveDepth {
		side := pos.SideToMove
		ep := pos.EnPassantSquare
		pos.SideToMove ^= 1
		pos.EnPassantSquare = -1

		nullScore := -e.negamax(pos, depth-1-nullMoveRed, ply+1, -beta, -beta+1, false)

		pos.SideToMove = side
		pos.EnPassantSquare = ep

		if nullScore >= beta {
			return beta
		}
	}

	moves := movegen.GenerateLegalMoves(pos, color)
	if moves.Count == 0 {
		if inCheck {
			return -mateScore + ply
		}
		return 0
	}

	ttMove := movegen.Move(0)
	if entry, ok := e.tt[key]; ok {
		ttMove = entry.bestMove
	}
	scored := e.scoreAndOrderMoves(pos, moves, ply, ttMove)

	bestMove := movegen.Move(0)
	bestScore := -infScore

	for i, sm := range scored {
		newDepth := depth - 1
		reduced := false

		// Late Move Reductions (quiet, late, non-check nodes)
		if depth >= 3 && i >= 4 && !inCheck && !sm.move.IsCapture() && !sm.move.IsPromotion() {
			newDepth = depth - 2
			reduced = true
		}

		state := movegen.MakeMove(pos, sm.move)
		score := -e.negamax(pos, newDepth, ply+1, -beta, -alpha, true)
		if reduced && score > alpha {
			score = -e.negamax(pos, depth-1, ply+1, -beta, -alpha, true)
		}
		movegen.UndoMove(pos, state)

		if score > bestScore {
			bestScore = score
			bestMove = sm.move
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			e.storeKiller(ply, sm.move)
			if !sm.move.IsCapture() {
				e.bumpHistory(pos.SideToMove, sm.move, depth)
			}
			break
		}
	}

	flag := ttExact
	if bestScore <= origAlpha {
		flag = ttUpper
	} else if bestScore >= beta {
		flag = ttLower
	}
	e.storeTT(key, depth, adjustMateScoreForStore(bestScore, ply), flag, bestMove)

	return bestScore
}

func (e *Engine) quiescence(pos *board.Position, ply int, alpha int, beta int) int {
	e.nodes++
	standPat := evaluate.Evaluate(pos)
	if standPat >= beta {
		return beta
	}
	if standPat > alpha {
		alpha = standPat
	}

	color := attacks.Color(pos.SideToMove)
	moves := movegen.GenerateLegalMoves(pos, color)
	tactical := make([]scoredMove, 0, moves.Count)
	for i := 0; i < moves.Count; i++ {
		m := moves.Moves[i]
		if m.IsCapture() || m.IsPromotion() {
			tactical = append(tactical, scoredMove{move: m, score: captureScore(m)})
		}
	}
	sort.Slice(tactical, func(i, j int) bool { return tactical[i].score > tactical[j].score })

	for _, sm := range tactical {
		state := movegen.MakeMove(pos, sm.move)
		score := -e.quiescence(pos, ply+1, -beta, -alpha)
		movegen.UndoMove(pos, state)

		if score >= beta {
			return beta
		}
		if score > alpha {
			alpha = score
		}
	}

	return alpha
}

type scoredMove struct {
	move  movegen.Move
	score int
}

func (e *Engine) scoreAndOrderMoves(pos *board.Position, ml movegen.MoveList, ply int, ttMove movegen.Move) []scoredMove {
	side := pos.SideToMove
	scored := make([]scoredMove, 0, ml.Count)
	for i := 0; i < ml.Count; i++ {
		m := ml.Moves[i]
		score := 0
		switch {
		case ttMove != 0 && m == ttMove:
			score = 1_000_000
		case m.IsCapture():
			score = 200_000 + captureScore(m)
		case e.killers[ply][0] != 0 && m == e.killers[ply][0]:
			score = 150_000
		case e.killers[ply][1] != 0 && m == e.killers[ply][1]:
			score = 140_000
		default:
			score = e.history[side][m.From()][m.To()]
		}
		scored = append(scored, scoredMove{move: m, score: score})
	}
	sort.Slice(scored, func(i, j int) bool { return scored[i].score > scored[j].score })
	return scored
}

func captureScore(m movegen.Move) int {
	return int(m.Captured()*16 - m.Piece())
}

func (e *Engine) storeKiller(ply int, m movegen.Move) {
	if m.IsCapture() || m.IsPromotion() {
		return
	}
	if e.killers[ply][0] != m {
		e.killers[ply][1] = e.killers[ply][0]
		e.killers[ply][0] = m
	}
}

func (e *Engine) bumpHistory(side uint8, m movegen.Move, depth int) {
	bonus := depth * depth
	e.history[side][m.From()][m.To()] += bonus
	if e.history[side][m.From()][m.To()] > 100_000 {
		e.history[side][m.From()][m.To()] = 100_000
	}
}

func (e *Engine) storeTT(key uint64, depth int, score int, flag int, best movegen.Move) {
	if old, ok := e.tt[key]; ok && old.depth > depth {
		return
	}
	e.tt[key] = ttEntry{key: key, depth: depth, score: score, flag: flag, bestMove: best}
}

func adjustMateScoreForStore(score int, ply int) int {
	if score > mateScore-1000 {
		return score + ply
	}
	if score < -mateScore+1000 {
		return score - ply
	}
	return score
}

func adjustMateScoreForRetrieve(score int, ply int) int {
	if score > mateScore-1000 {
		return score - ply
	}
	if score < -mateScore+1000 {
		return score + ply
	}
	return score
}

func popLSB(bb *uint64) int {
	sq := 0
	for ((*bb >> sq) & 1) == 0 {
		sq++
	}
	*bb &= *bb - 1
	return sq
}

func (e *Engine) extractPV(pos *board.Position, bestMove movegen.Move, maxDepth int) []movegen.Move {
	pv := make([]movegen.Move, 0, maxDepth)
	if bestMove == 0 {
		return pv
	}

	posCP := *pos
	for depth := 0; depth < maxDepth; depth++ {
		if bestMove == 0 {
			break
		}
		pv = append(pv, bestMove)

		state := movegen.MakeMove(&posCP, bestMove)
		key := hashPosition(&posCP)

		bestMove = 0
		if entry, ok := e.tt[key]; ok && entry.bestMove != 0 {
			bestMove = entry.bestMove
		}

		movegen.UndoMove(&posCP, state)
		if bestMove == 0 {
			break
		}
	}

	return pv
}
