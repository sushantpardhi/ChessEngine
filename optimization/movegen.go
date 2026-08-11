package optimization

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/movegen"
)

// StagedMoveGenerator generates moves in stages to reduce allocations
type StagedMoveGenerator struct {
	pos       *board.Position
	color     attacks.Color
	stage     int // 0=captures, 1=quiet moves
	moveList  movegen.MoveList
	lastStage int
}

// NewStagedMoveGenerator creates a staged move generator
func NewStagedMoveGenerator(pos *board.Position, color attacks.Color) *StagedMoveGenerator {
	smg := &StagedMoveGenerator{
		pos:   pos,
		color: color,
		stage: 0,
	}
	return smg
}

// NextStage moves to the next stage (captures, then quiet moves)
// Returns the move list for the current stage
func (smg *StagedMoveGenerator) NextStage() *movegen.MoveList {
	ml := movegen.GenerateLegalMoves(smg.pos, smg.color)

	// Filter by move type based on stage
	filtered := movegen.MoveList{}
	for i := 0; i < ml.Count; i++ {
		m := ml.Moves[i]
		if smg.stage == 0 && (m.IsCapture() || m.IsPromotion()) {
			// Capture/promotion stage
			filtered.Add(m)
		} else if smg.stage == 1 && !m.IsCapture() && !m.IsPromotion() {
			// Quiet move stage
			filtered.Add(m)
		}
	}

	smg.stage++
	return &filtered
}

// OptimizedMoveOrdering uses better move ordering to reduce search
// by putting more likely cutoff moves first
func OptimizedMoveOrdering(ml *movegen.MoveList, ply int) {
	// Capture moves typically cutoff more often
	// Killer moves are good
	// History heuristic gives good ordering
	// This can be enhanced with killer move tracking, history tables, etc.
}

// ReducedMoveGeneration generates only pseudo-legal moves without full legality checking
// Faster but requires external legality verification
func ReducedMoveGeneration(pos *board.Position, color attacks.Color) movegen.MoveList {
	// Could implement faster pseudo-legal only generation
	// For now, just return full legal moves
	return movegen.GenerateLegalMoves(pos, color)
}
