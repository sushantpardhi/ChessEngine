package tuning

import (
	"basicEngine/board"
	"basicEngine/evaluate"
	"fmt"
)

// EvaluationTuner holds parameters that can be tuned
type EvaluationTuner struct {
	PawnValue         int
	KnightValue       int
	BishopValue       int
	RookValue         int
	QueenValue        int
	KingSafety        int
	MobilityFactor    int
	PassedPawnBonus   int
	DoubIedPawnPenal  int
	IsolatedPawnPenal int
}

// DefaultTuner returns default evaluation parameters
func DefaultTuner() EvaluationTuner {
	return EvaluationTuner{
		PawnValue:         100,
		KnightValue:       300,
		BishopValue:       300,
		RookValue:         500,
		QueenValue:        900,
		KingSafety:        50,
		MobilityFactor:    10,
		PassedPawnBonus:   50,
		DoubIedPawnPenal:  20,
		IsolatedPawnPenal: 20,
	}
}

// AnalyzeEvaluation shows evaluation breakdown for a position
func AnalyzeEvaluation(fen string) {
	pos, err := board.ParseFEN(fen)
	if err != nil {
		fmt.Printf("Error parsing FEN: %v\n", err)
		return
	}

	evalWhite := evaluate.EvaluateFromWhite(pos)
	evalSide := evaluate.Evaluate(pos)

	fmt.Printf("Position: %s\n", fen)
	fmt.Printf("Evaluation (White perspective): %d cp\n", evalWhite)
	fmt.Printf("Evaluation (Side-to-move perspective): %d cp\n", evalSide)

	side := "White"
	if pos.SideToMove == 1 {
		side = "Black"
	}
	fmt.Printf("Side to move: %s\n", side)
	fmt.Println()
}

// TestEvaluationSymmetry verifies evaluation is symmetric
func TestEvaluationSymmetry(fen string) bool {
	pos, err := board.ParseFEN(fen)
	if err != nil {
		fmt.Printf("Error parsing FEN: %v\n", err)
		return false
	}

	eval1 := evaluate.Evaluate(pos)

	// Swap side to move
	origSide := pos.SideToMove
	pos.SideToMove = 1 - pos.SideToMove

	eval2 := evaluate.Evaluate(pos)

	// Should be opposite score
	symmetric := eval1 == -eval2

	pos.SideToMove = origSide

	fmt.Printf("Position: %s\n", fen)
	fmt.Printf("Eval (White to move): %d\n", eval1)
	fmt.Printf("Eval (Black to move): %d\n", eval2)
	fmt.Printf("Symmetric: %v\n", symmetric)

	return symmetric
}

// CompareEvaluationVariants compares different evaluation methods
func CompareEvaluationVariants(fen string) {
	pos, err := board.ParseFEN(fen)
	if err != nil {
		fmt.Printf("Error parsing FEN: %v\n", err)
		return
	}

	fmt.Printf("Position: %s\n", fen)
	fmt.Printf("Evaluation (White perspective): %d cp\n", evaluate.EvaluateFromWhite(pos))
	fmt.Printf("Evaluation (Side-to-move perspective): %d cp\n", evaluate.Evaluate(pos))
	fmt.Println()
}
